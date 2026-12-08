package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"naven/internal/apperr"
	"naven/internal/config"
	"naven/internal/update"
)

// updatePayload 是所有 /api/update/* 接口的统一返回，前端拿到后直接替换本地状态。
func (s *Server) updatePayload() map[string]any {
	st := s.upd.State()
	s.mu.RLock()
	prefs := s.prefs
	s.mu.RUnlock()
	up := prefs.Update
	if up == nil {
		up = config.DefaultUpdatePrefs()
	}
	return map[string]any{
		"ok":          true,
		"current":     Version,
		"commit":      Commit,
		"built":       Built,
		"updatable":   st.Updatable,
		"prefs":       up,
		"mirror":      s.upd.MirrorURL(),
		"check":       st.Check,
		"download":    st.Download,
		"pending":     st.Pending,
		"lastApplied": st.LastApplied,
		"notice":      st.Notice,
	}
}

func (s *Server) handleUpdateState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.updatePayload())
}

type updateCheckReq struct {
	Force bool   `json:"force"`
	Proxy string `json:"proxy"`
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	var body updateCheckReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}

	// 弹窗里填了代理就顺手保存，"开启代理重试"是一次完成的事
	if proxy := strings.TrimSpace(body.Proxy); proxy != "" {
		if err := validateProxy(proxy); err != nil {
			fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "代理地址格式不对").
				WithHint("例如 http://127.0.0.1:7890").WithTech(err.Error()))
			return
		}
		s.saveUpdateProxy(proxy)
	}

	if err := s.upd.Check(r.Context(), body.Force); err != nil {
		updateFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.updatePayload())
}

func (s *Server) handleUpdateDownload(w http.ResponseWriter, r *http.Request) {
	if err := s.upd.StartDownload(); err != nil {
		updateFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.updatePayload())
}

func (s *Server) handleUpdateCancel(w http.ResponseWriter, r *http.Request) {
	s.upd.Cancel()
	writeJSON(w, http.StatusOK, s.updatePayload())
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if _, err := s.upd.ApplyForNextStart(); err != nil {
		updateFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.updatePayload())
}

func (s *Server) handleUpdateSkip(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}
	body.Version = strings.TrimSpace(body.Version)
	if body.Version == "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "缺少版本号"))
		return
	}
	s.upd.Skip(body.Version)
	writeJSON(w, http.StatusOK, s.updatePayload())
}

func (s *Server) handleUpdateNoticeDismiss(w http.ResponseWriter, r *http.Request) {
	s.upd.DismissNotice()
	writeJSON(w, http.StatusOK, s.updatePayload())
}

// saveUpdateProxy 保存代理地址。写配置失败只记日志：代理保存不了不该拦住检查更新。
func (s *Server) saveUpdateProxy(proxy string) {
	s.mu.Lock()
	if s.prefs.Update == nil {
		s.prefs.Update = config.DefaultUpdatePrefs()
	}
	s.prefs.Update.Proxy = proxy
	prefs := s.prefs
	s.mu.Unlock()

	s.upd.SetProxy(proxy)
	if err := config.SavePrefs(s.paths, prefs); err != nil {
		log.Printf("保存代理设置失败：%v", err)
	}
}

func validateProxy(raw string) error {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return errors.New("需要 host:port")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks5":
		return nil
	default:
		return errors.New("只支持 http / https / socks5")
	}
}

// updateFail 把 update.Error 转成带 NAV-95xx 的响应；状态码按错误类型分。
func updateFail(w http.ResponseWriter, err error) {
	var ue *update.Error
	if errors.As(err, &ue) {
		status := http.StatusInternalServerError
		switch ue.Code {
		case update.CodeCheck, update.CodeDownload:
			status = http.StatusBadGateway
		case update.CodeChecksum, update.CodePackage, update.CodeLocation:
			status = http.StatusConflict
		}
		fail(w, status, apperr.New(apperr.Code(ue.Code), ue.Message).
			WithHint(ue.Hint).WithTech(ue.Tech))
		return
	}
	fail(w, http.StatusInternalServerError, apperr.New(apperr.UpdateCheck, "更新失败").WithTech(err.Error()))
}
