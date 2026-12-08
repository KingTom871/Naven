package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"naven/internal/apperr"
)

type unpackRequest struct {
	Path string `json:"path"`
}

var unpackedRe = regexp.MustCompile(`Unpacked\s+(\d+)\s+files`)

// handlePakUnpack 只做一件事：把 .pak 拆回目录。
// 不导入素材库、不改配置、不碰游戏目录——用户拿它看别人 pak 里是什么。
func (s *Server) handlePakUnpack(w http.ResponseWriter, r *http.Request) {
	var req unpackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}

	// 从资源管理器复制过来的路径常带引号
	raw := strings.Trim(strings.TrimSpace(req.Path), `"'`)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.PakFile, "请填写 .pak 路径").
			WithHint("把完整的 pak 路径粘进来，例如 D:\\Mods\\pakchunk999-xxx.pak"))
		return
	}
	pakPath := raw
	if !filepath.IsAbs(pakPath) {
		pakPath = filepath.Join(s.paths.Root, pakPath)
	}
	pakPath = filepath.Clean(pakPath)

	st, err := os.Stat(pakPath)
	if err != nil || st.IsDir() {
		fail(w, http.StatusNotFound, apperr.New(apperr.PakFile, "找不到这个 pak 文件").
			WithHint("确认路径拼写、文件没被移动；可以直接从资源管理器地址栏复制").WithTech(pakPath))
		return
	}
	if !strings.EqualFold(filepath.Ext(pakPath), ".pak") {
		fail(w, http.StatusBadRequest, apperr.New(apperr.PakFile, "只能解包 .pak 文件").
			WithHint("选游戏或打包工具产出的 .pak，不是 zip / rar"))
		return
	}

	tool := s.repakTool()
	if tool == "" {
		fail(w, http.StatusFailedDependency, apperr.New(apperr.PakTool, "找不到 repak.exe").
			WithHint("发布包的 tools\\repak.exe 被删了，重新解压一份").
			WithTech("tools dir: "+filepath.Join(s.paths.Root, "tools")))
		return
	}

	started := time.Now()
	// 默认解到 pak 旁边、和 pak 同名的目录；重名不覆盖，加后缀
	outDir := uniqueUnpackDir(strings.TrimSuffix(pakPath, filepath.Ext(pakPath)))
	logPath := filepath.Join(s.paths.PackWork, "unpack-"+newID()+".log")
	defer os.Remove(logPath)

	ctx, cancel := context.WithTimeout(context.Background(), pakTimeout)
	defer cancel()
	logs, err := runTool(ctx, tool, s.paths.Root, logPath, "unpack", pakPath, "-o", outDir)
	if err != nil {
		// 目录是刚选出来的新名字，删掉不会伤到已有文件
		_ = os.RemoveAll(outDir)
		if ctx.Err() != nil {
			fail(w, http.StatusGatewayTimeout, apperr.New(apperr.PakUnpack, "解包超时").
				WithHint("pak 太大或磁盘太慢，换到本地磁盘再试").WithTech(tailText(logs, 1200)))
			return
		}
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakUnpack, "解包失败").
			WithHint("确认 pak 没损坏、没被游戏占用；不支持加密的 pak").
			WithTech(tailText(logs, 1200)))
		return
	}

	files := 0
	if m := unpackedRe.FindStringSubmatch(logs); m != nil {
		files, _ = strconv.Atoi(m[1])
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"pak":     filepath.Base(pakPath),
		"dir":     outDir,
		"files":   files,
		"elapsed": time.Since(started).Seconds(),
	})
}

// uniqueUnpackDir 默认用 pak 去掉扩展名的路径，重名时依次加 -unpacked、-unpacked-2，
// 绝不覆盖已有目录。
func uniqueUnpackDir(base string) string {
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return base
	}
	cand := base + "-unpacked"
	if _, err := os.Stat(cand); os.IsNotExist(err) {
		return cand
	}
	for i := 2; i < 1000; i++ {
		cand := fmt.Sprintf("%s-unpacked-%d", base, i)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return fmt.Sprintf("%s-unpacked-%s", base, time.Now().Format("150405"))
}
