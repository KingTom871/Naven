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
	// TourSeen 为 true 表示看过新手引导；放在这里就是为了跟人走，不跟程序目录走。
	TourSeen bool `json:"tourSeen"`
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

// DataDir 固定使用 文档\Naven。不存在就创建，创建失败时把真实的路径和系统错误带出去。
func DataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("找不到用户目录：%w", err)
	}
	dir := filepath.Join(home, "Documents", "Naven")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return dir, fmt.Errorf("创建数据目录 %s 失败：%w", dir, err)
	}
	probe := filepath.Join(dir, ".write-test")
	if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
		return dir, fmt.Errorf("数据目录 %s 不可写：%w；检查 Windows 安全中心的「受控文件夹访问」，把 naven.exe 加入允许列表", dir, err)
	}
	_ = os.Remove(probe)
	return dir, nil
}

func NewPaths(root string) (Paths, error) {
	p := Paths{
		Root:     root,
		Web:      filepath.Join(root, "web"),
		Assets:   filepath.Join(root, "assets"),
		BlankOGG: filepath.Join(root, "assets", "blank.ogg"),
	}

	data, err := DataDir()
	if err != nil {
		return p, err
	}
	p.Data = data
	p.Config = data
	p.Work = filepath.Join(data, "work")
	p.deriveWorkPaths()

	for _, d := range []string{p.Work, p.Cache, p.Uploads, p.Backups, p.Manifests, p.Packs, p.PackWork, p.Update} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return p, fmt.Errorf("创建 %s 失败：%w", d, err)
		}
	}
	return p, nil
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
