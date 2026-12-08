package update

import (
	"fmt"
	"strconv"
	"strings"
)

// Version 是一个够用的语义化版本：主.次.修，可带预发布段。
//
// 预发布段不能丢：开发构建（0.1.0-dev）必须排在同一个正式版（0.1.0）之前，
// 否则开发机上会一直提示"有新版可装"。
type Version struct {
	Major int
	Minor int
	Patch int
	Pre   []string
}

// ParseVersion 接受 0.1.0、v0.1.0、0.1.0-dev、1.2.3-rc.1 这些写法。
// 构建元数据（+abc）直接忽略。
func ParseVersion(s string) (Version, error) {
	orig := strings.TrimSpace(s)
	s = strings.TrimPrefix(strings.TrimPrefix(orig, "v"), "V")
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}

	var pre []string
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre = strings.Split(s[i+1:], ".")
		s = s[:i]
	}

	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 || parts[0] == "" {
		return Version{}, fmt.Errorf("版本号格式不对：%q", orig)
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Version{}, fmt.Errorf("版本号格式不对：%q", orig)
		}
		nums[i] = n
	}
	for _, p := range pre {
		if p == "" {
			return Version{}, fmt.Errorf("版本号格式不对：%q", orig)
		}
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2], Pre: pre}, nil
}

// Compare 返回 -1 / 0 / 1。预发布规则按 semver 2.0：
// 没有预发布段的大于有预发布段的；数字段按数值比；数字段小于字母段。
func (v Version) Compare(o Version) int {
	if c := cmpInt(v.Major, o.Major); c != 0 {
		return c
	}
	if c := cmpInt(v.Minor, o.Minor); c != 0 {
		return c
	}
	if c := cmpInt(v.Patch, o.Patch); c != 0 {
		return c
	}
	return cmpPre(v.Pre, o.Pre)
}

func (v Version) Less(o Version) bool { return v.Compare(o) < 0 }

func (v Version) String() string {
	out := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		out += "-" + strings.Join(v.Pre, ".")
	}
	return out
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func cmpPre(a, b []string) int {
	switch {
	case len(a) == 0 && len(b) == 0:
		return 0
	case len(a) == 0:
		return 1 // 0.1.0 > 0.1.0-dev
	case len(b) == 0:
		return -1
	}

	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := a[i], b[i]
		xn, xerr := strconv.Atoi(x)
		yn, yerr := strconv.Atoi(y)
		switch {
		case xerr == nil && yerr == nil:
			if c := cmpInt(xn, yn); c != 0 {
				return c
			}
		case xerr == nil:
			return -1 // 数字段低于字母段
		case yerr == nil:
			return 1
		default:
			if x != y {
				if x < y {
					return -1
				}
				return 1
			}
		}
	}

	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}
