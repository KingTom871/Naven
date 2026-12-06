package store

import (
	"path/filepath"
	"testing"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestBuildLifecycle(t *testing.T) {
	s := openTemp(t)
	const lib = "demo"

	items := []Item{
		{Key: "A_0", Action: "material", Material: "x.ogg", Bytes: 100},
		{Key: "A_1", Action: "blank"},
	}
	id, err := s.AddBuild(lib, "partial", map[string]int{"material": 1, "blank": 1}, 2, "demo/m.csv", items, 0.2)
	if err != nil {
		t.Fatal(err)
	}

	marks, _ := s.Marks(lib)
	if len(marks) != 2 || marks["A_0"].Action != "material" || marks["A_1"].Action != "blank" {
		t.Fatalf("marks 不对: %+v", marks)
	}

	list, _ := s.ListBuilds(lib, 0)
	if len(list) != 1 || list[0].Items != 2 {
		t.Fatalf("历史不对: %+v", list)
	}

	// 第二批覆盖 A_0
	id2, _ := s.AddBuild(lib, "all", map[string]int{"material": 1}, 1, "", []Item{
		{Key: "A_0", Action: "material", Material: "y.ogg"},
	}, 0)
	marks, _ = s.Marks(lib)
	if marks["A_0"].Material != "y.ogg" || marks["A_0"].Build != id2 {
		t.Fatalf("覆盖后状态不对: %+v", marks["A_0"])
	}

	// 删第二批 -> A_0 回到第一批
	keys, err := s.DeleteBuild(lib, id2)
	if err != nil || len(keys) != 1 {
		t.Fatalf("删除失败: %v %v", keys, err)
	}
	marks, _ = s.Marks(lib)
	if marks["A_0"].Build != id || marks["A_0"].Material != "x.ogg" {
		t.Fatalf("回退不对: %+v", marks["A_0"])
	}

	// 删第一批 -> 标记清空
	if _, err := s.DeleteBuild(lib, id); err != nil {
		t.Fatal(err)
	}
	marks, _ = s.Marks(lib)
	if len(marks) != 0 {
		t.Fatalf("应清空，剩 %+v", marks)
	}
	n, _ := s.CountBuilds(lib)
	if n != 0 {
		t.Fatalf("批次应为 0，实际 %d", n)
	}
}

func TestEditsAndBackups(t *testing.T) {
	s := openTemp(t)
	const lib = "demo"

	if err := s.SetEdit(lib, "A_0", "zh", "改过"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEdit(lib, "A_0", "en", "edited"); err != nil {
		t.Fatal(err)
	}
	edits, _ := s.Edits(lib)
	if edits["A_0"]["zh"] != "改过" || edits["A_0"]["en"] != "edited" {
		t.Fatalf("edits 不对: %+v", edits)
	}

	if err := s.DelEdit(lib, "A_0", "zh"); err != nil {
		t.Fatal(err)
	}
	edits, _ = s.Edits(lib)
	if _, ok := edits["A_0"]["zh"]; ok {
		t.Fatal("zh 没删掉")
	}

	if err := s.AddAudioBackup(lib, "A_0", "/tmp/a.ogg", 123); err != nil {
		t.Fatal(err)
	}
	// 重复添加不覆盖
	_ = s.AddAudioBackup(lib, "A_0", "/tmp/other.ogg", 9)
	p, ok := s.AudioBackup(lib, "A_0")
	if !ok || p != "/tmp/a.ogg" {
		t.Fatalf("备份路径 %q", p)
	}

	st, _ := s.Stats(lib)
	if st.Edits != 1 || st.Backups != 1 {
		t.Fatalf("统计不对: %+v", st)
	}
}

func TestPurge(t *testing.T) {
	s := openTemp(t)
	const lib = "demo"
	_, _ = s.AddBuild(lib, "all", map[string]int{"material": 1}, 1, "", []Item{{Key: "A_0", Action: "material"}}, 0)
	_ = s.SetEdit(lib, "A_0", "zh", "x")
	_ = s.AddAudioBackup(lib, "A_0", "/tmp/a", 1)

	if err := s.PurgeLib(lib); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Stats(lib)
	if st.Builds != 0 || st.Edits != 0 || st.Backups != 0 || st.Marks != 0 {
		t.Fatalf("没清干净: %+v", st)
	}
}
