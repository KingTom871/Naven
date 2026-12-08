package update

import "testing"

func TestParseVersion(t *testing.T) {
	cases := []string{"0.1.0", "v0.1.0", "1.2.3", "0.1.0-dev", "1.0.0-rc.1", "2.0.0+build.5"}
	for _, s := range cases {
		if _, err := ParseVersion(s); err != nil {
			t.Fatalf("ParseVersion(%q) 出错：%v", s, err)
		}
	}
	for _, s := range []string{"", "v", "1.2.3.4", "1.x.0", "-1.0.0", "1..0"} {
		if _, err := ParseVersion(s); err == nil {
			t.Fatalf("ParseVersion(%q) 应该失败", s)
		}
	}
}

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0", "0.1.0", 0},
		{"v0.1.0", "0.1.0", 0},
		{"0.2.0", "0.1.9", 1},
		{"0.1.0", "0.1.0-dev", 1},
		{"0.1.0-dev", "0.1.0-dev.1", -1},
		{"1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-beta", "1.0.0-alpha", 1},
		{"1.0.0", "1.0.1", -1},
		{"10.0.0", "9.9.9", 1},
	}
	for _, c := range cases {
		a, err := ParseVersion(c.a)
		if err != nil {
			t.Fatalf("解析 %q：%v", c.a, err)
		}
		b, err := ParseVersion(c.b)
		if err != nil {
			t.Fatalf("解析 %q：%v", c.b, err)
		}
		if got := a.Compare(b); got != c.want {
			t.Fatalf("%s vs %s = %d，期望 %d", c.a, c.b, got, c.want)
		}
	}
}
