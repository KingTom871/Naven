package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"naven/internal/apperr"
	"naven/internal/config"
	"naven/internal/safefile"
)

// pak 的固定参数按参考包定死
//
//	peter/pakchunk999-BlackDivision_SWAT_Current_RadioCallsigns_P.pak
//	  mount point   ../../../
//	  version       V11（Fnv64BugFix）
//	  compression   Zlib
//	  path hash seed 0
const (
	pakMountPoint  = "../../../"
	pakVersion     = "V11"
	pakCompression = "Zlib"
	pakPathSeed    = "0"

	pakPrefix      = "pakchunk999-"
	pakContentRoot = "ReadyOrNot/Content/VO_PC" // pak 内路径前缀，后面接语音集目录名
	pakTimeout     = 15 * time.Minute
)

type pakRequest struct {
	Name string `json:"name"` // 用户自定义名称；留空用素材库目录名
	All  bool   `json:"all"`  // 整库打包：不只收改动过的文件
	CSV  *bool  `json:"csv"`  // 台词表一起打进去；不传视为 true
}

// handlePak 把素材库变成可以在游戏里替换的 .pak。
//
// 流程：挑文件 -> 按 pak 内路径复制到数据目录的 work/pack 暂存目录 -> 调 repak.exe -> 产物放数据目录的 work/paks。
// 直接用 repak 打包素材库本身不行：pak 内路径要带 ReadyOrNot/Content/VO_PC/<语音集>/ 前缀。
func (s *Server) handlePak(w http.ResponseWriter, r *http.Request) {
	var req pakRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, apperr.New(apperr.BadRequest, "请求格式不对"))
		return
	}

	s.mu.RLock()
	lib := s.cfg.Find("")
	s.mu.RUnlock()
	if lib == nil {
		fail(w, http.StatusConflict, apperr.New(apperr.LibNone, "还没有选择素材库").WithHint("先在顶部选择一个素材库"))
		return
	}

	tool := s.repakTool()
	if tool == "" {
		fail(w, http.StatusFailedDependency, apperr.New(apperr.PakTool, "找不到 repak.exe").
			WithHint("发布包的 tools\\repak.exe 被删了，重新解压一份；自己构建时把 repak.exe 放到程序目录的 tools 下").
			WithTech("tools dir: "+filepath.Join(s.paths.Root, "tools")))
		return
	}

	name := normalizePakName(req.Name)
	if name == "" && strings.TrimSpace(req.Name) != "" {
		fail(w, http.StatusBadRequest, apperr.New(apperr.PakName, "名称里没有可用字符").
			WithHint("换成字母、数字、下划线，例如 SWATA_01_Fix"))
		return
	}
	if name == "" {
		name = normalizePakName(voiceSet(lib.Path))
	}
	if name == "" {
		name = "mod"
	}

	keys, skipped, err := s.pakKeys(lib, req.All)
	if err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakStage, "读取待打包列表失败").
			WithHint("数据目录\\work\\app.db 可能被占用，重启程序后重试").WithTech(err.Error()))
		return
	}
	if len(keys) == 0 {
		hint := "默认只打包改动过的文件。先替换一批音频，或者打开「整库打包」"
		if req.All {
			hint = "这个目录里没有 .ogg 文件，确认素材库还指向正确的文件夹"
		}
		fail(w, http.StatusBadRequest, apperr.New(apperr.PakEmpty, "没有可打包的文件").WithHint(hint))
		return
	}

	set := voiceSet(lib.Path)
	if set == "" {
		set = "VO"
	}
	started := time.Now()
	stage := filepath.Join(s.paths.PackWork, "tmp-"+started.Format("20060102_150405")+"-"+newID())
	staging := filepath.Join(stage, filepath.FromSlash(pakContentRoot), set)
	if err := os.MkdirAll(staging, 0o755); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakStage, "建暂存目录失败").
			WithHint("检查数据目录\\work\\pack 是否可写、磁盘是否还有空间").WithTech(err.Error()))
		return
	}
	// 日志放在暂存目录旁边：放进暂存目录会被 repak 当成内容打进去
	logPath := stage + ".log"
	infoLog := stage + "-info.log"
	defer os.RemoveAll(stage)
	defer os.Remove(logPath)
	defer os.Remove(infoLog)

	// 暂存：保持目录结构，pak 内路径由暂存目录的相对路径决定
	copied := 0
	for _, key := range keys {
		src := filepath.Join(lib.Path, key+".ogg")
		if err := safefile.Copy(src, filepath.Join(staging, key+".ogg")); err != nil {
			fail(w, http.StatusInternalServerError, apperr.New(apperr.PakStage, "复制到暂存目录失败："+key).
				WithHint("检查数据目录\\work\\pack 是否可写、磁盘是否够用").WithTech(err.Error()))
			return
		}
		copied++
	}

	// 台词表：按"与音频同目录"的假设塞进 pak 的同一个语音集目录里。
	// 这是暂定做法，界面上的开关可以关掉；以后确认了游戏读取的位置再改这里。
	var csvFiles []string
	var warnings []string
	if req.CSV == nil || *req.CSV {
		for _, which := range []string{"zh", "en"} {
			src, _ := s.dialogueTarget(lib, which)
			st, err := os.Stat(src)
			if err != nil || st.IsDir() {
				continue
			}
			base := filepath.Base(src)
			if err := safefile.Copy(src, filepath.Join(staging, base)); err != nil {
				fail(w, http.StatusInternalServerError, apperr.New(apperr.PakStage, "台词表复制失败："+base).
					WithHint("关掉正在打开这个 CSV 的程序后重试").WithTech(err.Error()))
				return
			}
			csvFiles = append(csvFiles, base)
		}
		if len(csvFiles) == 0 {
			warnings = append(warnings, "没找到 sub_zh.csv / sub_en.csv，这次只有音频进了 pak")
		}
		if edits, err := s.store.Edits(lib.ID); err == nil && len(edits) > 0 {
			n := 0
			for _, fields := range edits {
				n += len(fields)
			}
			warnings = append(warnings, fmt.Sprintf("台词表还有 %d 处改动没同步到文件，pak 里装的是文件当前内容", n))
		}
	}
	if len(skipped) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 个文件在磁盘上不存在，已跳过", len(skipped)))
	}

	pakName := pakPrefix + name + ".pak"
	out := filepath.Join(s.paths.Packs, pakName)
	if err := os.MkdirAll(s.paths.Packs, 0o755); err != nil {
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakStage, "建输出目录失败").
			WithHint("检查数据目录\\work\\paks 是否可写").WithTech(err.Error()))
		return
	}
	// 先写到 .part 再改名：打包失败时上一次的产物还在
	tmpOut := out + ".part"
	_ = os.Remove(tmpOut)

	args := []string{
		"pack", stage, tmpOut,
		"-m", pakMountPoint,
		"--version", pakVersion,
		"--compression", pakCompression,
		"-p", pakPathSeed,
	}
	ctx, cancel := context.WithTimeout(context.Background(), pakTimeout)
	defer cancel()
	// repak 的输出写到暂存目录里的日志文件，不走管道：
	// 进度条输出量不小，管道容易堵；出问题时日志还能整段读出来
	logs, err := runTool(ctx, tool, s.paths.Root, logPath, args...)
	if err != nil {
		_ = os.Remove(tmpOut)
		if ctx.Err() != nil {
			fail(w, http.StatusGatewayTimeout, apperr.New(apperr.PakRun, "repak 超时").
				WithHint("文件太多或磁盘太慢，关掉其它占磁盘的程序后重试").WithTech(tailText(logs, 1200)))
			return
		}
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakRun, "repak 打包失败").
			WithHint("确认 tools\\repak.exe 没被删、杀毒软件没有拦住它").
			WithTech(tailText(logs, 1200)))
		return
	}

	st, err := os.Stat(tmpOut)
	if err != nil || st.Size() == 0 {
		_ = os.Remove(tmpOut)
		fail(w, http.StatusInternalServerError, apperr.New(apperr.PakOutput, "repak 没有产出文件").
			WithHint("看命令行窗口里的输出，把「复制详情」发给开发者").WithTech(tailText(logs, 1200)))
		return
	}
	if err := os.Rename(tmpOut, out); err != nil {
		_ = os.Remove(out)
		if err := os.Rename(tmpOut, out); err != nil {
			_ = os.Remove(tmpOut)
			fail(w, http.StatusInternalServerError, apperr.New(apperr.PakOutput, "产物改名失败").
				WithHint("数据目录\\work\\paks 里可能有同名文件被占用").WithTech(err.Error()))
			return
		}
	}

	want := copied + len(csvFiles)
	if entries := pakEntries(tool, out, infoLog); entries > 0 && entries != want {
		warnings = append(warnings, fmt.Sprintf("pak 里有 %d 个条目，暂存了 %d 个文件，数量对不上，检查一下", entries, want))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"pak":         pakName,
		"path":        out,
		"dir":         s.paths.Packs,
		"bytes":       st.Size(),
		"files":       copied,
		"csv":         csvFiles,
		"skipped":     skipped,
		"warnings":    warnings,
		"elapsed":     time.Since(started).Seconds(),
		"mount":       pakMountPoint,
		"version":     pakVersion,
		"compression": pakCompression,
		"all":         req.All,
	})
}

// pakKeys 收集本次要打包的 key。
// 默认只收"改动过"的：换过素材或留白；keep 只表示"看过、保持原样"，不算改动。
// 返回的 skipped 是数据库里有记录、但磁盘上找不到的 key。
func (s *Server) pakKeys(lib *config.Library, all bool) (keys []string, skipped []string, err error) {
	if all {
		ix, _ := s.EnsureIndex()
		if ix == nil {
			return nil, nil, fmt.Errorf("扫描素材库失败")
		}
		for _, slot := range ix.Slots {
			keys = append(keys, slot.Key)
		}
	} else {
		marks, err := s.store.Marks(lib.ID)
		if err != nil {
			return nil, nil, err
		}
		for key, mark := range marks {
			if mark.Action == "material" || mark.Action == "blank" {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
	}

	kept := keys[:0]
	for _, key := range keys {
		if _, statErr := os.Stat(filepath.Join(lib.Path, key+".ogg")); statErr == nil {
			kept = append(kept, key)
			continue
		}
		skipped = append(skipped, key)
	}
	return kept, skipped, nil
}

// voiceSet 语音集目录名，取素材库目录名（参考包里就是 SWATA_01）。
func voiceSet(libPath string) string {
	return sanitizePakSegment(filepath.Base(filepath.Clean(libPath)))
}

var pakBadChars = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)

func sanitizePakSegment(s string) string {
	s = pakBadChars.ReplaceAllString(s, "_")
	s = strings.Trim(s, " ._-")
	if s == "" || s == "." || s == ".." {
		return ""
	}
	return s
}

// normalizePakName 把用户输入整理成文件名主体：
// 非法字符换成下划线，去掉重复的 pakchunk999- 前缀和 .pak 后缀。
func normalizePakName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(s), pakPrefix) {
		s = s[len(pakPrefix):]
	}
	if strings.HasSuffix(strings.ToLower(s), ".pak") {
		s = s[:len(s)-len(".pak")]
	}
	s = pakBadChars.ReplaceAllString(strings.TrimSpace(s), "_")
	s = strings.Trim(s, " ._-")
	if s == "" || s == "." || s == ".." {
		return ""
	}
	if runes := []rune(s); len(runes) > 60 {
		s = strings.Trim(string(runes[:60]), " ._-")
	}
	return s
}

// repakTool 找 repak.exe：环境变量 -> 程序目录 tools -> 仓库 tools（开发时跑 apps/api）-> PATH。
func (s *Server) repakTool() string {
	if v := os.Getenv("NAVEN_REPAK"); v != "" {
		if st, err := os.Stat(v); err == nil && !st.IsDir() {
			return v
		}
	}
	name := "repak"
	if runtime.GOOS == "windows" {
		name = "repak.exe"
	}
	for _, dir := range []string{
		filepath.Join(s.paths.Root, "tools"),
		filepath.Join(s.paths.Root, "..", "..", "tools"),
	} {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	if p, err := exec.LookPath("repak"); err == nil {
		return p
	}
	return ""
}

var pakEntriesRe = regexp.MustCompile(`(\d+)\s+file entries`)

// pakEntries 读 pak 头里的条目数，用作打包后的自检；读不出来返回 0，不影响结果。
func pakEntries(tool, pakPath, logPath string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	raw, err := runTool(ctx, tool, "", logPath, "info", pakPath)
	if err != nil {
		return 0
	}
	m := pakEntriesRe.FindStringSubmatch(raw)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// runTool 跑外部程序，输出落到日志文件而不是管道：
// 进度条输出量不小，管道容易堵；日志留在暂存目录里也方便事后看。返回日志内容。
func runTool(ctx context.Context, tool, dir, logPath string, args ...string) (string, error) {
	f, err := os.Create(logPath)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	cmd.Stdout = f
	cmd.Stderr = f
	runErr := cmd.Run()
	if closeErr := f.Close(); closeErr != nil && runErr == nil {
		runErr = closeErr
	}
	raw, _ := os.ReadFile(logPath)
	return string(raw), runErr
}

func tailText(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}
