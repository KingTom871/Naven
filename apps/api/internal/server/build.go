package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"naven/internal/apperr"
	"naven/internal/safefile"
	"naven/internal/store"
)

type buildEntry struct {
	Key      string `json:"key"`
	Action   string `json:"action"`
	Material string `json:"material"`
}

type buildRequest struct {
	Mode    string       `json:"mode"`
	Confirm bool         `json:"confirm"`
	Entries []buildEntry `json:"entries"`
}

// handleBuild 直接把选中的文件替换掉：备份原始音频 -> 覆盖 -> 记账。
func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	var req buildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}
	if !req.Confirm {
		fail(w, http.StatusPreconditionRequired, apperr.New(apperr.NeedConfirm, "会覆盖源文件，需要确认"))
		return
	}
	if len(req.Entries) == 0 {
		fail(w, http.StatusBadRequest, apperr.New(apperr.NothingToDo, "没有选中任何文件"))
		return
	}

	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}

	blank := s.paths.BlankOGG
	started := time.Now()
	stamp := started.Format("20060102_150405")
	backupDir := filepath.Join(s.paths.BackupDir(lib.ID), "audio")

	counts := map[string]int{"material": 0, "blank": 0, "keep": 0}
	used := map[string]int{}
	var items []store.Item
	var rows [][]string
	freshBackups := 0
	replaced := 0

	for i, e := range req.Entries {
		key := strings.TrimSpace(e.Key)
		if key == "" {
			continue
		}
		src := filepath.Join(lib.Path, key+".ogg")
		if _, err := os.Stat(src); err != nil {
			fail(w, http.StatusBadRequest, apperr.New(apperr.FileMissing, "源文件不存在").WithHint("文件可能被移动或删除，刷新列表后重试").WithTech("key + \".ogg\""))
			return
		}
		if e.Action == "keep" {
			counts["keep"]++
			items = append(items, store.Item{Key: key, Action: "keep"})
			rows = append(rows, []string{fmt.Sprint(i + 1), key, "保留原音", "", ""})
			continue
		}

		var payload, material string
		switch e.Action {
		case "material":
			p, ok := s.uploadPath(e.Material)
			if !ok {
				fail(w, http.StatusBadRequest, apperr.New(apperr.MaterialGone, "素材已不在").WithHint("素材被删掉了，重新拖入").WithTech(e.Material))
				return
			}
			payload = p
			material = s.uploadName(e.Material)
			used[material]++
			counts["material"]++
		case "blank":
			if _, err := os.Stat(blank); err != nil {
				fail(w, http.StatusBadRequest, apperr.New(apperr.BlankMissing, "缺少 assets/blank.ogg").WithHint("程序目录下的 assets 文件夹被删了，重新解压一份"))
				return
			}
			payload = blank
			counts["blank"]++
		default:
			fail(w, http.StatusBadRequest, apperr.New(apperr.BadAction, "未知动作："+e.Action))
			return
		}

		// 第一次替换这个文件时留一份原始音频
		if _, ok := s.store.AudioBackup(lib.ID, key); !ok {
			if bak, err := safefile.Backup(src, backupDir); err == nil {
				info, _ := os.Stat(bak)
				size := int64(0)
				if info != nil {
					size = info.Size()
				}
				_ = s.store.AddAudioBackup(lib.ID, key, bak, size)
				freshBackups++
			}
		}
		if err := safefile.Copy(payload, src); err != nil {
			fail(w, http.StatusInternalServerError, apperr.New(apperr.AudioWrite, "写入失败："+key).WithHint("目标文件可能被占用或没有写权限"))
			return
		}

		info, _ := os.Stat(src)
		var size int64
		if info != nil {
			size = info.Size()
		}
		items = append(items, store.Item{Key: key, Action: e.Action, Material: material, Bytes: size})
		rows = append(rows, []string{
			fmt.Sprint(i + 1), key,
			map[string]string{"material": "替换", "blank": "留白"}[e.Action],
			material, fmt.Sprint(size),
		})
		replaced++
	}

	// 清单落盘
	manDir := filepath.Join(s.paths.Manifests, lib.ID)
	_ = os.MkdirAll(manDir, 0o755)
	manName := "manifest_" + stamp + ".csv"
	manPath := filepath.Join(manDir, manName)
	_ = writeManifest(manPath, rows)

	buildID, err := s.store.AddBuild(lib.ID, req.Mode, counts, replaced,
		lib.ID+"/"+manName, items, time.Since(started).Seconds())
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.HistoryAdd, "记录失败").WithHint("数据目录\\work\\app.db 可能被占用").WithTech(err.Error()))
		return
	}
	s.InvalidateIndex()

	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "buildId": buildID,
		"counts": counts, "total": replaced,
		"replaced": replaced, "freshBackups": freshBackups,
		"backupDir": backupDir,
		"manifest":  manName,
		"elapsed":   time.Since(started).Seconds(),
	})
}

func (s *Server) uploadName(id string) string {
	for _, u := range s.listUploads() {
		if u.ID == id {
			return u.Name
		}
	}
	return id
}

func writeManifest(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"序号", "文件", "动作", "来源素材", "字节数"})
	for _, r := range rows {
		_ = w.Write(r)
	}
	w.Flush()
	return w.Error()
}

// ---------------------------------------------------------------- 还原

type revertRequest struct {
	ID      int64 `json:"id"`
	Restore bool  `json:"restore"`
}

// handleHistoryDelete 删一批记录；restore=true 时把仍由它决定的文件还原成原始音频。
func (s *Server) handleHistoryDelete(w http.ResponseWriter, r *http.Request) {
	var req revertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == 0 {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少批次 id"))
		return
	}
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}

	restored := 0
	if req.Restore {
		items, err := s.store.BuildItems(req.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, apperr.New(apperr.HistoryRead, "读取批次失败"))
			return
		}
		marks, _ := s.store.Marks(lib.ID)
		for _, it := range items {
			m, ok := marks[it.Key]
			if !ok || m.Build != req.ID {
				continue // 已被后续批次覆盖，不回滚
			}
			bak, ok := s.store.AudioBackup(lib.ID, it.Key)
			if !ok {
				continue
			}
			if _, err := os.Stat(bak); err != nil {
				continue
			}
			if err := safefile.Copy(bak, filepath.Join(lib.Path, it.Key+".ogg")); err == nil {
				restored++
			}
		}
	}

	if _, err := s.store.DeleteBuild(lib.ID, req.ID); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.HistoryDelete, "删除记录失败"))
		return
	}
	if restored > 0 {
		s.InvalidateIndex()
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "restored": restored})
}

// handleHistory 返回全量历史（分页）。
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": []store.Build{}, "count": 0})
		return
	}
	limit := 120
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := fmt.Sscanf(v, "%d", &limit); err == nil && n == 1 {
			if limit < 1 {
				limit = 1
			}
			if limit > 500 {
				limit = 500
			}
		}
	}
	items, _ := s.store.ListBuilds(lib.ID, limit)
	if items == nil {
		items = []store.Build{}
	}
	count, _ := s.store.CountBuilds(lib.ID)
	stats, _ := s.store.Stats(lib.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "items": items, "count": count, "stats": stats,
	})
}
