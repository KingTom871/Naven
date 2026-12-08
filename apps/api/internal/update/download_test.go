package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newFakeReleaseServer(t *testing.T, pkg []byte, digest string) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/KingTom871/Naven/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "Naven 0.2.0",
				"body":         "notes",
				"html_url":     "https://example/release",
				"published_at": "2026-12-01T10:00:00Z",
				"assets": []map[string]any{
					{
						"name":                 "naven-0.2.0-windows-amd64.zip",
						"size":                 len(pkg),
						"browser_download_url": srv.URL + "/asset.zip",
						"digest":               "sha256:" + digest,
					},
				},
			})
		case "/asset.zip":
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(pkg)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDownloadAndStage(t *testing.T) {
	pkg := makeZip(t, validPackageFiles())
	sum := sha256.Sum256(pkg)
	digest := hex.EncodeToString(sum[:])
	srv := newFakeReleaseServer(t, pkg, digest)

	root := t.TempDir()
	fakeExe := filepath.Join(root, "naven.exe")
	if err := os.WriteFile(fakeExe, []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{Root: root, Current: "0.1.0", APIBase: srv.URL, Exe: fakeExe})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(context.Background(), true); err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	if err := m.StartDownload(); err != nil {
		t.Fatalf("启动下载失败：%v", err)
	}

	st := waitDownload(t, m, 10*time.Second)
	if st.Download.State != "ready" {
		t.Fatalf("下载状态不对：%+v", st.Download)
	}
	if st.Download.Bytes == 0 {
		t.Fatal("下载字节数不应该为 0")
	}
	if _, err := os.Stat(filepath.Join(root, "work", "update", "stage", "0.2.0", "naven.exe")); err != nil {
		t.Fatalf("暂存目录里没有 naven.exe：%v", err)
	}

	p, err := m.ApplyForNextStart()
	if err != nil {
		t.Fatalf("安排安装失败：%v", err)
	}
	if p.Version != "0.2.0" || p.SHA256 != digest {
		t.Fatalf("pending 内容不对：%+v", p)
	}
	if !fileExists(filepath.Join(root, "work", "update", "pending.json")) {
		t.Fatal("没有写 pending.json")
	}
}

func TestDownloadChecksumMismatch(t *testing.T) {
	pkg := makeZip(t, validPackageFiles())
	bad := string(make([]byte, 32))
	srv := newFakeReleaseServer(t, pkg, hex.EncodeToString([]byte(bad)))

	m, err := New(Options{Root: t.TempDir(), Current: "0.1.0", APIBase: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(context.Background(), true); err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	if err := m.StartDownload(); err != nil {
		t.Fatalf("启动下载失败：%v", err)
	}

	st := waitDownload(t, m, 10*time.Second)
	if st.Download.State != "error" || st.Download.Code != CodeChecksum {
		t.Fatalf("应该报校验失败，实际：%+v", st.Download)
	}
}

func waitDownload(t *testing.T, m *Manager, timeout time.Duration) State {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		st := m.State()
		if st.Download.State == "ready" || st.Download.State == "error" {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待下载超时：%+v", st.Download)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
