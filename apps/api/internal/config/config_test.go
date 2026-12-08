package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNewPathsKeepsProgramDirClean(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(t.TempDir(), "Naven")
	t.Setenv("NAVEN_DATA", data)
	t.Setenv("NAVEN_CONFIG", "")

	writeTestFile(t, filepath.Join(root, "naven.exe"), "exe")
	writeTestFile(t, filepath.Join(root, "web", "index.html"), "web")

	p, err := NewPaths(root)
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	if p.Data != data || p.Config != data {
		t.Fatalf("数据目录不对：%+v", p)
	}
	if p.Work != filepath.Join(data, "work") {
		t.Fatalf("work 没放到数据目录：%s", p.Work)
	}
	if _, err := os.Stat(filepath.Join(root, "work")); !os.IsNotExist(err) {
		t.Fatal("程序目录不应该再创建 work")
	}
	for _, dir := range []string{p.Work, p.Cache, p.Uploads, p.Backups, p.Manifests, p.Packs, p.PackWork, p.Update} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Fatalf("目录没创建：%s (%v)", dir, err)
		}
	}
}

func TestNewPathsMigratesLegacyWork(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(t.TempDir(), "Naven")
	t.Setenv("NAVEN_DATA", data)
	t.Setenv("NAVEN_CONFIG", "")

	writeTestFile(t, filepath.Join(root, "work", "app.db"), "db")
	writeTestFile(t, filepath.Join(root, "work", "backups", "lib", "a.ogg"), "audio")
	writeTestFile(t, filepath.Join(root, "manifests", "lib", "manifest.csv"), "csv")

	p, err := NewPaths(root)
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	if got := readTestFile(t, filepath.Join(p.Work, "app.db")); got != "db" {
		t.Fatalf("数据库没迁移过来：%q", got)
	}
	if got := readTestFile(t, filepath.Join(p.Backups, "lib", "a.ogg")); got != "audio" {
		t.Fatalf("备份没迁移过来：%q", got)
	}
	if got := readTestFile(t, filepath.Join(p.Manifests, "lib", "manifest.csv")); got != "csv" {
		t.Fatalf("清单没迁移过来：%q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "work")); !os.IsNotExist(err) {
		t.Fatal("迁移后程序目录的 work 应该被移走")
	}
	if _, err := os.Stat(filepath.Join(root, "manifests")); !os.IsNotExist(err) {
		t.Fatal("迁移后程序目录的 manifests 应该被移走")
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s：%v", path, err)
	}
	return string(raw)
}
