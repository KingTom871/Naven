package update

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s：%v", path, err)
	}
	return string(raw)
}

func TestInstallTreeAndRollback(t *testing.T) {
	root := t.TempDir()
	stage := t.TempDir()

	writeFile(t, filepath.Join(root, "naven.exe"), "old exe")
	writeFile(t, filepath.Join(root, "web", "index.html"), "old web")
	writeFile(t, filepath.Join(root, "version.json"), `{"version":"0.1.0"}`)

	files := validPackageFiles()
	for name, data := range files {
		writeFile(t, filepath.Join(stage, filepath.FromSlash(name)), string(data))
	}

	txn, err := installTree(root, stage, "0.1.0")
	if err != nil {
		t.Fatalf("安装失败：%v", err)
	}
	if got := readFile(t, filepath.Join(root, "naven.exe")); got != "new exe" {
		t.Fatalf("新 exe 内容不对：%q", got)
	}
	if got := readFile(t, filepath.Join(root, "naven.exe.old-0.1.0")); got != "old exe" {
		t.Fatalf("旧 exe 没备份：%q", got)
	}
	if got := readFile(t, filepath.Join(root, "web", "index.html")); got != "<html></html>" {
		t.Fatalf("新前端内容不对：%q", got)
	}

	txn.Rollback()
	if got := readFile(t, filepath.Join(root, "naven.exe")); got != "old exe" {
		t.Fatalf("回滚后 exe 没恢复：%q", got)
	}
	if got := readFile(t, filepath.Join(root, "web", "index.html")); got != "old web" {
		t.Fatalf("回滚后前端没恢复：%q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "naven.exe.old-0.1.0")); !os.IsNotExist(err) {
		t.Fatal("回滚后备份应该被改名回去")
	}
}

func TestInstallTreeRejectsUnknownEntry(t *testing.T) {
	root := t.TempDir()
	stage := t.TempDir()
	writeFile(t, filepath.Join(stage, "evil.txt"), "bad")
	if _, err := installTree(root, stage, "0.1.0"); err == nil {
		t.Fatal("未知顶层项应该被拒绝")
	}
}
