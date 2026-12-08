package server

import (
	"os"
	"path/filepath"
	"testing"
)

// 重名不覆盖：base 在就退到 -unpacked，再退到 -unpacked-2。
func TestUniqueUnpackDir(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "pakchunk999-x")

	if got := uniqueUnpackDir(base); got != base {
		t.Fatalf("empty slot: got %q, want %q", got, base)
	}

	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	want := base + "-unpacked"
	if got := uniqueUnpackDir(base); got != want {
		t.Fatalf("base taken: got %q, want %q", got, want)
	}

	if err := os.Mkdir(want, 0o755); err != nil {
		t.Fatal(err)
	}
	want2 := base + "-unpacked-2"
	if got := uniqueUnpackDir(base); got != want2 {
		t.Fatalf("both taken: got %q, want %q", got, want2)
	}
}

func TestUnpackedCountRegex(t *testing.T) {
	line := "Unpacked 32896 files to D:\\out\\pak from D:\\in\\pak.pak\n"
	m := unpackedRe.FindStringSubmatch(line)
	if m == nil || m[1] != "32896" {
		t.Fatalf("regex did not match: %v", m)
	}
}
