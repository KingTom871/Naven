package dialogue

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 统计两份内容有多少行不同。
func diffLines(a, b []byte) int {
	la := strings.Split(string(a), "\n")
	lb := strings.Split(string(b), "\n")
	n := 0
	for i := 0; i < len(la) && i < len(lb); i++ {
		if la[i] != lb[i] {
			n++
		}
	}
	if len(la) > len(lb) {
		n += len(la) - len(lb)
	} else {
		n += len(lb) - len(la)
	}
	return n
}

func TestPlanWriteOneLine(t *testing.T) {
	body := "Key,Dialogue,Context\r\n" +
		"[CALL]A_0,零,场景\r\n" +
		"[CALL]A_1,一,场景\r\n" +
		"[CALL]A_2,二,场景\r\n"
	p := writeFile(t, "w1.csv", body, []byte{0xEF, 0xBB, 0xBF})
	before, _ := os.ReadFile(p)

	tb := Load(p, Options{})
	plan, err := PlanWrite(p, tb, map[string]string{"[CALL]A_1": "改过的一"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.LinesChanged != 1 {
		t.Fatalf("应改 1 行，实际 %d", plan.LinesChanged)
	}
	if n := diffLines(before, plan.NewBytes); n != 1 {
		t.Fatalf("逐行比对应只差 1 行，实际 %d", n)
	}
	if !bytes.HasPrefix(plan.NewBytes, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("BOM 丢了")
	}
	if bytes.Count(plan.NewBytes, []byte("\r\n")) != bytes.Count(plan.NewBytes, []byte("\n")) {
		t.Fatal("CRLF 被改了")
	}

	// 写回后再读，值要对
	if err := os.WriteFile(p, plan.NewBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	tb2 := Load(p, Options{})
	if tb2.ByKey["[CALL]A_1"].Text != "改过的一" {
		t.Fatalf("读回 %q", tb2.ByKey["[CALL]A_1"].Text)
	}
	if tb2.ByKey["[CALL]A_0"].Text != "零" {
		t.Fatal("其他行被改动了")
	}
}

func TestPlanWriteNeedsQuote(t *testing.T) {
	body := "Key,Dialogue,Context\r\n[CALL]B_0,old,\r\n"
	p := writeFile(t, "w2.csv", body, nil)
	tb := Load(p, Options{})
	plan, err := PlanWrite(p, tb, map[string]string{"[CALL]B_0": "a, b"})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Changes[0].Quoted {
		t.Fatal("含逗号应加引号")
	}
	_ = os.WriteFile(p, plan.NewBytes, 0o644)
	tb2 := Load(p, Options{})
	if tb2.ByKey["[CALL]B_0"].Text != "a, b" {
		t.Fatalf("读回 %q", tb2.ByKey["[CALL]B_0"].Text)
	}
}

func TestPlanWriteGBK(t *testing.T) {
	raw, err := simplifiedGBK("Key,Dialogue,Context\r\n[CALL]C_0,旧,场景\r\n")
	if err != nil {
		t.Skip("GBK 不可用")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "w3.csv")
	_ = os.WriteFile(p, raw, 0o644)

	tb := Load(p, Options{})
	if tb.Profile.Encoding != "gbk" {
		t.Fatalf("编码 %s", tb.Profile.Encoding)
	}
	plan, err := PlanWrite(p, tb, map[string]string{"[CALL]C_0": "新的中文"})
	if err != nil {
		t.Fatal(err)
	}
	// 新字节里不应出现 UTF-8 的三字节序列
	if bytes.Contains(plan.NewBytes, []byte("新的中文")) {
		t.Fatal("没有按 GBK 编码写回")
	}
	_ = os.WriteFile(p, plan.NewBytes, 0o644)
	tb2 := Load(p, Options{})
	if tb2.ByKey["[CALL]C_0"].Text != "新的中文" {
		t.Fatalf("读回 %q", tb2.ByKey["[CALL]C_0"].Text)
	}
}

func TestPlanWriteUTF16(t *testing.T) {
	src := "Key,Dialogue,Context\r\n[CALL]D_0,旧,\r\n"
	raw := append([]byte{0xFF, 0xFE}, encodeUTF16(src, false)...)
	dir := t.TempDir()
	p := filepath.Join(dir, "w4.csv")
	_ = os.WriteFile(p, raw, 0o644)

	tb := Load(p, Options{})
	plan, err := PlanWrite(p, tb, map[string]string{"[CALL]D_0": "改"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(plan.NewBytes, []byte{0xFF, 0xFE}) {
		t.Fatal("UTF-16 BOM 丢了")
	}
}

func TestPlanWriteNoChange(t *testing.T) {
	body := "Key,Dialogue,Context\r\n[CALL]E_0,a,\r\n"
	p := writeFile(t, "w5.csv", body, []byte{0xEF, 0xBB, 0xBF})
	before, _ := os.ReadFile(p)
	tb := Load(p, Options{})
	plan, err := PlanWrite(p, tb, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Identical || !bytes.Equal(before, plan.NewBytes) {
		t.Fatal("没有改动时不该产生差异")
	}
}

func TestPlanWriteBrokenLineStillEditable(t *testing.T) {
	// 用逐行读法时，坏引号那一行依然是单独一行，可以改
	body := "Key,Dialogue,Context\r\n" +
		"[CALL]F_0,first,\"\r\n" +
		"[CALL]F_1,second,\r\n"
	p := writeFile(t, "w6.csv", body, nil)
	tb := Load(p, Options{})
	before, _ := os.ReadFile(p)
	plan, err := PlanWrite(p, tb, map[string]string{"[CALL]F_1": "second edited"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Locked) != 0 {
		t.Fatalf("不该锁定：%+v", plan.Locked)
	}
	if n := diffLines(before, plan.NewBytes); n != 1 {
		t.Fatalf("只应差 1 行，实际 %d", n)
	}
}

func TestPlanWriteRealTable(t *testing.T) {
	base := filepath.Join("..", "..", "..", "..", "..", "SWATA_01")
	src := filepath.Join(base, "sub_en.csv")
	if _, err := os.Stat(src); err != nil {
		t.Skip("没有真实表")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "sub_en.csv")
	raw, _ := os.ReadFile(src)
	_ = os.WriteFile(p, raw, 0o644)

	tb := Load(p, Options{})
	keys := []string{"[CALL]EnvCoyote_1", "[CALL]EnvDealer_0", "[CALL]EnvFarmS_1"}
	changes := map[string]string{}
	for _, k := range keys {
		if row, ok := tb.ByKey[k]; ok {
			changes[k] = row.Text + " (edited)"
		}
	}
	if len(changes) != len(keys) {
		t.Fatalf("只找到 %d 个 key", len(changes))
	}
	plan, err := PlanWrite(p, tb, changes)
	if err != nil {
		t.Fatal(err)
	}
	if plan.LinesChanged != len(keys) {
		t.Fatalf("应改 %d 行，实际 %d", len(keys), plan.LinesChanged)
	}
	if n := diffLines(raw, plan.NewBytes); n != len(keys) {
		t.Fatalf("逐行比对差 %d 行", n)
	}

	_ = os.WriteFile(p, plan.NewBytes, 0o644)
	tb2 := Load(p, Options{})
	for k, v := range changes {
		if tb2.ByKey[k].Text != v {
			t.Fatalf("%s 读回 %q", k, tb2.ByKey[k].Text)
		}
	}
	if tb2.Profile.Swallowed != 0 {
		t.Fatalf("写回后丢了 %d 条", tb2.Profile.Swallowed)
	}
}
