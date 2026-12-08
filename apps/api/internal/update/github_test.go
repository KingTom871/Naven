package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckParsesReleaseAndAsset(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/KingTom871/Naven/releases/latest" {
			t.Errorf("意外请求：%s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		hits++
		if r.Header.Get("User-Agent") == "" {
			t.Error("缺少 User-Agent")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name":     "v0.2.0",
			"name":         "Naven 0.2.0",
			"body":         "更新内容",
			"html_url":     "https://example/release",
			"published_at": "2026-12-01T10:00:00Z",
			"assets": []map[string]any{
				{
					"name":                 "naven-0.2.0-windows-amd64.zip",
					"size":                 123,
					"browser_download_url": "https://example/pkg.zip",
					"digest":               "sha256:" + hex.EncodeToString(make([]byte, 32)),
				},
			},
		})
	}))
	defer srv.Close()

	m, err := New(Options{Root: t.TempDir(), Current: "0.1.0", APIBase: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(context.Background(), true); err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	st := m.State()
	if !st.Check.Available || st.Check.Latest != "0.2.0" {
		t.Fatalf("状态不对：%+v", st.Check)
	}
	if st.Check.Release.Asset.Name != "naven-0.2.0-windows-amd64.zip" {
		t.Fatalf("选错更新包：%+v", st.Check.Release.Asset)
	}
	if st.Check.Release.Asset.SHA256 == "" {
		t.Fatal("应该从 digest 取到 sha256")
	}
	if st.Check.Release.Notes != "更新内容" {
		t.Fatalf("发行说明没带回来：%q", st.Check.Release.Notes)
	}

	// 缓存期内再查不应该再打接口
	if err := m.Check(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if hits != 1 {
		t.Fatalf("缓存没生效，请求了 %d 次", hits)
	}
}

func TestPickAssetFallbacks(t *testing.T) {
	ver := "0.2.0"
	cases := []struct {
		name  string
		names []string
		want  string
		ok    bool
	}{
		{"约定名", []string{"a.txt", "naven-0.2.0-windows-amd64.zip"}, "naven-0.2.0-windows-amd64.zip", true},
		{"旧命名", []string{"naven-0.2.0.zip"}, "naven-0.2.0.zip", true},
		{"宽松匹配", []string{"naven-0.2.0-win-x64.zip"}, "naven-0.2.0-win-x64.zip", true},
		{"没有包", []string{"source.tar.gz"}, "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var assets []ghAsset
			for _, name := range c.names {
				assets = append(assets, ghAsset{Name: name})
			}
			a, ok := pickAsset(ver, assets)
			if ok != c.ok || a.Name != c.want {
				t.Fatalf("pickAsset = %q,%v；期望 %q,%v", a.Name, ok, c.want, c.ok)
			}
		})
	}
}

func TestParseChecksumFile(t *testing.T) {
	sum := hex.EncodeToString(sha256Sum("pkg"))
	cases := []struct {
		text string
		want string
	}{
		{sum + "  naven-0.2.0-windows-amd64.zip\n", sum},
		{"SHA256 (naven-0.2.0-windows-amd64.zip) = " + sum + "\n", sum},
		{sum + "  other.zip\n", sum}, // 只有一条时也接受
	}
	for _, c := range cases {
		got, err := parseChecksumFile(c.text, "naven-0.2.0-windows-amd64.zip")
		if err != nil || got != c.want {
			t.Fatalf("parseChecksumFile(%q) = %q,%v", c.text, got, err)
		}
	}
	if _, err := parseChecksumFile("not a checksum", "x.zip"); err == nil {
		t.Fatal("没有哈希时应该报错")
	}
}

func sha256Sum(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}
