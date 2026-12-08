package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// 更新包 6~7 MB 是常态，300 MB 足够防止被塞大文件。
	maxDownloadBytes = 300 << 20
	downloadTimeout  = 15 * time.Minute
)

// StartDownload 异步下载并解压最新版本。进度通过 State 查询。
func (m *Manager) StartDownload() error {
	m.mu.Lock()
	if m.dlRunning {
		m.mu.Unlock()
		return errf(CodeDownload, "已经有一个下载任务在进行", "等它下完，或先取消")
	}
	rel := m.cache.Release
	if rel == nil || !m.newer(rel.Version) {
		m.mu.Unlock()
		return errf(CodeDownload, "没有可下载的新版本", "先点「检查更新」")
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.dlCancel = cancel
	m.dlRunning = true
	m.dlBytes = 0
	m.download = DownloadState{State: "downloading", Total: rel.Asset.Size}
	release := *rel
	m.mu.Unlock()

	go m.runDownload(ctx, release)
	return nil
}

// Cancel 取消正在进行的下载。
func (m *Manager) Cancel() {
	m.mu.Lock()
	cancel := m.dlCancel
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (m *Manager) runDownload(ctx context.Context, rel Release) {
	err := m.downloadAndStage(ctx, rel)

	m.mu.Lock()
	m.dlRunning = false
	m.dlCancel = nil
	switch {
	case err == nil:
		total := m.dlBytes
		if total == 0 {
			total = fileSize(m.zipPath())
		}
		m.download = DownloadState{State: "ready", Bytes: total, Total: total}
		m.stagedVersion = rel.Version
	case errors.Is(err, context.Canceled):
		m.download = DownloadState{State: "idle"}
	default:
		var ue *Error
		if !errors.As(err, &ue) {
			ue = errf(CodeDownload, "下载更新失败", "检查网络后重试").withTech("%v", err)
		}
		m.download = DownloadState{State: "error", Code: ue.Code, Error: ue.Message, Hint: ue.Hint}
	}
	m.mu.Unlock()
}

func (m *Manager) downloadAndStage(parent context.Context, rel Release) error {
	ctx, cancel := context.WithTimeout(parent, downloadTimeout)
	defer cancel()

	client := newHTTPClient(m.Proxy(), 0)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.Asset.URL, nil)
	if err != nil {
		return errf(CodeDownload, "更新包地址不对", "重新下载更新").withTech("%v", err)
	}
	req.Header.Set("User-Agent", "Naven/"+m.opt.Current)

	resp, err := client.Do(req)
	if err != nil {
		if parent.Err() != nil {
			return context.Canceled
		}
		return errf(CodeDownload, "下载更新包失败", "检查网络，或在更新窗口里填写代理").withTech("%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errf(CodeDownload, fmt.Sprintf("下载更新包失败（HTTP %d）", resp.StatusCode), "重新下载更新")
	}

	total := resp.ContentLength
	if total <= 0 {
		total = rel.Asset.Size
	}
	if total > maxDownloadBytes {
		return errf(CodeDownload, "更新包大得离谱，已停止", "到 Releases 页面手动下载")
	}
	m.mu.Lock()
	m.download.Total = total
	m.mu.Unlock()

	if err := os.MkdirAll(m.opt.Dir, 0o755); err != nil {
		return errf(CodeDownload, "创建下载目录失败", "检查 work 目录是否可写").withTech("%v", err)
	}
	part := m.zipPath() + ".part"
	f, err := os.Create(part)
	if err != nil {
		return errf(CodeDownload, "创建下载文件失败", "检查 work 目录是否可写").withTech("%v", err)
	}

	h := sha256.New()
	buf := make([]byte, 128<<10)
	var got int64
	for {
		if ctx.Err() != nil {
			f.Close()
			_ = os.Remove(part)
			return context.Canceled
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			got += int64(n)
			if got > maxDownloadBytes {
				f.Close()
				_ = os.Remove(part)
				return errf(CodeDownload, "更新包超过大小上限", "到 Releases 页面手动下载")
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				_ = os.Remove(part)
				return errf(CodeDownload, "写下载文件失败", "检查磁盘空间").withTech("%v", werr)
			}
			_, _ = h.Write(buf[:n])
			m.mu.Lock()
			m.dlBytes = got
			m.mu.Unlock()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			_ = os.Remove(part)
			if parent.Err() != nil {
				return context.Canceled
			}
			return errf(CodeDownload, "下载中断", "检查网络后重试").withTech("%v", rerr)
		}
	}
	if err := f.Sync(); err != nil {
		f.Close()
		_ = os.Remove(part)
		return errf(CodeDownload, "写下载文件失败", "检查磁盘空间").withTech("%v", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(part)
		return errf(CodeDownload, "写下载文件失败", "检查磁盘空间").withTech("%v", err)
	}

	sum := hex.EncodeToString(h.Sum(nil))
	expected, err := m.expectedSHA(ctx, client, rel)
	if err != nil {
		_ = os.Remove(part)
		return err
	}
	if !strings.EqualFold(sum, expected) {
		_ = os.Remove(part)
		return errf(CodeChecksum, "更新包校验没通过，已丢弃", "重新下载；如果反复失败，到 Releases 页面手动下载").
			withTech("want %s got %s", expected, sum)
	}

	if err := os.Rename(part, m.zipPath()); err != nil {
		_ = os.Remove(part)
		return errf(CodeDownload, "保存下载文件失败", "检查 work 目录是否可写").withTech("%v", err)
	}

	stageRoot := m.stageRoot()
	_ = os.RemoveAll(stageRoot)
	stage := filepath.Join(stageRoot, rel.Version)
	if err := extractZip(m.zipPath(), stage); err != nil {
		return err
	}
	if err := verifyStaged(stage, rel.Version); err != nil {
		return err
	}
	return nil
}
