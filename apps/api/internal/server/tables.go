package server

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"naven/internal/config"
	"naven/internal/dialogue"
)

// 台词表按 (路径, 大小, 修改时间, 覆盖项) 缓存，避免每次请求都重新解析。
type tableEntry struct {
	size, mtime int64
	key         string
	table       *dialogue.Table
}

type tableCache struct {
	mu sync.Mutex
	m   map[string]tableEntry
}

func newTableCache() *tableCache { return &tableCache{m: map[string]tableEntry{}} }

func (c *tableCache) get(path, key string) (*dialogue.Table, bool) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[path]
	if !ok || e.key != key || e.size != st.Size() || e.mtime != st.ModTime().Unix() {
		return nil, false
	}
	return e.table, true
}

func (c *tableCache) put(path, key string, t *dialogue.Table) {
	st, err := os.Stat(path)
	if err != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[path] = tableEntry{size: st.Size(), mtime: st.ModTime().Unix(), key: key, table: t}
}

// dialogueTarget 找出某张表该读哪个文件、带哪些覆盖项。
func (s *Server) dialogueTarget(lib *config.Library, which string) (string, dialogue.Options) {
	def := "sub_zh.csv"
	if which == "en" {
		def = "sub_en.csv"
	}
	path := filepath.Join(lib.Path, def)
	var opts dialogue.Options
	if lib.CSV == nil {
		return path, opts
	}
	c := lib.CSV[which]
	if c == nil {
		return path, opts
	}
	if c.Path != "" {
		path = c.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(s.paths.Root, path)
		}
	}
	opts.Encoding = c.Encoding
	opts.Delimiter = c.Delimiter
	opts.HasHeader = c.HasHeader
	opts.Strategy = c.Strategy
	if len(c.Map) > 0 {
		cols := dialogue.Columns{Key: 0, Text: 1}
		if v, ok := c.Map["key"]; ok {
			cols.Key = v
		}
		if v, ok := c.Map["text"]; ok {
			cols.Text = v
		}
		if v, ok := c.Map["ctx"]; ok {
			cols.Ctx = &v
		}
		opts.Map = &cols
	}
	return path, opts
}

// loadTable 读并缓存一张表。文件不存在时返回一份带 error 的空画像。
func (s *Server) loadTable(lib *config.Library, which string) *dialogue.Table {
	path, opts := s.dialogueTarget(lib, which)
	key := optsKey(opts)
	if t, ok := s.tables.get(path, key); ok {
		return t
	}
	if _, err := os.Stat(path); err != nil {
		return &dialogue.Table{
			Profile: dialogue.Profile{Name: filepath.Base(path), Path: path,
				Error: "文件不存在", Override: opts},
			ByKey: map[string]dialogue.Row{},
		}
	}
	t := dialogue.Load(path, opts)
	s.tables.put(path, key, t)
	return t
}

func optsKey(o dialogue.Options) string {
	s := o.Encoding + "|" + o.Delimiter + "|" + o.Strategy
	if o.HasHeader != nil {
		if *o.HasHeader {
			s += "|h1"
		} else {
			s += "|h0"
		}
	}
	if o.Map != nil {
		s += "|m"
	}
	return s
}

func (s *Server) now() string { return time.Now().Format("2006-01-02 15:04:05") }
