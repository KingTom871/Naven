package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"naven/internal/apperr"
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
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}
	if req.Key == "" || (req.Field != "zh" && req.Field != "en") {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "需要 key 和 field(zh|en)"))
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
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
		fail(w, http.StatusInternalServerError, apperr.New(apperr.EditSave, "保存失败").WithTech(err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleEditRevert 撤销某个 key 的改动（field 为空则中英一起撤）。
func (s *Server) handleEditRevert(w http.ResponseWriter, r *http.Request) {
	var req editRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Key == "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少 key"))
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}
	field := ""
	if req.Field == "zh" || req.Field == "en" {
		field = req.Field
	}
	if err := s.store.DelEdit(lib.ID, req.Key, field); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.EditRevert, "撤销失败").WithTech(err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEditClear(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}
	if err := s.store.ClearEdits(lib.ID); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.EditClear, "清空失败").WithTech(err.Error()))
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
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "which 只能是 zh 或 en"))
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}

	changes, t := s.pendingChanges(lib, req.Which)
	if len(changes) == 0 {
		fail(w, http.StatusBadRequest, apperr.New(apperr.CsvNoChanges, "没有需要写回的改动").WithHint("先在列表里改几条台词，改动会显示在台词表卡片下方"))
		return
	}
	if !t.Profile.OK {
		fail(w, http.StatusBadRequest, apperr.New(apperr.CsvUnreadable, "台词表读不了").WithHint("点台词表卡片的「调整」，换一种编码或读法试试").WithTech(t.Profile.Error))
		return
	}

	plan, err := dialogue.PlanWrite(t.Profile.Path, t, changes)
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.CsvPlanFail, "计算写回失败").WithHint("文件可能在别处被改过，刷新后重试").WithTech(err.Error()))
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
		fail(w, http.StatusInternalServerError, apperr.New(apperr.CsvBackupFail, "备份失败").WithHint("检查数据目录\\work\\backups 是否可写").WithTech(err.Error()))
		return
	}
	if err := safefile.WriteAtomic(t.Profile.Path, plan.NewBytes); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.CsvWriteFail, "写入失败").WithHint("台词表可能被其它程序占用（比如 Excel），关掉再试").WithTech(err.Error()))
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
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少备份文件名"))
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}
	name := filepath.Base(req.Backup)
	bak := filepath.Join(s.paths.BackupDir(lib.ID), "csv", name)
	if _, err := os.Stat(bak); err != nil {
		fail(w, http.StatusNotFound, apperr.New(apperr.CsvNoBackup, "备份不存在").WithHint("备份可能被手动删掉了"))
		return
	}
	t := s.loadTable(lib, req.Which)
	if err := safefile.Copy(bak, t.Profile.Path); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.CsvRestoreFail, "恢复失败").WithHint("目标文件可能被占用，关掉占用它的程序").WithTech(err.Error()))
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
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "which 只能是 zh 或 en"))
		return
	}
	if body.Path != "" {
		p := body.Path
		if !filepath.IsAbs(p) {
			p = filepath.Join(s.paths.Root, p)
		}
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			fail(w, http.StatusBadRequest, apperr.New(apperr.FileMissing, "文件不存在"))
			return
		}
		body.Path = p
	}

	s.mu.Lock()
	lib := s.cfg.Find("")
	if lib == nil {
		s.mu.Unlock()
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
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
		fail(w, http.StatusInternalServerError, apperr.New(apperr.ConfigWrite, "保存配置失败").WithHint("检查配置目录是否可写").WithTech(err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
