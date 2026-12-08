package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"naven/internal/apperr"
	"naven/internal/audio"
	"naven/internal/safefile"
)

// Upload 是拖进素材池的一个文件。
type Upload struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Bytes    int64   `json:"bytes"`
	Seconds  float64 `json:"seconds"`
	Channels int     `json:"channels"`
	Rate     int     `json:"rate"`
	Order    int     `json:"order"`
}

func (s *Server) orderFile() string { return filepath.Join(s.paths.Uploads, "order.json") }

func (s *Server) readOrder() []string {
	raw, err := os.ReadFile(s.orderFile())
	if err != nil {
		return nil
	}
	var ids []string
	if json.Unmarshal(raw, &ids) != nil {
		return nil
	}
	return ids
}

func (s *Server) writeOrder(ids []string) {
	raw, _ := json.Marshal(ids)
	_ = safefile.WriteAtomic(s.orderFile(), raw)
}

// listUploads 按拖入顺序返回素材。
func (s *Server) listUploads() []Upload {
	entries, err := os.ReadDir(s.paths.Uploads)
	if err != nil {
		return []Upload{}
	}
	byID := map[string]Upload{}
	for _, e := range entries {
		if e.IsDir() || e.Name() == "order.json" {
			continue
		}
		id, name, ok := strings.Cut(e.Name(), "__")
		if !ok {
			continue
		}
		full := filepath.Join(s.paths.Uploads, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		meta := audio.ReadMeta(full)
		byID[id] = Upload{ID: id, Name: name, Bytes: info.Size(),
			Seconds: meta.Seconds, Channels: meta.Channels, Rate: meta.Rate}
	}

	out := make([]Upload, 0, len(byID))
	seen := map[string]bool{}
	for _, id := range s.readOrder() {
		if u, ok := byID[id]; ok {
			out = append(out, u)
			seen[id] = true
		}
	}
	var rest []Upload
	for id, u := range byID {
		if !seen[id] {
			rest = append(rest, u)
		}
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].Name < rest[j].Name })
	out = append(out, rest...)
	for i := range out {
		out[i].Order = i + 1
	}
	return out
}

func (s *Server) uploadPath(id string) (string, bool) {
	entries, err := os.ReadDir(s.paths.Uploads)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), id+"__") {
			return filepath.Join(s.paths.Uploads, e.Name()), true
		}
	}
	return "", false
}

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func sanitizeName(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case '\\', '/', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, name)
	name = strings.Trim(name, ". ")
	if name == "" {
		return "material.ogg"
	}
	return name
}

// handleUpload 接收原始字节，文件名放在 X-Filename 里。
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	name := sanitizeName(r.Header.Get("X-Filename"))
	if !strings.EqualFold(filepath.Ext(name), ".ogg") {
		fail(w, http.StatusUnsupportedMediaType, apperr.New(apperr.UploadType, "只接受 .ogg 文件").WithHint("Naven 只吃 Ogg Vorbis，其它格式先用工具转码"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if err != nil || len(body) < 4 {
		fail(w, http.StatusBadRequest, apperr.New(apperr.UploadRead, "读取上传内容失败"))
		return
	}
	if string(body[:4]) != "OggS" {
		fail(w, http.StatusUnsupportedMediaType, apperr.New(apperr.UploadNotOgg, "文件头不是 OggS，可能只是改了后缀").WithHint("把文件转成真正的 Ogg Vorbis，改名骗不过去"))
		return
	}

	id := newID()
	if err := os.WriteFile(filepath.Join(s.paths.Uploads, id+"__"+name), body, 0o644); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.UploadSave, "保存失败").WithHint("检查数据目录\\work\\uploads 是否有写权限").WithTech(err.Error()))
		return
	}
	s.uploadMu.Lock()
	order := append(s.readOrder(), id)
	s.writeOrder(order)
	s.uploadMu.Unlock()

	items := s.listUploads()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

func (s *Server) handleUploadDelete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if p, ok := s.uploadPath(body.ID); ok {
		_ = os.Remove(p)
	}
	s.uploadMu.Lock()
	var keep []string
	for _, id := range s.readOrder() {
		if id != body.ID {
			keep = append(keep, id)
		}
	}
	s.writeOrder(keep)
	s.uploadMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": s.listUploads()})
}

func (s *Server) handleUploadClear(w http.ResponseWriter, r *http.Request) {
	entries, _ := os.ReadDir(s.paths.Uploads)
	for _, e := range entries {
		if !e.IsDir() && e.Name() != "order.json" {
			_ = os.Remove(filepath.Join(s.paths.Uploads, e.Name()))
		}
	}
	s.uploadMu.Lock()
	s.writeOrder(nil)
	s.uploadMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": []Upload{}})
}

func (s *Server) handleUploadReorder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.uploadMu.Lock()
	s.writeOrder(body.IDs)
	s.uploadMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": s.listUploads()})
}

// handleMaterial 把素材内容发给浏览器试听。
func (s *Server) handleMaterial(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/material/")
	if len(id) > 32 {
		id = id[:32]
	}
	p, ok := s.uploadPath(id)
	if !ok {
		fail(w, http.StatusNotFound, apperr.New(apperr.MaterialGone, "素材不存在").WithHint("素材可能已被删除，重新拖入即可"))
		return
	}
	serveFile(w, r, p)
}
