// Package server 提供本地 HTTP 服务：JSON 接口 + 音频流 + 内嵌前端。
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"naven/internal/apperr"
	"naven/internal/audio"
	"naven/internal/config"
	"naven/internal/store"
	"naven/internal/update"
)

// Server 持有运行期状态。索引按库缓存，避免每次请求重扫。
type Server struct {
	paths config.Paths
	mu    sync.RWMutex
	cfg   *config.Config

	idxMu   sync.Mutex
	idxLib  string
	idxSign string
	idx     *audio.Index
	sigAt   time.Time

	tables *tableCache
	store  *store.Store
	upd    *update.Manager

	uploadMu sync.Mutex
	prefs    config.Prefs
}

// New 加载配置并准备目录。upd 负责检查与安装更新，不能为空。
func New(p config.Paths, upd *update.Manager) (*Server, error) {
	cfg, err := config.Load(p)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(p.DBFile())
	if err != nil {
		return nil, err
	}
	prefs := config.LoadPrefs(p)
	if prefs.Update != nil {
		upd.SetProxy(prefs.Update.Proxy)
	}
	return &Server{paths: p, cfg: cfg, tables: newTableCache(), store: st,
		prefs: prefs, upd: upd}, nil
}

// Handler 组装全部路由。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /docs/", http.StripPrefix("/docs/",
		http.FileServer(http.Dir(filepath.Join(s.paths.Root, "docs")))))
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/prefs", s.handlePrefsGet)
	mux.HandleFunc("POST /api/prefs", s.handlePrefsSet)
	mux.HandleFunc("GET /api/data", s.handleData)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /audio/", s.handleAudio)
	mux.HandleFunc("GET /material/", s.handleMaterial)
	mux.HandleFunc("GET /blank.ogg", s.handleBlank)
	mux.HandleFunc("GET /api/fs/roots", s.handleFSRoots)
	mux.HandleFunc("GET /api/fs/list", s.handleFSList)
	mux.HandleFunc("GET /api/history", s.handleHistory)
	mux.HandleFunc("POST /api/lib/add", s.handleLibAdd)
	mux.HandleFunc("POST /api/lib/select", s.handleLibSelect)
	mux.HandleFunc("POST /api/lib/remove", s.handleLibRemove)
	mux.HandleFunc("POST /api/upload", s.handleUpload)
	mux.HandleFunc("POST /api/upload/delete", s.handleUploadDelete)
	mux.HandleFunc("POST /api/upload/clear", s.handleUploadClear)
	mux.HandleFunc("POST /api/upload/reorder", s.handleUploadReorder)
	mux.HandleFunc("POST /api/build", s.handleBuild)
	mux.HandleFunc("POST /api/history/delete", s.handleHistoryDelete)
	mux.HandleFunc("POST /api/edit/set", s.handleEditSet)
	mux.HandleFunc("POST /api/edit/revert", s.handleEditRevert)
	mux.HandleFunc("POST /api/edit/clear", s.handleEditClear)
	mux.HandleFunc("POST /api/csv/writeback", s.handleWriteback)
	mux.HandleFunc("POST /api/csv/restore", s.handleCsvRestore)
	mux.HandleFunc("POST /api/csv/set", s.handleCsvSet)
	mux.HandleFunc("POST /api/pak", s.handlePak)
	mux.HandleFunc("POST /api/pak/unpack", s.handlePakUnpack)
	mux.HandleFunc("GET /api/backups", s.handleBackups)
	mux.HandleFunc("GET /api/update/state", s.handleUpdateState)
	mux.HandleFunc("POST /api/update/check", s.handleUpdateCheck)
	mux.HandleFunc("POST /api/update/download", s.handleUpdateDownload)
	mux.HandleFunc("POST /api/update/cancel", s.handleUpdateCancel)
	mux.HandleFunc("POST /api/update/apply", s.handleUpdateApply)
	mux.HandleFunc("POST /api/update/skip", s.handleUpdateSkip)
	mux.HandleFunc("POST /api/update/notice/dismiss", s.handleUpdateNoticeDismiss)
	mux.Handle("/", s.staticHandler())
	return withLogging(mux)
}

// ---------------------------------------------------------------- 基础接口

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"name":      "naven",
		"version":   Version,
		"commit":    Commit,
		"built":     Built,
		"updatable": s.upd != nil && s.upd.Updatable(),
		"root":      s.paths.Root,
	})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"libs":    cfg.Libs,
		"current": cfg.Current,
		"blank":   fileExists(s.paths.BlankOGG),
		"uploads": s.listUploads(),
		"pak": map[string]any{
			"tool":        s.repakTool() != "",
			"dir":         s.paths.Packs,
			"prefix":      pakPrefix,
			"mount":       pakMountPoint,
			"version":     pakVersion,
			"compression": pakCompression,
		},
	})
}

// ---------------------------------------------------------------- 索引

// EnsureIndex 返回当前库的索引；签名变化时重扫。
func (s *Server) EnsureIndex() (*audio.Index, *config.Library) {
	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		return nil, nil
	}

	s.idxMu.Lock()
	defer s.idxMu.Unlock()

	// 签名要 stat 全部文件（2737 个约 0.5s），短时间内复用上次结果；
	// 替换文件后调用 InvalidateIndex 立即失效。
	sig := s.idxSign
	if s.idx == nil || s.idxLib != lib.ID || time.Since(s.sigAt) > 2*time.Second {
		sig = audio.Signature(lib.Path)
		s.sigAt = time.Now()
	}
	if s.idx != nil && s.idxLib == lib.ID && s.idxSign == sig {
		return s.idx, lib
	}
	cacheFile := s.paths.CacheFile(lib.ID)
	if ix := audio.Cached(cacheFile, sig); ix != nil {
		s.idx, s.idxLib, s.idxSign = ix, lib.ID, sig
		return ix, lib
	}
	ix, err := audio.Build(lib.Path, lib.ID)
	if err != nil {
		log.Printf("扫描失败 %s: %v", lib.Path, err)
		return nil, lib
	}
	ix.Store(cacheFile)
	s.idx, s.idxLib, s.idxSign = ix, lib.ID, sig
	return ix, lib
}

// InvalidateIndex 丢弃当前索引缓存（替换音频、切库后调用）。
func (s *Server) InvalidateIndex() {
	s.idxMu.Lock()
	s.idx = nil
	s.idxSign = ""
	s.idxMu.Unlock()
}

// ---------------------------------------------------------------- /api/data

type slotView struct {
	audio.Slot
	ZH       string      `json:"zh"`
	EN       string      `json:"en"`
	Ctx      string      `json:"ctx"`
	HasZH    bool        `json:"hasZh"`
	HasEN    bool        `json:"hasEn"`
	ZHEdited bool        `json:"zhEdited,omitempty"`
	ENEdited bool        `json:"enEdited,omitempty"`
	ZHOrig   string      `json:"zhOrig,omitempty"`
	ENOrig   string      `json:"enOrig,omitempty"`
	Mark     *store.Mark `json:"mark"`
}

type familyView struct {
	Tag    string     `json:"tag"`
	Family string     `json:"family"`
	Label  string     `json:"label"`
	Count  int        `json:"count"`
	Done   int        `json:"done"`
	Slots  []slotView `json:"slots"`
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfgCopy := *s.cfg
	s.mu.RUnlock()

	ix, lib := s.EnsureIndex()
	if lib == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "empty": true, "libs": cfgCopy.Libs, "current": cfgCopy.Current,
			"lib": nil, "families": []any{}, "tags": []string{},
			"totals": map[string]int{"files": 0, "families": 0, "missingZh": 0, "missingEn": 0, "done": 0},
			"csv":    map[string]any{}, "history": map[string]any{"count": 0, "builds": []any{}},
			"editStats": map[string]int{"total": 0, "zh": 0, "en": 0},
		})
		return
	}

	zhT := s.loadTable(lib, "zh")
	enT := s.loadTable(lib, "en")
	marks, _ := s.store.Marks(lib.ID)
	edits, _ := s.store.Edits(lib.ID)

	fams := ix.Families()
	out := make([]familyView, 0, len(fams))
	tags := map[string]bool{}
	files, missZH, missEN, done := 0, 0, 0, 0
	editZH, editEN := 0, 0
	editKeys := map[string]bool{}

	for _, f := range fams {
		tags[f.Tag] = true
		files += f.Count
		fv := familyView{Tag: f.Tag, Family: f.Family, Label: f.Label, Count: f.Count}
		fv.Slots = make([]slotView, 0, len(f.Slots))
		for _, sl := range f.Slots {
			sv := slotView{Slot: sl}

			if row, ok := zhT.ByKey[sl.Key]; ok && row.Text != "" {
				sv.ZH, sv.HasZH, sv.Ctx = row.Text, true, row.Ctx
			}
			if row, ok := enT.ByKey[sl.Key]; ok && row.Text != "" {
				sv.EN, sv.HasEN = row.Text, true
				if sv.Ctx == "" {
					sv.Ctx = row.Ctx
				}
			}
			if e, ok := edits[sl.Key]; ok {
				if v, has := e["zh"]; has && v != sv.ZH {
					sv.ZHOrig, sv.ZH, sv.HasZH, sv.ZHEdited = sv.ZH, v, true, true
					editZH++
					editKeys[sl.Key] = true
				}
				if v, has := e["en"]; has && v != sv.EN {
					sv.ENOrig, sv.EN, sv.HasEN, sv.ENEdited = sv.EN, v, true, true
					editEN++
					editKeys[sl.Key] = true
				}
			}
			if m, ok := marks[sl.Key]; ok {
				m := m
				sv.Mark = &m
				fv.Done++
				done++
			}
			if !sv.HasZH {
				missZH++
			}
			if !sv.HasEN {
				missEN++
			}
			fv.Slots = append(fv.Slots, sv)
		}
		out = append(out, fv)
	}

	count, _ := s.store.CountBuilds(lib.ID)
	builds, _ := s.store.ListBuilds(lib.ID, 12)
	dbStats, _ := s.store.Stats(lib.ID)
	if builds == nil {
		builds = []store.Build{}
	}
	keys := make([]string, 0, len(editKeys))
	for k := range editKeys {
		keys = append(keys, k)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"empty":   false,
		"lib":     lib,
		"libs":    cfgCopy.Libs,
		"current": cfgCopy.Current,
		"source":  filepath.Base(lib.Path),
		"totals": map[string]int{
			"files": files, "families": len(out),
			"missingZh": missZH, "missingEn": missEN, "done": done,
			"zhRows": len(zhT.ByKey), "enRows": len(enT.ByKey),
		},
		"tags":     sortedTags(tags),
		"families": out,
		"csv":      map[string]any{"zh": zhT.Profile, "en": enT.Profile},
		"history": map[string]any{
			"count": count, "builds": builds, "db": dbStats,
		},
		"editStats": map[string]any{
			"total": editZH + editEN, "zh": editZH, "en": editEN, "keys": keys,
		},
	})
}

func sortedTags(m map[string]bool) []string {
	order := map[string]int{"CALL": 0, "RESPONSE": 1, "NONE": 2}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			a, b := out[i], out[j]
			oa, ob := order[a], order[b]
			if oa > ob || (oa == ob && a > b) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// ---------------------------------------------------------------- 音频

// handleAudio 以 /audio/<key>.ogg 提供源文件，支持 Range（拖动进度条）。
func (s *Server) handleAudio(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimPrefix(r.URL.Path, "/audio/")
	if name, err := url.PathUnescape(raw); err == nil {
		raw = name
	}
	key := strings.TrimSuffix(filepath.Base(raw), filepath.Ext(raw))

	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库，或点「添加目录」"))
		return
	}
	full := filepath.Join(lib.Path, key+".ogg")
	if !isInside(lib.Path, full) {
		fail(w, http.StatusForbidden, apperr.New(apperr.BadPath, "非法路径"))
		return
	}
	f, err := os.Open(full)
	if err != nil {
		fail(w, http.StatusNotFound, apperr.New(apperr.FileMissing, "文件不存在"))
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.AudioRead, "读取状态失败"))
		return
	}
	w.Header().Set("Content-Type", "audio/ogg")
	w.Header().Set("Cache-Control", "no-store, must-revalidate")
	// ServeContent 负责 Range / Content-Length / 206
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}

// serveFile 以音频方式输出，支持 Range。
func serveFile(w http.ResponseWriter, r *http.Request, path string) {
	f, err := os.Open(path)
	if err != nil {
		fail(w, http.StatusNotFound, apperr.New(apperr.FileMissing, "文件不存在"))
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.AudioRead, "读取失败"))
		return
	}
	w.Header().Set("Content-Type", "audio/ogg")
	w.Header().Set("Cache-Control", "no-store, must-revalidate")
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}

func (s *Server) handleBlank(w http.ResponseWriter, r *http.Request) {
	serveFile(w, r, s.paths.BlankOGG)
}

// ---------------------------------------------------------------- 静态资源

func (s *Server) staticHandler() http.Handler {
	indexPath := filepath.Join(s.paths.Web, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.ReplaceAll(placeholderPage, "{{WEB}}", s.paths.Web)))
		})
	}

	fsys := http.Dir(s.paths.Web)
	fileServer := http.FileServer(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if clean == "" {
			clean = "index.html"
		}
		if _, err := os.Stat(filepath.Join(s.paths.Web, filepath.FromSlash(clean))); err != nil {
			// 前端是单页应用，未知路径回落到 index.html
			w.Header().Set("Cache-Control", "no-store, must-revalidate")
			http.ServeFile(w, r, indexPath)
			return
		}
		if strings.HasPrefix(clean, "assets/") {
			// 文件名带哈希，可以长期缓存
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			// index.html 一律不缓存，否则改了前端用户看到的还是旧页面
			w.Header().Set("Cache-Control", "no-store, must-revalidate")
		}
		fileServer.ServeHTTP(w, r)
	})
}

// saveConfig 落盘配置。文档目录不可写时切到程序目录重试，避免整个操作失败。
// 调用方需持有 s.mu。
func (s *Server) saveConfig() error {
	err := config.Save(s.paths, s.cfg)
	if err == nil {
		return nil
	}
	log.Printf("配置写入失败（%s）：%v", s.paths.Config, err)
	last := err
	for _, dir := range config.FallbackConfigDirs(s.paths) {
		if dir == s.paths.Config {
			continue
		}
		s.paths.Config = dir
		if err := config.Save(s.paths, s.cfg); err != nil {
			log.Printf("备用配置目录不可写（%s）：%v", dir, err)
			last = err
			continue
		}
		log.Printf("配置已改写到 %s", dir)
		if err := config.SavePrefs(s.paths, s.prefs); err != nil {
			log.Printf("偏好写入新目录失败：%v", err)
		}
		return nil
	}
	return last
}

// ---------------------------------------------------------------- 工具

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// fail 输出一条带错误码的失败响应，并把它记进响应头供日志中间件读取。
func fail(w http.ResponseWriter, status int, d apperr.Detail) {
	if d.Code != "" {
		w.Header().Set("X-Naven-Code", string(d.Code))
	}
	writeJSON(w, status, d.JSON())
}

// httpError 用于没有具体错误码的兜底情况。
func httpError(w http.ResponseWriter, status int, msg string) {
	fail(w, status, apperr.New(apperr.Internal, msg))
}

// statusRecorder 记录状态码，方便中间件统一打日志。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// withLogging 只记失败请求，正常请求不刷屏。
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(rec, r)
		if rec.status < 400 {
			return
		}
		code := rec.Header().Get("X-Naven-Code")
		if code == "" {
			code = string(apperr.Internal)
		}
		log.Printf("%s %s %d [%s] %dms", r.Method, r.URL.Path, rec.status, code,
			time.Since(start).Milliseconds())
	})
}

func isInside(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

const placeholderPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<title>Naven</title><style>
body{margin:0;height:100vh;display:grid;place-items:center;background:#100D19;color:#E9E4F5;
font:14px/1.6 "Segoe UI","Microsoft YaHei UI",system-ui,sans-serif}
code{background:#1F1830;padding:2px 6px;border-radius:5px;color:#C9B8FF}
p{color:#928AA8}
</style></head><body><div style="text-align:center">
<h2>Naven 后端已启动</h2>
<p>没找到前端目录：<code>{{WEB}}</code></p>
<p>把构建好的 <code>web/</code> 放到程序旁边，或开发时用 <code>cd apps/web &amp;&amp; npm run dev</code>。</p>
<p>接口自检：<code>/api/health</code></p>
</div></body></html>`
