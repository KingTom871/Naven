package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

// errNotModified 对应 ETag 命中，调用方继续用缓存。
var errNotModified = errors.New("release not modified")

const (
	maxNotesBytes    = 16 << 10
	maxReleaseBytes  = 4 << 20
	maxChecksumBytes = 1 << 20
)

type ghAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

type ghRelease struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	Assets      []ghAsset `json:"assets"`
}

// fetchRelease 请求 GitHub 的 latest release。返回的 etag 用来下次做条件请求。
func (m *Manager) fetchRelease(ctx context.Context, client *http.Client, etag string) (*Release, string, error) {
	api := strings.TrimRight(m.opt.APIBase, "/") + "/repos/" + Repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, "", errf(CodeCheck, "更新地址不对", "检查代理设置").withTech("%v", err)
	}
	req.Header.Set("User-Agent", "Naven/"+m.opt.Current)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := client.Do(req)
	if err != nil {
		hint := "确认网络能访问 github.com；国内网络通常在更新窗口里填写代理地址后就能重试"
		return nil, "", errf(CodeCheck, "连不上 GitHub", hint).withTech("%v", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotModified:
		return nil, etag, errNotModified
	case resp.StatusCode == http.StatusNotFound:
		return nil, "", errf(CodeCheck, "仓库还没有发布版本", "等作者发布 Release，或到 Releases 页面手动下载")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := "检查更新被 GitHub 拒绝"
		hint := "稍后再试"
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			hint = "GitHub 未登录接口限流（每小时 60 次），过几小时再试"
		}
		return nil, "", errf(CodeCheck, msg, hint).withTech("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
	case resp.StatusCode != http.StatusOK:
		return nil, "", errf(CodeCheck, fmt.Sprintf("检查更新失败（HTTP %d）", resp.StatusCode), "稍后重试")
	}

	var gr ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReleaseBytes)).Decode(&gr); err != nil {
		return nil, "", errf(CodeCheck, "GitHub 返回的内容读不懂", "稍后重试").withTech("%v", err)
	}
	if gr.Draft || gr.Prerelease {
		return nil, "", errf(CodeCheck, "最新发布不是正式版", "稍后重试")
	}

	ver := strings.TrimPrefix(strings.TrimPrefix(gr.TagName, "v"), "V")
	if _, err := ParseVersion(ver); err != nil {
		return nil, "", errf(CodeCheck, "发布标签的版本号认不出来", "到 Releases 页面手动下载").withTech("%v", err)
	}
	asset, ok := pickAsset(ver, gr.Assets)
	if !ok {
		return nil, "", errf(CodePackage, "这次发布没有附 Windows 更新包", "到 Releases 页面手动下载")
	}

	notes := gr.Body
	if len(notes) > maxNotesBytes {
		notes = notes[:maxNotesBytes] + "\n…"
	}
	return &Release{
		Version:     ver,
		Tag:         gr.TagName,
		Name:        gr.Name,
		Notes:       notes,
		URL:         gr.HTMLURL,
		PublishedAt: gr.PublishedAt.UTC().Format(time.RFC3339),
		Asset:       asset,
	}, resp.Header.Get("ETag"), nil
}

// pickAsset 按约定挑更新包。新发布用 naven-<ver>-windows-amd64.zip，
// 旧的手工发布可能叫 naven-<ver>.zip，都认。
func pickAsset(ver string, assets []ghAsset) (Asset, bool) {
	want := []string{
		"naven-" + ver + "-windows-amd64.zip",
		"naven-" + ver + "-win-x64.zip",
		"naven-" + ver + ".zip",
	}
	for _, name := range want {
		for _, a := range assets {
			if strings.EqualFold(a.Name, name) {
				return toAsset(a, assets), true
			}
		}
	}

	// 宽松匹配：发布页只放了一个 Windows 的 naven zip 也能用
	var zips []ghAsset
	for _, a := range assets {
		n := strings.ToLower(a.Name)
		if !strings.HasSuffix(n, ".zip") || !strings.Contains(n, "naven") {
			continue
		}
		if strings.Contains(n, "windows") || strings.Contains(n, "win-") || strings.Contains(n, "win_") {
			zips = append(zips, a)
		}
	}
	if len(zips) == 1 {
		return toAsset(zips[0], assets), true
	}
	return Asset{}, false
}

func toAsset(a ghAsset, all []ghAsset) Asset {
	out := Asset{Name: a.Name, URL: a.URL, Size: a.Size}
	if sum := parseSHA256(a.Digest); sum != "" {
		out.SHA256 = sum
		return out
	}
	// 没有 digest 时，找同目录的校验文件，下载阶段再取
	candidates := []string{a.Name + ".sha256", "checksums.txt", "sha256sums.txt", "SHA256SUMS.txt"}
	for _, want := range candidates {
		for _, c := range all {
			if strings.EqualFold(c.Name, want) && c.URL != "" {
				out.ChecksumURL = c.URL
				return out
			}
		}
	}
	return out
}

func parseSHA256(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, "sha256:")
	if isHex64(s) {
		return s
	}
	return ""
}

// expectedSHA 确认下载的包应该匹配哪个哈希。没有校验值的发布不自动安装，
// 避免"下载成功就执行"。
func (m *Manager) expectedSHA(ctx context.Context, client *http.Client, rel Release) (string, error) {
	if rel.Asset.SHA256 != "" {
		return rel.Asset.SHA256, nil
	}
	if rel.Asset.ChecksumURL == "" {
		return "", errf(CodeChecksum, "这次发布没有提供 SHA-256 校验值", "为安全起见已停止安装；到 Releases 页面手动下载")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.Asset.ChecksumURL, nil)
	if err != nil {
		return "", errf(CodeChecksum, "校验文件地址不对", "重新下载更新").withTech("%v", err)
	}
	req.Header.Set("User-Agent", "Naven/"+m.opt.Current)
	resp, err := client.Do(req)
	if err != nil {
		return "", errf(CodeChecksum, "下载校验文件失败", "重新下载更新").withTech("%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errf(CodeChecksum, fmt.Sprintf("下载校验文件失败（HTTP %d）", resp.StatusCode), "重新下载更新")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumBytes))
	if err != nil {
		return "", errf(CodeChecksum, "读校验文件失败", "重新下载更新").withTech("%v", err)
	}
	sum, err := parseChecksumFile(string(raw), filepath.Base(rel.Asset.Name))
	if err != nil {
		return "", err
	}
	return sum, nil
}

// parseChecksumFile 兼容 sha256sum 和 "SHA256 (file) = hash" 两种格式。
func parseChecksumFile(text, assetName string) (string, error) {
	type entry struct {
		sum  string
		line string
	}
	var entries []entry
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sum := ""
		for _, f := range strings.Fields(line) {
			if isHex64(strings.ToLower(f)) {
				sum = strings.ToLower(f)
				break
			}
		}
		if sum != "" {
			entries = append(entries, entry{sum: sum, line: line})
		}
	}
	if len(entries) == 0 {
		return "", errf(CodeChecksum, "校验文件里没有 SHA-256", "到 Releases 页面手动下载")
	}
	lowerName := strings.ToLower(assetName)
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.line), lowerName) {
			return e.sum, nil
		}
	}
	if len(entries) == 1 {
		return entries[0].sum, nil
	}
	return "", errf(CodeChecksum, "校验文件里对不上更新包", "到 Releases 页面手动下载")
}
