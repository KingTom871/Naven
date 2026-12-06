// Package config 负责解析运行根目录、读写库登记表（work/config.json）。
//
// 目录约定（与上一代 Python 版保持一致，便于直接接管已有工作区）：
//
//	<root>/work/config.json      库登记 + 当前库
//	<root>/work/app.db           SQLite（历史 / 标记 / 台词改动）
//	<root>/work/cache/           索引缓存
//	<root>/work/uploads/         拖进来的素材
//	<root>/work/backups/         被替换音频的原始备份
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CSVConf 是某一张台词表的路径与手动覆盖项（空值表示自动探测）。
type CSVConf struct {
	Path      string          `json:"path,omitempty"`
	Encoding  string          `json:"encoding,omitempty"`
	Delimiter string          `json:"delimiter,omitempty"`
	HasHeader *bool           `json:"hasHeader,omitempty"`
	Strategy  string          `json:"strategy,omitempty"`
	Map       map[string]int  `json:"map,omitempty"`
}

// Library 是一个语音目录（SWAT / JUDGE / 任意含 .ogg 的文件夹）。
type Library struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Path    string              `json:"path"`
	AddedAt string              `json:"addedAt,omitempty"`
	CSV     map[string]*CSVConf `json:"csv,omitempty"`
}

// Config 是 work/config.json 的内容。
type Config struct {
	Current string    `json:"current"`
	Libs    []Library `json:"libs"`
}

// Paths 汇总所有运行期路径。
type Paths struct {
	Root     string
	Work     string
	Cache    string
	Uploads  string
	Backups  string
	Manifests string
	Assets   string
	BlankOGG string
}

// ResolveRoot 依次尝试 NAVEN_ROOT、可执行文件目录、当前目录。
// 可执行文件目录优先，保证打包后的 exe 放到哪都能找到自己的数据。
func ResolveRoot() string {
	if v := os.Getenv("NAVEN_ROOT"); v != "" {
		return filepath.Clean(v)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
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

// NewPaths 基于 root 组装路径并确保目录存在。
func NewPaths(root string) (Paths, error) {
	p := Paths{
		Root:      root,
		Work:      filepath.Join(root, "work"),
		Cache:     filepath.Join(root, "work", "cache"),
		Uploads:   filepath.Join(root, "work", "uploads"),
		Backups:   filepath.Join(root, "work", "backups"),
		Manifests: filepath.Join(root, "manifests"),
		Assets:    filepath.Join(root, "assets"),
	}
	p.BlankOGG = filepath.Join(p.Assets, "blank.ogg")
	for _, d := range []string{p.Work, p.Cache, p.Uploads, p.Backups, p.Manifests} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return p, err
		}
	}
	return p, nil
}

func (p Paths) ConfigFile() string { return filepath.Join(p.Work, "config.json") }
func (p Paths) DBFile() string     { return filepath.Join(p.Work, "app.db") }
func (p Paths) CacheFile(libID string) string {
	return filepath.Join(p.Cache, "index_"+libID+".json")
}
func (p Paths) BackupDir(libID string) string { return filepath.Join(p.Backups, libID) }

// Load 读取配置；不存在时返回空配置（首次运行由界面引导添加目录）。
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

// Save 原子写回配置。
func Save(p Paths, c *Config) error {
	raw, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}
	tmp := p.ConfigFile() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p.ConfigFile())
}

// Find 按 id 查库；id 为空时返回当前库。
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

// Slug 把目录名转成稳定的库 id。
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

// AddLibrary 登记一个目录；已登记过则直接返回。调用方负责 Save。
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
	lib := Library{
		ID:      id,
		Name:    filepath.Base(abs),
		Path:    abs,
		AddedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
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
