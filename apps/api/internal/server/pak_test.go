package server

import (
	"os"
	"path/filepath"
	"testing"

	"naven/internal/config"
	"naven/internal/store"
)

func TestNormalizePakName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"SWATA_01", "SWATA_01"},
		{"  SWATA fix  ", "SWATA fix"},
		{"pakchunk999-SWATA", "SWATA"},
		{"PAKCHUNK999-SWATA.pak", "SWATA"},
		{"my:mod?*", "my_mod"},
		{"   ", ""},
		{"...", ""},
		{"a/b\\c", "a_b_c"},
	}
	for _, c := range cases {
		if got := normalizePakName(c.in); got != c.want {
			t.Errorf("normalizePakName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestVoiceSet(t *testing.T) {
	cases := []struct{ in, want string }{
		{`D:\Audio\SWATA_01`, "SWATA_01"},
		{`D:\Audio\SWATA_01\`, "SWATA_01"},
		{`D:\Audio\my set`, "my set"},
		{`D:\Audio\`, "Audio"},
		{".", ""},
	}
	for _, c := range cases {
		if got := voiceSet(c.in); got != c.want {
			t.Errorf("voiceSet(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// 默认只打包改动过的文件：keep 不算改动，磁盘上没了的文件记进 skipped。
func TestPakKeysDefaultOnlyChanged(t *testing.T) {
	libDir := t.TempDir()
	for _, key := range []string{"a_0", "b_1", "c_2"} {
		if err := os.WriteFile(filepath.Join(libDir, key+".ogg"), []byte("OggS"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	st, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	lib := &config.Library{ID: "lib", Path: libDir}
	if _, err := st.AddBuild("lib", "all", map[string]int{"material": 1, "keep": 1}, 2, "", []store.Item{
		{Key: "a_0", Action: "material"},
		{Key: "b_1", Action: "keep"},
		{Key: "z_9", Action: "blank"}, // 数据库里有、磁盘上没有
	}, 0); err != nil {
		t.Fatal(err)
	}

	s := &Server{store: st}
	keys, skipped, err := s.pakKeys(lib, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0] != "a_0" {
		t.Fatalf("keys = %v, want [a_0]", keys)
	}
	if len(skipped) != 1 || skipped[0] != "z_9" {
		t.Fatalf("skipped = %v, want [z_9]", skipped)
	}
}
