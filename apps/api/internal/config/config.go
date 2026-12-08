// Package config 负责路径约定、库登记与界面偏好。
//
// 目录划分：
//
//	<程序目录>/web              前端静态文件（由打包脚本放好）
//	<程序目录>/assets           随程序带的资源（blank.ogg）
//	<程序目录>/work             数据库、缓存、上传、备份、清单、打包产物
//	<文档>/Naven/config.json    库登记
//	<文档>/Naven/prefs.json     界面偏好（主题、布局、语言、主色）
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type CSVConf struct {
	Path      string         `json:"path,omitempty"`
	Encoding  string         `json:"encoding,omitempty"`
	Delimiter string         `json:"delimiter,omitempty"`
	HasHeader *bool          `json:"hasHeader,omitempty"`
	Strategy  string         `json:"strategy,omitempty"`
	Map       map[string]int `json:"map,omitempty"`
}

type Library struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Path    string              `json:"path"`
	AddedAt string              `json:"addedAt,omitempty"`
	CSV     map[string]*CSVConf `json:"csv,omitempty"`
}

type Config struct {
	Current string    `json:"current"`
	Libs    []Library `json:"libs"`
}

// UpdatePrefs 是更新相关的偏好。AutoCheck / AutoDownload 默认为开，
// 老配置文件里没有这一段，LoadPrefs 会补上默认值。
type UpdatePrefs struct {
	AutoCheck    bool   `json:"autoCheck"`
	AutoDownload bool   `json:"autoDownload"`
	Proxy        string `json:"proxy"`
}

func DefaultUpdatePrefs() *UpdatePrefs {
	return &UpdatePrefs{AutoCheck: true, AutoDownload: true}
}

// Prefs 是用户个性化设置，跟人走而不是跟程序目录走。
type Prefs struct {
	Theme   string       `json:"theme"`   // dark | light
	Layout  string       `json:"layout"`  // classic | threeCol | dock
	Primary string       `json:"primary"` // 主色
	Lang    string       `json:"lang"`    // zh | en
	Update  *UpdatePrefs `json:"update,omitempty"`
}

func DefaultPrefs() Prefs {
	return Prefs{Theme: "dark", Layout: "classic", Primary: "#7C8CF8", Lang: "zh",
		Update: DefaultUpdatePrefs()}
}

type Paths struct {
	Root      string // 程序目录：只放 exe、web、assets、docs、tools
	Data      string // 数据目录：默认 文档\Naven
	Web       string
	Assets    string
	BlankOGG  string
	Work      string
	Cache     string
	Uploads   string
	Backups   string
	Manifests string
	Packs     string // 导出的 .pak
	PackWork  string // 打包暂存目录（打完就删）
	Update    string // 检查更新、下载与暂存
	Config    string // 用户配置目录（默认与 Data 相同）
}

func (p *Paths) deriveWorkPaths() {
	p.Cache = filepath.Join(p.Work, "cache")
	p.Uploads = filepath.Join(p.Work, "uploads")
	p.Backups = filepath.Join(p.Work, "backups")
	p.Manifests = filepath.Join(p.Work, "manifests")
	p.Packs = filepath.Join(p.Work, "paks")
	p.PackWork = filepath.Join(p.Work, "pack")
	p.Update = filepath.Join(p.Work, "update")
}

// ResolveRoot 找程序目录：优先可执行文件旁边，其次当前目录。
func ResolveRoot() string {
	if v := os.Getenv("NAVEN_ROOT"); v != "" {
		return filepath.Clean(v)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if st, err := os.Stat(filepath.Join(dir, "web")); err == nil && st.IsDir() {
			return dir
		}
		if st, err := os.Stat(filepath.Join(dir, "assets", "blank.ogg")); err == nil && !st.IsDir() {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

// DocumentsDir 通常在 用户目录\Documents；被 OneDrive 接管时退到 OneDrive\Documents。
func DocumentsDir() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	for _, cand := range []string{
		filepath.Join(home, "Documents"),
		filepath.Join(os.Getenv("OneDrive"), "Documents"),
		filepath.Join(home, "OneDrive", "Documents"),
	} {
		if cand == "" {
			continue
		}
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return cand, true
		}
	}
	return "", false
}

// ResolveDataDir 找用户数据目录：文档\Naven，其次 %AppData%\Naven、
// %LocalAppData%\Naven。绝不回退到程序目录——程序目录只放软件本体。
// NAVEN_DATA 可以强制指定（NAVEN_CONFIG 是旧名字，仍然认）。
func ResolveDataDir() (string, bool) {
	if v := os.Getenv("NAVEN_DATA"); v != "" {
		if dir, ok := FirstWritable([]string{v}); ok {
			return dir, true
		}
		return filepath.Clean(v), false
	}
	if v := os.Getenv("NAVEN_CONFIG"); v != "" {
		if dir, ok := FirstWritable([]string{v}); ok {
			return dir, true
		}
		return filepath.Clean(v), false
	}
	var candidates []string
	if docs, ok := DocumentsDir(); ok {
		candidates = append(candidates, filepath.Join(docs, "Naven"))
	}
	if base, err := os.UserConfigDir(); err == nil {
		candidates = append(candidates, filepath.Join(base, "Naven"))
	}
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		candidates = append(candidates, filepath.Join(base, "Naven"))
	}
	return FirstWritable(candidates)
}

func NewPaths(root string) (Paths, error) {
	p := Paths{
		Root:     root,
		Web:      filepath.Join(root, "web"),
		Assets:   filepath.Join(root, "assets"),
		BlankOGG: filepath.Join(root, "assets", "blank.ogg"),
	}

	data, ok := ResolveDataDir()
	if !ok {
		return p, errors.New("没有可写的数据目录（文档 或 %AppData%\\Naven）")
	}
	p.Data = data
	p.Config = data
	p.Work = filepath.Join(data, "work")
	p.deriveWorkPaths()

	// 0.1.0 的数据在程序目录下。第一次运行新版本时搬过去，搬不动就继续用旧目录，
	// 宁可程序目录不干净，也不能让用户的历史和备份"消失"。
	legacyWork := filepath.Join(root, "work")
	if dirExists(legacyWork) && dirExists(p.Work) && !dirEmpty(p.Work) {
		fmt.Fprintf(os.Stderr, "程序目录的旧 work 与数据目录同时存在，已跳过迁移：%s\n", legacyWork)
	}
	if err := migrateDir(legacyWork, p.Work); err != nil {
		fmt.Fprintf(os.Stderr, "迁移旧 work 目录失败，继续使用 %s：%v\n", legacyWork, err)
		p.Work = legacyWork
		p.deriveWorkPathsFromLegacy()
	} else if err := migrateDir(filepath.Join(root, "manifests"), p.Manifests); err != nil {
		fmt.Fprintf(os.Stderr, "迁移旧 manifests 目录失败：%v\n", err)
	}

	for _, d := range []string{p.Data, p.Work, p.Cache, p.Uploads, p.Backups, p.Manifests, p.Packs, p.PackWork, p.Update} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return p, err
		}
	}
	return p, nil
}

// deriveWorkPathsFromLegacy 是迁移失败时的兜底布局：work 和 manifests 还在程序目录。
func (p *Paths) deriveWorkPathsFromLegacy() {
	p.Cache = filepath.Join(p.Work, "cache")
	p.Uploads = filepath.Join(p.Work, "uploads")
	p.Backups = filepath.Join(p.Work, "backups")
	p.Manifests = filepath.Join(p.Root, "manifests")
	p.Packs = filepath.Join(p.Work, "paks")
	p.PackWork = filepath.Join(p.Work, "pack")
	p.Update = filepath.Join(p.Work, "update")
}

// migrateDir 把旧目录搬进数据目录。目标已有内容时跳过，避免覆盖用户数据。
func migrateDir(src, dst string) error {
	if !dirExists(src) {
		return nil
	}
	if dirExists(dst) {
		if !dirEmpty(dst) {
			return nil
		}
		_ = os.Remove(dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	// 同盘直接改名，快且原子
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// 跨盘：先复制到临时目录，成功了再换名、再删旧目录
	tmp := dst + ".migrating"
	_ = os.RemoveAll(tmp)
	if err := copyTree(src, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	return os.RemoveAll(src)
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func dirEmpty(p string) bool {
	entries, err := os.ReadDir(p)
	return err == nil && len(entries) == 0
}

// copyTree 用于跨盘迁移，保留基本的文件权限。
func copyTree(src, dst string) error {
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	if st.IsDir() {
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTree(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func (p Paths) ConfigFile() string { return filepath.Join(p.Config, "config.json") }
func (p Paths) PrefsFile() string  { return filepath.Join(p.Config, "prefs.json") }
func (p Paths) DBFile() string     { return filepath.Join(p.Work, "app.db") }
func (p Paths) CacheFile(libID string) string {
	return filepath.Join(p.Cache, "index_"+libID+".json")
}
func (p Paths) BackupDir(libID string) string { return filepath.Join(p.Backups, libID) }

func Load(p Paths) (*Config, error) {
	raw, err := os.ReadFile(p.ConfigFile())
	if errors.Is(err, os.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func Save(p Paths, c *Config) error { return writeJSON(p.ConfigFile(), c) }

func LoadPrefs(p Paths) Prefs {
	prefs := DefaultPrefs()
	raw, err := os.ReadFile(p.PrefsFile())
	if err != nil {
		return prefs
	}
	_ = json.Unmarshal(raw, &prefs)
	if prefs.Theme != "light" && prefs.Theme != "dark" {
		prefs.Theme = "dark"
	}
	switch prefs.Layout {
	case "classic", "threeCol", "dock":
	default:
		prefs.Layout = "classic"
	}
	if prefs.Primary == "" {
		prefs.Primary = DefaultPrefs().Primary
	}
	if prefs.Lang != "zh" && prefs.Lang != "en" {
		prefs.Lang = "zh"
	}
	if prefs.Update == nil {
		prefs.Update = DefaultUpdatePrefs()
	}
	prefs.Update.Proxy = strings.TrimSpace(prefs.Update.Proxy)
	return prefs
}

func SavePrefs(p Paths, prefs Prefs) error { return writeJSON(p.PrefsFile(), prefs) }

// FallbackConfigDirs 返回配置目录写不进去时的备用位置，按优先级排列。
// 只在用户目录之间回退，不碰程序目录。
func FallbackConfigDirs(p Paths) []string {
	dirs := []string{p.Data}
	if base, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(base, "Naven"))
	}
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		dirs = append(dirs, filepath.Join(base, "Naven"))
	}
	return dirs
}

// FirstWritable 找一个能写进去的目录，用于启动时兜底。
func FirstWritable(dirs []string) (string, bool) {
	for _, d := range dirs {
		if os.MkdirAll(d, 0o755) != nil {
			continue
		}
		probe := filepath.Join(d, ".write-test")
		if os.WriteFile(probe, []byte("ok"), 0o644) == nil {
			_ = os.Remove(probe)
			return d, true
		}
	}
	return "", false
}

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

func (c *Config) Find(id string) *Library {
	if id == "" {
		id = c.Current
	}
	for i := range c.Libs {
		if c.Libs[i].ID == id {
			return &c.Libs[i]
		}
	}
	return nil
}

func Slug(name string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "lib"
	}
	return s
}

func (c *Config) AddLibrary(path string) *Library {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	for i := range c.Libs {
		if samePath(c.Libs[i].Path, abs) {
			c.Current = c.Libs[i].ID
			return &c.Libs[i]
		}
	}
	base := Slug(filepath.Base(abs))
	id, n := base, 2
	used := map[string]bool{}
	for _, l := range c.Libs {
		used[l.ID] = true
	}
	for used[id] {
		id = base + "-" + itoa(n)
		n++
	}
	lib := Library{ID: id, Name: filepath.Base(abs), Path: abs,
		AddedAt: time.Now().Format("2006-01-02 15:04:05")}
	c.Libs = append(c.Libs, lib)
	c.Current = lib.ID
	return &c.Libs[len(c.Libs)-1]
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
