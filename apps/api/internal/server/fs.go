package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"naven/internal/apperr"
	"naven/internal/config"
)

type fsRoot struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// handleFSRoots 列出盘符和常用目录。
func (s *Server) handleFSRoots(w http.ResponseWriter, r *http.Request) {
	var roots []fsRoot
	if runtime.GOOS == "windows" {
		for c := 'A'; c <= 'Z'; c++ {
			p := string(c) + ":\\"
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				roots = append(roots, fsRoot{Name: string(c) + ":", Path: p})
			}
		}
	} else {
		roots = append(roots, fsRoot{Name: "/", Path: "/"})
	}
	home, _ := os.UserHomeDir()
	for _, sub := range []struct{ name, dir string }{
		{"桌面", "Desktop"}, {"下载", "Downloads"}, {"文档", "Documents"},
	} {
		p := filepath.Join(home, sub.dir)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			roots = append(roots, fsRoot{Name: sub.name, Path: p})
		}
	}
	roots = append(roots, fsRoot{Name: "程序目录", Path: s.paths.Root})
	roots = append(roots, fsRoot{Name: "用户目录", Path: home})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "roots": roots})
}

// handleFSList 列出某个目录下的子目录，顺带报告有多少 .ogg。
func (s *Server) handleFSList(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("path")
	if raw == "" {
		raw = s.paths.Root
	}
	dir := filepath.Clean(raw)

	entries, err := os.ReadDir(dir)
	if err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.DirUnreadable, "读不了这个目录").WithHint("确认目录没被删除或改名，也没有被其它程序占用"))
		return
	}
	type dirItem struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	var dirs []dirItem
	ogg, hasZH, hasEN := 0, false, false
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, dirItem{Name: name, Path: filepath.Join(dir, name)})
			continue
		}
		switch strings.ToLower(name) {
		case "sub_zh.csv":
			hasZH = true
		case "sub_en.csv":
			hasEN = true
		}
		if strings.EqualFold(filepath.Ext(name), ".ogg") {
			ogg++
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})

	parent := filepath.Dir(dir)
	if parent == dir {
		parent = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "path": dir, "parent": parent, "dirs": dirs,
		"ogg": ogg, "zh": hasZH, "en": hasEN,
	})
}

// handleLibAdd 登记一个语音目录。
func (s *Server) handleLibAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Path) == "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请填写目录路径").WithHint("把完整路径粘到输入框，例如 D:\\Audio\\SWAT"))
		return
	}
	dir := filepath.Clean(body.Path)
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		fail(w, http.StatusBadRequest, apperr.New(apperr.LibPathBad, "目录不存在").WithHint("路径可能被移动或删除，可以用下面的程序目录或盘符重新找"))
		return
	}
	entries, _ := os.ReadDir(dir)
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".ogg") {
			count++
		}
	}
	if count == 0 {
		fail(w, http.StatusBadRequest, apperr.New(apperr.LibNoOgg, "这个目录里没有 .ogg 文件").WithHint("选中直接包含 .ogg 的那一层目录，而不是它的上级"))
		return
	}

	s.mu.Lock()
	lib := s.cfg.AddLibrary(dir)
	err = s.saveConfig()
	s.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.ConfigWrite, "保存配置失败").WithHint("多为配置目录没有写权限，检查杀毒软件的“受控文件夹访问”，或把程序放到可写目录").WithTech(err.Error()))
		return
	}
	s.InvalidateIndex()

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "lib": lib, "ogg": count})
}

func (s *Server) handleLibSelect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少 id"))
		return
	}
	s.mu.Lock()
	if s.cfg.Find(body.ID) == nil {
		s.mu.Unlock()
		fail(w, http.StatusNotFound, apperr.New(apperr.LibMissing, "没有这个素材库").WithHint("列表可能已被清空，刷新页面后重新添加目录"))
		return
	}
	s.cfg.Current = body.ID
	err := s.saveConfig()
	s.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.ConfigWrite, "保存配置失败").WithHint("多为配置目录没有写权限，检查杀毒软件的“受控文件夹访问”，或把程序放到可写目录").WithTech(err.Error()))
		return
	}
	s.InvalidateIndex()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLibRemove(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID    string `json:"id"`
		Purge bool   `json:"purge"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少 id"))
		return
	}
	s.mu.Lock()
	lib := s.cfg.Find(body.ID)
	if lib == nil {
		s.mu.Unlock()
		fail(w, http.StatusNotFound, apperr.New(apperr.LibMissing, "没有这个素材库").WithHint("列表可能已被清空，刷新页面后重新添加目录"))
		return
	}
	var keep []config.Library
	for _, l := range s.cfg.Libs {
		if l.ID != body.ID {
			keep = append(keep, l)
		}
	}
	s.cfg.Libs = keep
	if s.cfg.Current == body.ID {
		s.cfg.Current = ""
		if len(keep) > 0 {
			s.cfg.Current = keep[0].ID
		}
	}
	err := s.saveConfig()
	s.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.ConfigWrite, "保存配置失败").WithHint("多为配置目录没有写权限，检查杀毒软件的“受控文件夹访问”，或把程序放到可写目录").WithTech(err.Error()))
		return
	}

	if body.Purge {
		_ = s.store.PurgeLib(body.ID)
		_ = os.RemoveAll(s.paths.BackupDir(body.ID))
		_ = os.Remove(s.paths.CacheFile(body.ID))
	}
	s.InvalidateIndex()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
