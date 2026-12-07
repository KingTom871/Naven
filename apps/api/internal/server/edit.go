package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"naven/internal/config"
	"naven/internal/dialogue"
	"naven/internal/safefile"
)

type editRequest struct {
	Key   string `json:"key"`
	Field string `json:"field"`
	Text  string `json:"text"`
}

// handleEditSet 记录一处台词改动；改成和原表一样就当撤销。
func (s *Server) handleEditSet(w http.ResponseWriter, r *http.Request) {
	var req editRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "请求格式不对")
		return
	}
	if req.Key == "" || (req.Field != "zh" && req.Field != "en") {
		httpError(w, http.StatusBadRequest, "需要 key 和 field(zh|en)")
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}

	t := s.loadTable(lib, req.Field)
	orig := ""
	if row, ok := t.ByKey[req.Key]; ok {
		orig = row.Text
	}
	if req.Text == orig {
		_ = s.store.DelEdit(lib.ID, req.Key, req.Field)
	} else if err := s.store.SetEdit(lib.ID, req.Key, req.Field, req.Text); err != nil {
		httpError(w, http.StatusInternalServerError, "保存失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleEditRevert 撤销某个 key 的改动（field 为空则中英一起撤）。
func (s *Server) handleEditRevert(w http.ResponseWriter, r *http.Request) {
	var req editRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Key == "" {
		httpError(w, http.StatusBadRequest, "缺少 key")
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}
	field := ""
	if req.Field == "zh" || req.Field == "en" {
		field = req.Field
	}
	if err := s.store.DelEdit(lib.ID, req.Key, field); err != nil {
		httpError(w, http.StatusInternalServerError, "撤销失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEditClear(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}
	if err := s.store.ClearEdits(lib.ID); err != nil {
		httpError(w, http.StatusInternalServerError, "清空失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---------------------------------------------------------------- 写回台词表

type writebackRequest struct {
	Which  string `json:"which"`
	DryRun bool   `json:"dryRun"`
}

type changeView struct {
	Key    string `json:"key"`
	Line   int    `json:"line"`
	Before string `json:"before"`
	After  string `json:"after"`
	Quoted bool   `json:"quoted"`
}

// pendingChanges 汇总"改过且和原表不同"的条目。
func (s *Server) pendingChanges(lib *config.Library, which string) (map[string]string, *dialogue.Table) {
	t := s.loadTable(lib, which)
	edits, _ := s.store.Edits(lib.ID)
	out := map[string]string{}
	for key, fields := range edits {
		v, ok := fields[which]
		if !ok {
			continue
		}
		orig := ""
		if row, ok := t.ByKey[key]; ok {
			orig = row.Text
		}
		if v != orig {
			out[key] = v
		}
	}
	return out, t
}

func (s *Server) handleWriteback(w http.ResponseWriter, r *http.Request) {
	var req writebackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Which != "zh" && req.Which != "en") {
		httpError(w, http.StatusBadRequest, "which 只能是 zh 或 en")
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}

	changes, t := s.pendingChanges(lib, req.Which)
	if len(changes) == 0 {
		httpError(w, http.StatusBadRequest, "没有需要写回的改动")
		return
	}
	if !t.Profile.OK {
		httpError(w, http.StatusBadRequest, "台词表读不了："+t.Profile.Error)
		return
	}

	plan, err := dialogue.PlanWrite(t.Profile.Path, t, changes)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "计算写回失败："+err.Error())
		return
	}

	views := make([]changeView, 0, len(plan.Changes))
	for _, c := range plan.Changes {
		views = append(views, changeView{Key: c.Key, Line: c.Line, Before: c.Before, After: c.After, Quoted: c.Quoted})
	}
	payload := map[string]any{
		"ok": true, "which": req.Which, "file": t.Profile.Name, "path": t.Profile.Path,
		"changes": views, "locked": plan.Locked, "missing": plan.Missing,
		"linesChanged": plan.LinesChanged,
		"bytesBefore":  len(plan.NewBytes), "bytesAfter": len(plan.NewBytes),
	}
	if req.DryRun {
		payload["dryRun"] = true
		writeJSON(w, http.StatusOK, payload)
		return
	}

	bak, err := safefile.Backup(t.Profile.Path, filepath.Join(s.paths.BackupDir(lib.ID), "csv"))
	if err != nil {
		httpError(w, http.StatusInternalServerError, "备份失败："+err.Error())
		return
	}
	if err := safefile.WriteAtomic(t.Profile.Path, plan.NewBytes); err != nil {
		httpError(w, http.StatusInternalServerError, "写入失败："+err.Error())
		return
	}
	for key := range changes {
		_ = s.store.DelEdit(lib.ID, key, req.Which)
	}
	payload["dryRun"] = false
	payload["written"] = len(plan.Changes)
	payload["backup"] = filepath.Base(bak)
	writeJSON(w, http.StatusOK, payload)
}

// handleCsvRestore 用备份覆盖台词表。
func (s *Server) handleCsvRestore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Which  string `json:"which"`
		Backup string `json:"backup"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Backup == "" {
		httpError(w, http.StatusBadRequest, "缺少备份文件名")
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}
	name := filepath.Base(req.Backup)
	bak := filepath.Join(s.paths.BackupDir(lib.ID), "csv", name)
	if _, err := os.Stat(bak); err != nil {
		httpError(w, http.StatusNotFound, "备份不存在")
		return
	}
	t := s.loadTable(lib, req.Which)
	if err := safefile.Copy(bak, t.Profile.Path); err != nil {
		httpError(w, http.StatusInternalServerError, "恢复失败："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "restored": name})
}

// handleBackups 列出当前库的台词表备份。
func (s *Server) handleBackups(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	items := []string{}
	if lib != nil {
		dir := filepath.Join(s.paths.BackupDir(lib.ID), "csv")
		if entries, err := os.ReadDir(dir); err == nil {
			for _, e := range entries {
				if strings.Contains(e.Name(), ".bak-") {
					items = append(items, e.Name())
				}
			}
			sort.Sort(sort.Reverse(sort.StringSlice(items)))
			if len(items) > 30 {
				items = items[:30]
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

// handleCsvSet 修改某张表的路径或读取方式。
func (s *Server) handleCsvSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Which     string         `json:"which"`
		Path      string         `json:"path"`
		Encoding  string         `json:"encoding"`
		Delimiter string         `json:"delimiter"`
		HasHeader *bool          `json:"hasHeader"`
		Strategy  string         `json:"strategy"`
		Map       map[string]int `json:"map"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || (body.Which != "zh" && body.Which != "en") {
		httpError(w, http.StatusBadRequest, "which 只能是 zh 或 en")
		return
	}
	if body.Path != "" {
		p := body.Path
		if !filepath.IsAbs(p) {
			p = filepath.Join(s.paths.Root, p)
		}
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			httpError(w, http.StatusBadRequest, "文件不存在")
			return
		}
		body.Path = p
	}

	s.mu.Lock()
	lib := s.cfg.Find("")
	if lib == nil {
		s.mu.Unlock()
		httpError(w, http.StatusConflict, "还没有选择素材库")
		return
	}
	if lib.CSV == nil {
		lib.CSV = map[string]*config.CSVConf{}
	}
	c := lib.CSV[body.Which]
	if c == nil {
		c = &config.CSVConf{}
		lib.CSV[body.Which] = c
	}
	applyStr := func(dst *string, v string) {
		if v == "" || v == "auto" {
			*dst = ""
		} else {
			*dst = v
		}
	}
	if body.Path == "" {
		c.Path = ""
	} else {
		c.Path = body.Path
	}
	applyStr(&c.Encoding, body.Encoding)
	applyStr(&c.Delimiter, body.Delimiter)
	applyStr(&c.Strategy, body.Strategy)
	c.HasHeader = body.HasHeader
	if len(body.Map) == 0 {
		c.Map = nil
	} else {
		c.Map = body.Map
	}
	if c.Path == "" && c.Encoding == "" && c.Delimiter == "" && c.HasHeader == nil &&
		c.Strategy == "" && c.Map == nil {
		delete(lib.CSV, body.Which)
	}
	if len(lib.CSV) == 0 {
		lib.CSV = nil
	}
	err := s.saveConfig()
	s.mu.Unlock()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "保存配置失败："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
