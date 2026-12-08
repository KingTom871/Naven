package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"naven/internal/apperr"
	"naven/internal/config"
)

// handlePrefsGet 返回界面偏好，前端启动时用它决定主题、布局、语言。
func (s *Server) handlePrefsGet(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	prefs := s.prefs
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "prefs": prefs})
}

// handlePrefsSet 保存偏好；只接受认识的字段，其它保持不变。
func (s *Server) handlePrefsSet(w http.ResponseWriter, r *http.Request) {
	var body config.Prefs
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}
	// 更新偏好整段替换，前端每次都会带上完整对象
	if body.Update != nil {
		up := *body.Update
		up.Proxy = strings.TrimSpace(up.Proxy)
		if up.Proxy != "" {
			if err := validateProxy(up.Proxy); err != nil {
				fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "代理地址格式不对").
					WithHint("例如 http://127.0.0.1:7890").WithTech(err.Error()))
				return
			}
		}
		body.Update = &up
	}

	s.mu.Lock()
	prefs := s.prefs
	if body.Theme == "dark" || body.Theme == "light" {
		prefs.Theme = body.Theme
	}
	switch body.Layout {
	case "classic", "threeCol", "dock":
		prefs.Layout = body.Layout
	}
	if body.Primary != "" {
		prefs.Primary = body.Primary
	}
	if body.Lang == "zh" || body.Lang == "en" {
		prefs.Lang = body.Lang
	}
	if body.Update != nil {
		prefs.Update = body.Update
	}
	if prefs.Update == nil {
		prefs.Update = config.DefaultUpdatePrefs()
	}
	s.prefs = prefs
	err := config.SavePrefs(s.paths, prefs)
	if err != nil {
		// 文档目录不可写时，换到备用目录继续用，别每次保存都失败
		for _, dir := range config.FallbackConfigDirs(s.paths) {
			if dir == s.paths.Config {
				continue
			}
			s.paths.Config = dir
			if e := config.SavePrefs(s.paths, prefs); e == nil {
				err = nil
				_ = s.saveConfig()
				break
			}
		}
	}
	s.mu.Unlock()
	s.upd.SetProxy(prefs.Update.Proxy)
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PrefsWrite, "保存失败").WithHint("检查配置目录是否可写").WithTech(err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "prefs": prefs})
}
