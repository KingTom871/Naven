package dialogue

import (
	"os"
	"strings"
)

// Change 是一处改动：行号 + 改前改后。
type Change struct {
	Key    string `json:"key"`
	Line   int    `json:"line"`
	Before string `json:"before"`
	After  string `json:"after"`
	Quoted bool   `json:"quoted"` // 新文本需要额外加引号
}

// Locked 是拒绝改写的位置及原因。
type Locked struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// Plan 描述"只改这些字段"之后文件会变成什么样，此时还没落盘。
type Plan struct {
	NewBytes     []byte
	Changes      []Change
	Locked       []Locked
	Missing      []string
	LinesChanged int
	Identical    bool
}

// PlanWrite 计算写回结果。changes 是 key -> 新台词。
//
// 只替换台词字段那一段字节：编码、换行、引号风格、列数、空行、重复 Key 都不动。
func PlanWrite(path string, t *Table, changes map[string]string) (*Plan, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	txt, err := Decode(raw)
	if err != nil {
		return nil, err
	}

	lines := splitKeepEOL(txt.Body)
	col := t.Profile.Map.Text
	plan := &Plan{}

	// 按行号收集改动，避免同一行被改两次
	pending := map[int]string{}

	for key, newText := range changes {
		row, ok := t.ByKey[key]
		if !ok {
			plan.Missing = append(plan.Missing, key)
			continue
		}
		if row.LineEnd != row.LineStart {
			plan.Locked = append(plan.Locked, Locked{Key: key,
				Reason: "这条记录跨了多个物理行，暂不就地改写"})
			continue
		}
		idx := row.LineStart - 1
		if idx < 0 || idx >= len(lines) {
			plan.Locked = append(plan.Locked, Locked{Key: key, Reason: "行号越界"})
			continue
		}
		body, eol := splitEOL(lines[idx])
		spans := fieldSpans(body, t.Profile.Delimiter)
		if col < 0 || col >= len(spans) {
			plan.Locked = append(plan.Locked, Locked{Key: key,
				Reason: "这行没有对应的台词列"})
			continue
		}
		sp := spans[col]
		oldVal := unquote(body[sp.start:sp.end])
		if oldVal != row.Text {
			plan.Locked = append(plan.Locked, Locked{Key: key,
				Reason: "文件内容和之前读到的对不上，可能被外部改过"})
			continue
		}
		newRaw := encodeField(newText, sp.quoted, t.Profile.Delimiter)
		pending[idx] = body[:sp.start] + newRaw + body[sp.end:] + eol
		plan.Changes = append(plan.Changes, Change{
			Key: key, Line: row.LineStart, Before: row.Text, After: newText,
			Quoted: newRaw != newText,
		})
	}

	for idx, line := range pending {
		if lines[idx] != line {
			lines[idx] = line
			plan.LinesChanged++
		}
	}
	newBody := strings.Join(lines, "")
	plan.NewBytes = txt.Encode(newBody)
	plan.Identical = string(plan.NewBytes) == string(raw)
	return plan, nil
}

type span struct {
	start, end int
	quoted     bool
}

// fieldSpans 切出每个字段在行内的字节区间。引号不成对时按普通切分处理。
func fieldSpans(line, delim string) []span {
	if strings.Count(line, `"`)%2 == 1 {
		var out []span
		start := 0
		for i := 0; i < len(line); i++ {
			if line[i] == delim[0] {
				out = append(out, span{start: start, end: i})
				start = i + 1
			}
		}
		return append(out, span{start: start, end: len(line)})
	}
	var out []span
	start, inQuote := 0, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			inQuote = !inQuote
		case delim[0]:
			if !inQuote {
				out = append(out, span{start: start, end: i, quoted: strings.HasPrefix(line[start:i], `"`)})
				start = i + 1
			}
		}
	}
	return append(out, span{start: start, end: len(line), quoted: strings.HasPrefix(line[start:], `"`)})
}

// encodeField 按需加引号。原来带引号的保持带引号。
func encodeField(v string, quoted bool, delim string) string {
	need := quoted || strings.Contains(v, delim) ||
		strings.ContainsAny(v, "\"\r\n") || v != strings.TrimSpace(v)
	if !need {
		return v
	}
	return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
}

func splitKeepEOL(body string) []string {
	var out []string
	start := 0
	for i := 0; i < len(body); i++ {
		if body[i] == '\n' {
			out = append(out, body[start:i+1])
			start = i + 1
		}
	}
	if start < len(body) {
		out = append(out, body[start:])
	}
	return out
}

func splitEOL(line string) (body, eol string) {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return line[:len(line)-2], "\r\n"
	case strings.HasSuffix(line, "\n"):
		return line[:len(line)-1], "\n"
	default:
		return line, ""
	}
}
