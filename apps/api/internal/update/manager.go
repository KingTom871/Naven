package update

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Repo 是更新来源，写死在这里，不接受用户输入。
const Repo = "KingTom871/Naven"

// APIBase 是 GitHub 接口地址。默认写死；测试或自检时可以用
// -ldflags "-X naven/internal/update.APIBase=http://127.0.0.1:xxx" 覆盖。
var APIBase = "https://api.github.com"

const (
	// checkTTL 是检查结果的复用时间。GitHub 未登录接口每小时 60 次，
	// 6 小时一次绰绰有余，也避免每次启动都打一次请求。
	checkTTL = 6 * time.Hour
	// MirrorURL 是网盘兜底下载地址，先留空；填上后更新弹窗会多一个「网盘下载」按钮。
	MirrorURL = ""
)

// Options 是 Manager 的启动参数。
type Options struct {
	Root    string // 程序目录
	Dir     string // 更新工作目录（work/update）
	Current string // 当前版本
	APIBase string // 测试时指向假 GitHub
	Exe     string // 测试用：覆盖可执行文件路径
	Now     func() time.Time
}

// Manager 负责检查、下载、暂存、安装更新。所有磁盘状态都在 update 目录里，
// 安装只动程序目录，绝不碰 work 下的用户数据和文档目录的配置。
type Manager struct {
	opt    Options
	cur    Version
	curErr error

	mu       sync.Mutex
	proxy    string
	check    CheckState
	download DownloadState
	pending  *Pending
	applied  *Applied
	notice   *Notice
	skipped  string
	cache    cacheFile

	dlCancel      context.CancelFunc
	dlRunning     bool
	dlBytes       int64
	stagedVersion string
}

// New 创建 Manager 并读取上次留下的状态。
func New(opt Options) (*Manager, error) {
	root, err := filepath.Abs(opt.Root)
	if err != nil {
		return nil, err
	}
	opt.Root = root
	if opt.Dir == "" {
		opt.Dir = filepath.Join(root, "work", "update")
	}
	if opt.APIBase == "" {
		opt.APIBase = APIBase
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if err := os.MkdirAll(opt.Dir, 0o755); err != nil {
		return nil, err
	}

	m := &Manager{opt: opt}
	m.cur, m.curErr = ParseVersion(opt.Current)
	m.load()
	return m, nil
}

// Current 返回当前版本号。
func (m *Manager) Current() string { return m.opt.Current }

// MirrorURL 返回网盘兜底地址，空字符串表示还没填。
func (m *Manager) MirrorURL() string { return MirrorURL }

// SetProxy 更新代理设置；空字符串表示走环境变量或系统代理。
func (m *Manager) SetProxy(p string) {
	m.mu.Lock()
	m.proxy = strings.TrimSpace(p)
	m.mu.Unlock()
}

// Proxy 返回当前代理设置。
func (m *Manager) Proxy() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.proxy
}

// Updatable 判断当前是不是"exe 和程序目录在一起"的标准安装结构。
// 从 dist 或 go run 启动时，自动安装会改错地方，所以直接禁用。
func (m *Manager) Updatable() bool {
	exe := m.opt.Exe
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return false
		}
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	// 临时目录/用户目录在 CI 上可能出现 8.3 短路径，两边都取一次真实路径再比
	root := m.opt.Root
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	return samePath(filepath.Dir(exe), root)
}

// State 返回给前端的完整更新状态。下载进度边下边变，所以这里动态覆盖。
func (m *Manager) State() State {
	m.mu.Lock()
	st := State{
		Check:       m.check,
		Download:    m.download,
		Pending:     m.pending,
		LastApplied: m.applied,
		Notice:      m.notice,
		Updatable:   m.Updatable(),
	}
	if m.dlRunning {
		st.Download.State = "downloading"
		st.Download.Bytes = m.dlBytes
		st.Download.Error, st.Download.Code, st.Download.Hint = "", "", ""
	}
	m.mu.Unlock()
	return st
}

// Check 拉取最新 Release。force=false 时复用 checkTTL 内的缓存。
func (m *Manager) Check(ctx context.Context, force bool) error {
	m.mu.Lock()
	cached := m.cache
	proxy := m.proxy
	m.mu.Unlock()

	if !force && cached.Release != nil && m.cacheFresh(cached.CheckedAt) {
		return nil
	}

	client := newHTTPClient(proxy, 25*time.Second)
	rel, etag, err := m.fetchRelease(ctx, client, cached.ETag)

	switch {
	case errors.Is(err, errNotModified):
		m.mu.Lock()
		m.cache.CheckedAt = m.nowISO()
		m.check.Error, m.check.Code, m.check.Hint, m.check.Stale = "", "", "", false
		m.recomputeLocked()
		out := m.cache
		m.mu.Unlock()
		m.saveCache(out)
		return nil

	case err != nil:
		var ue *Error
		if !errors.As(err, &ue) {
			ue = errf(CodeCheck, "检查更新失败", "确认网络能访问 github.com，或填写代理后重试").withTech("%v", err)
		}
		m.mu.Lock()
		m.check.Code, m.check.Error, m.check.Hint = ue.Code, ue.Message, ue.Hint
		m.check.Stale = m.cache.Release != nil
		m.mu.Unlock()
		return ue

	default:
		m.mu.Lock()
		m.cache = cacheFile{ETag: etag, CheckedAt: m.nowISO(), Release: rel}
		m.check.Error, m.check.Code, m.check.Hint, m.check.Stale = "", "", "", false
		m.recomputeLocked()
		stageChanged := m.stagedVersion != "" && m.stagedVersion != rel.Version && m.pending == nil
		out := m.cache
		m.mu.Unlock()

		if stageChanged {
			m.clearStaging()
		}
		m.saveCache(out)
		return nil
	}
}

// Skip 忽略一个版本，之后不再提示。
func (m *Manager) Skip(version string) {
	version = strings.TrimSpace(version)
	m.mu.Lock()
	m.skipped = version
	m.recomputeLocked()
	m.mu.Unlock()
	_ = writeJSON(m.skipPath(), skipFile{Version: version})
}

// DismissNotice 清掉一次性提示。
func (m *Manager) DismissNotice() {
	m.mu.Lock()
	m.notice = nil
	m.mu.Unlock()
	_ = os.Remove(m.noticePath())
}

// ApplyForNextStart 把"已下载"变成"下次启动安装"。
func (m *Manager) ApplyForNextStart() (*Pending, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.Updatable() {
		return nil, errf(CodeLocation, "这个位置不支持自动更新", "把整个程序目录搬到普通文件夹，或手动下载覆盖")
	}
	rel := m.cache.Release
	if rel == nil {
		return nil, errf(CodeDownload, "还没有可安装的版本", "先点「检查更新」并下载")
	}
	if !m.newer(rel.Version) {
		return nil, errf(CodeCheck, "当前已经是最新版本", "")
	}
	if m.download.State != "ready" || m.stagedVersion != rel.Version {
		return nil, errf(CodeDownload, "更新还没有下载完成", "先点「下载更新」")
	}
	sum, err := fileSHA256(m.zipPath())
	if err != nil {
		return nil, errf(CodeInstall, "读取更新包失败", "重新下载更新").withTech("%v", err)
	}
	p := &Pending{Version: rel.Version, SHA256: sum, At: m.nowISO()}
	if err := writeJSON(m.pendingPath(), p); err != nil {
		return nil, errf(CodeInstall, "记录待安装状态失败", "检查程序目录是否可写").withTech("%v", err)
	}
	m.pending = p
	return p, nil
}

// ApplyPending 在服务启动前执行。返回 true 表示已经换好文件并拉起了新进程，
// 调用方应当直接退出。
func (m *Manager) ApplyPending() (bool, error) {
	m.mu.Lock()
	p := m.pending
	cur := m.opt.Current
	m.mu.Unlock()
	if p == nil {
		return false, nil
	}

	if !m.Updatable() {
		e := errf(CodeLocation, "这个位置不支持自动更新", "把整个程序目录搬到普通文件夹，或手动下载覆盖").withTech("exe 不在程序目录里")
		m.failPending(p.Version, e)
		return false, e
	}

	pv, err := ParseVersion(p.Version)
	if err != nil || m.curErr != nil || pv.Compare(m.cur) <= 0 {
		m.clearPending()
		return false, nil
	}

	unlock, lockErr := acquireLock(filepath.Join(m.opt.Dir, "apply.lock"))
	if lockErr != nil {
		// 另一个实例正在安装，这次先不动
		return false, nil
	}
	defer unlock()

	zip := m.zipPath()
	sum, err := fileSHA256(zip)
	if err != nil || !strings.EqualFold(sum, p.SHA256) {
		e := errf(CodeChecksum, "更新包校验没通过", "重新下载更新").withTech("sha256 不匹配")
		m.failPending(p.Version, e)
		return false, e
	}

	stage, err := os.MkdirTemp(m.opt.Dir, "apply-")
	if err != nil {
		e := errf(CodeInstall, "创建临时目录失败", "检查 work 目录是否可写").withTech("%v", err)
		m.failPending(p.Version, e)
		return false, e
	}
	defer os.RemoveAll(stage)

	if err := extractZip(zip, stage); err != nil {
		e := asUpdateError(err, CodePackage, "更新包内容不对", "重新下载更新")
		m.failPending(p.Version, e)
		return false, e
	}
	if err := verifyStaged(stage, p.Version); err != nil {
		e := asUpdateError(err, CodePackage, "更新包不完整", "重新下载更新")
		m.failPending(p.Version, e)
		return false, e
	}

	txn, err := installTree(m.opt.Root, stage, cur)
	if err != nil {
		e := asUpdateError(err, CodeInstall, "替换程序文件失败", "关掉杀毒软件后重试，或手动覆盖")
		m.failPending(p.Version, e)
		return false, e
	}

	exe := filepath.Join(m.opt.Root, exeName())
	if err := startNew(exe, os.Args[1:], m.opt.Root); err != nil {
		txn.Rollback()
		e := errf(CodeInstall, "启动新版本失败", "重新下载安装包，或手动覆盖").withTech("%v", err)
		m.failPending(p.Version, e)
		return false, e
	}

	applied := &Applied{From: cur, To: p.Version, At: m.nowISO()}
	_ = writeJSON(m.appliedPath(), applied)
	// 给新版界面留一条一次性提示
	notice := &Notice{Kind: "updated", Version: p.Version, At: m.nowISO()}
	_ = writeJSON(m.noticePath(), notice)
	m.mu.Lock()
	m.applied = applied
	m.notice = notice
	m.pending = nil
	m.mu.Unlock()
	_ = os.Remove(m.pendingPath())
	return true, nil
}

// CleanupAfterStart 在新版本成功启动后清理备份和下载缓存。
// 必须在版本号等于 applied.To 时执行，否则说明还在旧版本上（回滚过了）。
func (m *Manager) CleanupAfterStart() {
	m.mu.Lock()
	applied := m.applied
	m.mu.Unlock()
	if applied == nil || !sameVersionString(applied.To, m.opt.Current) {
		return
	}

	removeBackups(m.opt.Root, applied.From, applied.To)
	_ = os.Remove(m.zipPath())
	_ = os.Remove(m.zipPath() + ".part")
	_ = os.RemoveAll(m.stageRoot())
	_ = os.Remove(m.pendingPath())
	_ = os.Remove(filepath.Join(m.opt.Dir, "apply.lock"))

	m.mu.Lock()
	m.pending = nil
	m.download = DownloadState{State: "idle"}
	m.stagedVersion = ""
	m.mu.Unlock()
}

// ---------------------------------------------------------------- 内部状态

func (m *Manager) load() {
	var c cacheFile
	if readJSON(m.cachePath(), &c) {
		m.cache = c
	}
	var s skipFile
	if readJSON(m.skipPath(), &s) {
		m.skipped = s.Version
	}
	var p Pending
	if readJSON(m.pendingPath(), &p) {
		m.pending = &p
	}
	var a Applied
	if readJSON(m.appliedPath(), &a) {
		m.applied = &a
	}
	var n Notice
	if readJSON(m.noticePath(), &n) {
		m.notice = &n
	}

	_ = os.Remove(m.zipPath() + ".part")
	m.download = DownloadState{State: "idle"}
	if rel := m.cache.Release; rel != nil {
		if dirExists(filepath.Join(m.stageRoot(), rel.Version)) && fileExists(m.zipPath()) {
			size := fileSize(m.zipPath())
			m.download = DownloadState{State: "ready", Bytes: size, Total: size}
			m.stagedVersion = rel.Version
		}
	}
	m.recomputeLocked()
}

func (m *Manager) recomputeLocked() {
	rel := m.cache.Release
	m.check.Release = rel
	m.check.At = m.cache.CheckedAt
	m.check.Latest = ""
	m.check.Available = false
	m.check.Skipped = false
	if rel == nil {
		return
	}
	m.check.Latest = rel.Version
	m.check.Skipped = m.skipped == rel.Version
	m.check.Available = m.newer(rel.Version) && !m.check.Skipped
}

func (m *Manager) newer(v string) bool {
	if m.curErr != nil {
		return false
	}
	o, err := ParseVersion(v)
	if err != nil {
		return false
	}
	return o.Compare(m.cur) > 0
}

func (m *Manager) cacheFresh(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return false
	}
	return m.opt.Now().Sub(t) < checkTTL
}

func (m *Manager) failPending(version string, err error) {
	notice := &Notice{Kind: "update-failed", Version: version, At: m.nowISO(), Message: err.Error()}
	_ = writeJSON(m.noticePath(), notice)
	_ = os.Remove(m.pendingPath())
	m.mu.Lock()
	m.pending = nil
	m.notice = notice
	m.mu.Unlock()
}

func (m *Manager) clearPending() {
	_ = os.Remove(m.pendingPath())
	m.mu.Lock()
	m.pending = nil
	m.mu.Unlock()
}

func (m *Manager) clearStaging() {
	_ = os.RemoveAll(m.stageRoot())
	_ = os.Remove(m.zipPath())
	_ = os.Remove(m.zipPath() + ".part")
	m.mu.Lock()
	m.stagedVersion = ""
	if m.download.State == "ready" {
		m.download = DownloadState{State: "idle"}
	}
	m.mu.Unlock()
}

func (m *Manager) saveCache(c cacheFile) {
	_ = writeJSON(m.cachePath(), c)
}

func (m *Manager) nowISO() string {
	return m.opt.Now().UTC().Format(time.RFC3339)
}

// ---------------------------------------------------------------- 路径

func (m *Manager) cachePath() string   { return filepath.Join(m.opt.Dir, "cache.json") }
func (m *Manager) skipPath() string    { return filepath.Join(m.opt.Dir, "skipped.json") }
func (m *Manager) pendingPath() string { return filepath.Join(m.opt.Dir, "pending.json") }
func (m *Manager) appliedPath() string { return filepath.Join(m.opt.Dir, "applied.json") }
func (m *Manager) noticePath() string  { return filepath.Join(m.opt.Dir, "notice.json") }
func (m *Manager) zipPath() string     { return filepath.Join(m.opt.Dir, "download.zip") }
func (m *Manager) stageRoot() string   { return filepath.Join(m.opt.Dir, "stage") }

// ---------------------------------------------------------------- 小工具

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return json.Unmarshal(raw, v) == nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func fileSize(p string) int64 {
	st, err := os.Stat(p)
	if err != nil {
		return 0
	}
	return st.Size()
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func sameVersionString(a, b string) bool {
	if a == b {
		return true
	}
	va, ea := ParseVersion(a)
	vb, eb := ParseVersion(b)
	return ea == nil && eb == nil && va.Compare(vb) == 0
}

func asUpdateError(err error, code, message, hint string) error {
	var ue *Error
	if errors.As(err, &ue) {
		return ue
	}
	return errf(code, message, hint).withTech("%v", err)
}
