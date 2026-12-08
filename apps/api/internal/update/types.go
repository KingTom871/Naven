package update

import "fmt"

// 更新流程的错误码，对应 internal/apperr 里的 NAV-95xx。
const (
	CodeCheck    = "NAV-9501"
	CodeDownload = "NAV-9502"
	CodeChecksum = "NAV-9503"
	CodePackage  = "NAV-9504"
	CodeInstall  = "NAV-9505"
	CodeLocation = "NAV-9506"
)

// Error 是带错误码的更新失败，server 层原样转成 apperr.Detail。
type Error struct {
	Code    string
	Message string
	Hint    string
	Tech    string
}

func (e *Error) Error() string {
	if e.Tech != "" {
		return fmt.Sprintf("%s %s | %s", e.Code, e.Message, e.Tech)
	}
	return e.Code + " " + e.Message
}

func errf(code, message, hint string) *Error {
	return &Error{Code: code, Message: message, Hint: hint}
}

func (e *Error) withTech(format string, args ...any) *Error {
	e.Tech = fmt.Sprintf(format, args...)
	return e
}

// Release 是从 GitHub Releases 里整理出来的一次发布。
type Release struct {
	Version     string `json:"version"`
	Tag         string `json:"tag"`
	Name        string `json:"name"`
	Notes       string `json:"notes"`
	URL         string `json:"url"`
	PublishedAt string `json:"publishedAt"`
	Asset       Asset  `json:"asset"`
}

// Asset 是要下载的更新包。SHA256 来自 GitHub 的 digest 字段；
// 老发布没有 digest 时退回 ChecksumURL（同名 .sha256 或 checksums.txt）。
type Asset struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256,omitempty"`
	ChecksumURL string `json:"checksumUrl,omitempty"`
}

// CheckState 是"检查更新"这一步的结果，也是给前端的形状。
type CheckState struct {
	At        string   `json:"at,omitempty"`
	Latest    string   `json:"latest,omitempty"`
	Available bool     `json:"available"`
	Skipped   bool     `json:"skipped"`
	Release   *Release `json:"release,omitempty"`
	Stale     bool     `json:"stale,omitempty"`
	Code      string   `json:"code,omitempty"`
	Error     string   `json:"error,omitempty"`
	Hint      string   `json:"hint,omitempty"`
}

// DownloadState 是下载/解压进度。State 取值 idle / downloading / ready / error。
type DownloadState struct {
	State string `json:"state"`
	Bytes int64  `json:"bytes"`
	Total int64  `json:"total"`
	Code  string `json:"code,omitempty"`
	Error string `json:"error,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

type Pending struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	At      string `json:"at"`
}

type Applied struct {
	From string `json:"from"`
	To   string `json:"to"`
	At   string `json:"at"`
}

// Notice 是留给界面的一次性提示（更新成功 / 更新失败），前端展示后删掉。
type Notice struct {
	Kind    string `json:"kind"` // updated | update-failed
	Version string `json:"version,omitempty"`
	At      string `json:"at"`
	Message string `json:"message,omitempty"`
}

// State 是 /api/update/state 返回的主体（版本信息由 server 层补上）。
type State struct {
	Check       CheckState    `json:"check"`
	Download    DownloadState `json:"download"`
	Pending     *Pending      `json:"pending"`
	LastApplied *Applied      `json:"lastApplied"`
	Notice      *Notice       `json:"notice"`
	Updatable   bool          `json:"updatable"`
}

type cacheFile struct {
	ETag      string   `json:"etag"`
	CheckedAt string   `json:"checkedAt"`
	Release   *Release `json:"release"`
}

type skipFile struct {
	Version string `json:"version"`
}
