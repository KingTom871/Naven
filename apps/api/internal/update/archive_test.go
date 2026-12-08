package update

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func makeZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("创建 zip 条目 %q：%v", name, err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatalf("写 zip 条目 %q：%v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("关闭 zip：%v", err)
	}
	return buf.Bytes()
}

func writeTempZip(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "pkg.zip")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatalf("写临时 zip：%v", err)
	}
	return p
}

func validPackageFiles() map[string][]byte {
	return map[string][]byte{
		"version.json":     []byte(`{"version":"0.2.0"}`),
		"naven.exe":        []byte("new exe"),
		"web/index.html":   []byte("<html></html>"),
		"web/assets/a.js":  []byte("console.log(1)"),
		"assets/blank.ogg": []byte("ogg"),
	}
}

func TestExtractZip(t *testing.T) {
	zipPath := writeTempZip(t, makeZip(t, validPackageFiles()))
	dest := t.TempDir()
	if err := extractZip(zipPath, dest); err != nil {
		t.Fatalf("解压失败：%v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "naven.exe")); string(got) != "new exe" {
		t.Fatalf("naven.exe 内容不对：%q", got)
	}
	if err := verifyStaged(dest, "0.2.0"); err != nil {
		t.Fatalf("校验暂存目录失败：%v", err)
	}
	if err := verifyStaged(dest, "0.3.0"); err == nil {
		t.Fatal("版本不一致时应该报错")
	}
}

func TestExtractZipRejectsUnsafeNames(t *testing.T) {
	cases := map[string]string{
		"路径穿越":      "../evil.txt",
		"反斜杠穿越":     `..\evil.txt`,
		"多级反斜杠穿越":   `web\..\..\evil.txt`,
		"绝对路径":      "/evil.txt",
		"Windows 盘符": `C:\evil.txt`,
		"未知顶层项":     "evil.txt",
	}
	for name, entry := range cases {
		t.Run(name, func(t *testing.T) {
			files := validPackageFiles()
			files[entry] = []byte("bad")
			zipPath := writeTempZip(t, makeZip(t, files))
			if err := extractZip(zipPath, t.TempDir()); err == nil {
				t.Fatalf("条目 %q 应该被拒绝", entry)
			}
		})
	}
}

func TestExtractZipAcceptsWindowsSeparators(t *testing.T) {
	// Compress-Archive 生成的条目长这样，必须能装
	files := map[string][]byte{
		"version.json":         []byte(`{"version":"0.2.0"}`),
		`naven.exe`:            []byte("new exe"),
		`web\index.html`:       []byte("<html></html>"),
		`web\assets\index.js`:  []byte("js"),
		`assets\blank.ogg`:     []byte("ogg"),
		`tools\repak.exe`:      []byte("exe"),
		`docs\troubleshooting`: []byte("doc"),
	}
	zipPath := writeTempZip(t, makeZip(t, files))
	dest := t.TempDir()
	if err := extractZip(zipPath, dest); err != nil {
		t.Fatalf("Windows 分隔符的包应该能解压：%v", err)
	}
	if err := verifyStaged(dest, "0.2.0"); err != nil {
		t.Fatalf("解压结果校验失败：%v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "web", "assets", "index.js")); string(got) != "js" {
		t.Fatalf("嵌套文件不对：%q", got)
	}
}

func TestExtractZipRejectsSymlink(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "web/link", Method: zip.Store}
	h.SetMode(os.ModeSymlink | 0o777)
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatalf("创建符号链接条目：%v", err)
	}
	_, _ = w.Write([]byte("naven.exe"))
	_ = zw.Close()

	if err := extractZip(writeTempZip(t, buf.Bytes()), t.TempDir()); err == nil {
		t.Fatal("符号链接应该被拒绝")
	}
}

func TestVerifyStagedMissingFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "version.json"), []byte(`{"version":"0.2.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyStaged(dir, "0.2.0"); err == nil {
		t.Fatal("缺 naven.exe 时应该报错")
	}
}
