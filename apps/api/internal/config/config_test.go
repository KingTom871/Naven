package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewPathsUsesDocumentsOnly(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	p, err := NewPaths(root)
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}

	wantData := filepath.Join(home, "Documents", "Naven")
	if p.Data != wantData || p.Config != wantData {
		t.Fatalf("数据目录应该固定为 %s，实际 %+v", wantData, p)
	}
	if p.Work != filepath.Join(wantData, "work") {
		t.Fatalf("work 应该在数据目录里：%s", p.Work)
	}
	for _, dir := range []string{p.Work, p.Cache, p.Uploads, p.Backups, p.Manifests, p.Packs, p.PackWork, p.Update} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Fatalf("目录没创建：%s (%v)", dir, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "work")); !os.IsNotExist(err) {
		t.Fatal("程序目录不应该创建 work")
	}
}

func TestDataDirCreatesMissingDocuments(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	dir, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir: %v", err)
	}
	if dir != filepath.Join(home, "Documents", "Naven") {
		t.Fatalf("DataDir = %s", dir)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("数据目录没创建：%v", err)
	}
}
