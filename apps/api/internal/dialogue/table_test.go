package dialogue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func writeFile(t *testing.T, name, body string, bom []byte) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	data := append(append([]byte{}, bom...), []byte(body)...)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestStandard(t *testing.T) {
	body := "Key,Dialogue,Context\r\n[CALL]A_0,零,场景\r\n[CALL]A_1,一,场景\r\n"
	p := writeFile(t, "zh.csv", body, []byte{0xEF, 0xBB, 0xBF})
	tb := Load(p, Options{})

	pr := tb.Profile
	if !pr.OK || pr.Encoding != "utf-8-bom" || pr.EOLStyle != "CRLF" {
		t.Fatalf("格式探测不对：%+v", pr)
	}
	if pr.Delimiter != "," || !pr.HasHeader {
		t.Fatalf("分隔符/表头不对：%q %v", pr.Delimiter, pr.HasHeader)
	}
	if pr.Strategy != "quote" {
		t.Fatalf("应选引号感知，实际 %s（%s）", pr.Strategy, pr.Reason)
	}
	if got := tb.ByKey["[CALL]A_1"].Text; got != "一" {
		t.Fatalf("取值 %q", got)
	}
}

func TestSemicolonNoBOMLF(t *testing.T) {
	body := "ID;Text;Note\n[CALL]B_0;line 0;note 0\n[CALL]B_1;line 1;note 1\n"
	p := writeFile(t, "en.csv", body, nil)
	tb := Load(p, Options{})
	pr := tb.Profile
	if pr.Delimiter != ";" || pr.EOLStyle != "LF" || pr.BOM != "" {
		t.Fatalf("探测结果 %+v", []any{pr.Delimiter, pr.EOLStyle, pr.BOM})
	}
	if pr.Map.Text != 1 {
		t.Fatalf("列映射 %+v", pr.Map)
	}
	if tb.ByKey["[CALL]B_0"].Text != "line 0" {
		t.Fatalf("取值 %q", tb.ByKey["[CALL]B_0"].Text)
	}
}

func TestTabAndGBK(t *testing.T) {
	body := "Key\tDialogue\tContext\n[CALL]C_0\t中文台词\t场景\n"
	enc := []byte{}
	gbk, err := simplifiedGBK(body)
	if err != nil {
		t.Skip("GBK 编码不可用")
	}
	enc = gbk
	dir := t.TempDir()
	p := filepath.Join(dir, "gbk.csv")
	if err := os.WriteFile(p, enc, 0o644); err != nil {
		t.Fatal(err)
	}
	tb := Load(p, Options{})
	if tb.Profile.Encoding != "gbk" {
		t.Fatalf("编码应为 gbk，实际 %s", tb.Profile.Encoding)
	}
	if tb.ByKey["[CALL]C_0"].Text != "中文台词" {
		t.Fatalf("取值 %q", tb.ByKey["[CALL]C_0"].Text)
	}
}

func TestUTF16(t *testing.T) {
	src := "Key,Dialogue,Context\r\n[CALL]D_0,零,场景\r\n"
	raw := append([]byte{0xFF, 0xFE}, encodeUTF16(src, false)...)
	dir := t.TempDir()
	p := filepath.Join(dir, "u16.csv")
	_ = os.WriteFile(p, raw, 0o644)
	tb := Load(p, Options{})
	if !tb.Profile.OK || tb.Profile.Encoding != "utf-16-le" {
		t.Fatalf("UTF-16 识别失败：%+v", tb.Profile)
	}
	if tb.ByKey["[CALL]D_0"].Text != "零" {
		t.Fatalf("取值 %q", tb.ByKey["[CALL]D_0"].Text)
	}
}

func TestNoHeader(t *testing.T) {
	body := "[CALL]E_0,a,\n[CALL]E_1,b,\n"
	p := writeFile(t, "nh.csv", body, nil)
	tb := Load(p, Options{})
	if tb.Profile.HasHeader {
		t.Fatal("不该识别成表头")
	}
	if len(tb.ByKey) != 2 {
		t.Fatalf("应读到 2 条，实际 %d", len(tb.ByKey))
	}
}

func TestCommaInsideText(t *testing.T) {
	// 台词里带逗号又没加引号：按列读会被切断，应自动改用首尾取值
	body := "Key,Dialogue,Context\r\n[CALL]F_0,hi, there,ctx\r\n"
	p := writeFile(t, "comma.csv", body, nil)
	tb := Load(p, Options{})
	if tb.Profile.Strategy != "middle" {
		t.Fatalf("应改用首尾取值，实际 %s（%s）", tb.Profile.Strategy, tb.Profile.Reason)
	}
	if got := tb.ByKey["[CALL]F_0"].Text; got != "hi, there" {
		t.Fatalf("取值 %q", got)
	}
}

func TestBrokenQuoteFallsBack(t *testing.T) {
	body := "Key,Dialogue,Context\r\n" +
		"[CALL]G_0,first,\"\r\n" +
		"[CALL]G_1,second,\r\n" +
		"[CALL]G_2,third,\r\n"
	p := writeFile(t, "broken.csv", body, nil)
	tb := Load(p, Options{})
	if tb.Profile.Strategy == "quote" {
		t.Fatalf("引号坏了不该继续用标准读（%s）", tb.Profile.Reason)
	}
	for _, k := range []string{"[CALL]G_0", "[CALL]G_1", "[CALL]G_2"} {
		if _, ok := tb.ByKey[k]; !ok {
			t.Fatalf("%s 没读到", k)
		}
	}
}

func TestDuplicatesAndBlank(t *testing.T) {
	body := "Key,Dialogue,Context\r\n[CALL]H_0,a,\r\n\r\n[CALL]H_0,b,\r\n[CALL]H_1,c,\r\n"
	p := writeFile(t, "dup.csv", body, nil)
	tb := Load(p, Options{})
	if tb.ByKey["[CALL]H_0"].Text != "a" {
		t.Fatalf("重复 Key 应取第一条，实际 %q", tb.ByKey["[CALL]H_0"].Text)
	}
	var hasDup, hasBlank bool
	for _, a := range tb.Profile.Anomalies {
		hasDup = hasDup || a.Type == "duplicate_key"
		hasBlank = hasBlank || a.Type == "blank_line"
	}
	if !hasDup || !hasBlank {
		t.Fatalf("异常没报全：%+v", tb.Profile.Anomalies)
	}
}

func TestRealTables(t *testing.T) {
	base := filepath.Join("..", "..", "..", "..", "..", "SWATA_01")
	if _, err := os.Stat(base); err != nil {
		t.Skip("没有 SWATA_01，跳过真实表测试")
	}
	for _, name := range []string{"sub_zh.csv", "sub_en.csv"} {
		tb := Load(filepath.Join(base, name), Options{})
		if !tb.Profile.OK {
			t.Fatalf("%s 打不开：%s", name, tb.Profile.Error)
		}
		t.Logf("%s: enc=%s eol=%s delim=%q strategy=%s records=%d keys=%d swallowed=%d",
			name, tb.Profile.Encoding, tb.Profile.EOLStyle, tb.Profile.Delimiter,
			tb.Profile.Strategy, tb.Profile.Records, tb.Profile.Keys, tb.Profile.Swallowed)
		if tb.Profile.Swallowed != 0 {
			t.Errorf("%s 还有 %d 条读不到", name, tb.Profile.Swallowed)
		}
		if strings.Contains(name, "en") {
			if _, ok := tb.ByKey["[CALL]EnvCoyote_1"]; !ok {
				t.Error("被坏引号吞掉的 EnvCoyote_1 仍读不到")
			}
		}
	}
}

func simplifiedGBK(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}
