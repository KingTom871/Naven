package dialogue

import (
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

// 列位置。Ctx 为 nil 表示这张表没有备注列。
type Columns struct {
	Key  int  `json:"key"`
	Text int  `json:"text"`
	Ctx  *int `json:"ctx"`
}

// 一行动词条。LineStart/LineEnd 是它在原文里的物理行号（1 起），写回时要用。
type Row struct {
	Key       string   `json:"key"`
	Text      string   `json:"text"`
	Ctx       string   `json:"ctx"`
	Fields    []string `json:"-"`
	LineStart int      `json:"lineStart"`
	LineEnd   int      `json:"lineEnd"`
	Notes     []string `json:"notes,omitempty"`
}

// 一种解析方式的结果。
type strategyResult struct {
	name  string
	label string
	rows  []Row
	err   error
}

var (
	strategyLabels = map[string]string{
		"quote":  "引号感知",
		"line":   "逐行切分",
		"middle": "首尾取值",
	}
	delimiters = []struct {
		ch    string
		label string
	}{
		{",", "逗号"}, {";", "分号"}, {"\t", "制表符"}, {"|", "竖线"},
	}
	headerKeyNames = map[string]bool{"key": true, "id": true, "name": true, "file": true,
		"voice": true, "audio": true, "键": true, "文件名": true}
	headerTextNames = map[string]bool{"dialogue": true, "text": true, "caption": true,
		"subtitle": true, "line": true, "台词": true, "字幕": true, "文本": true}
	headerCtxNames = map[string]bool{"context": true, "note": true, "notes": true, "desc": true,
		"comment": true, "备注": true, "场景": true}
)

// SniffDelimiter 选一个"每行列数最一致"的分隔符。
func SniffDelimiter(lines []string) (string, string) {
	bestScore, bestCh, bestLabel := 0.0, ",", "逗号"
	sample := lines
	if len(sample) > 400 {
		sample = sample[:400]
	}
	for _, d := range delimiters {
		counts := map[int]int{}
		total := 0
		for _, ln := range sample {
			if strings.TrimSpace(ln) == "" {
				continue
			}
			counts[countFields(ln, d.ch)]++
			total++
		}
		if total == 0 {
			continue
		}
		topN, topC := 1, 0
		for n, c := range counts {
			if c > topC || (c == topC && n > topN) {
				topN, topC = n, c
			}
		}
		if topN < 2 {
			continue
		}
		score := float64(topC) / float64(total) * float64(topN-1) / 4
		if score > bestScore {
			bestScore, bestCh, bestLabel = score, d.ch, d.label
		}
	}
	return bestCh, bestLabel
}

// countFields 数分隔符，引号内的不算（引号不成对时按普通字符处理）。
func countFields(line, delim string) int {
	if strings.Count(line, `"`)%2 == 1 {
		return strings.Count(line, delim) + 1
	}
	n, inQuote := 1, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			inQuote = !inQuote
		case delim[0]:
			if !inQuote {
				n++
			}
		}
	}
	return n
}

// splitFields 按分隔符切一行，去掉字段外层引号并还原 ""。
func splitFields(line, delim string) []string {
	if line == "" {
		return nil
	}
	parts := strings.Split(line, delim)
	for i, p := range parts {
		parts[i] = unquote(p)
	}
	return parts
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.ReplaceAll(s, `""`, `"`)
	}
	return s
}

// ColumnsFrom 根据表头或列宽推断列位置。
func ColumnsFrom(header []string, width int) Columns {
	if header != nil {
		c := Columns{Key: 0, Text: 1}
		for i, h := range header {
			h = strings.ToLower(strings.TrimSpace(h))
			if headerKeyNames[h] {
				c.Key = i
			}
			if headerTextNames[h] {
				c.Text = i
			}
			if headerCtxNames[h] {
				i := i
				c.Ctx = &i
			}
		}
		if c.Text >= len(header) {
			c.Text = min(1, len(header)-1)
		}
		if c.Text == c.Key && len(header) > 1 {
			c.Text = min(c.Key+1, len(header)-1)
		}
		return c
	}
	c := Columns{Key: 0, Text: 0}
	if width > 1 {
		c.Text = 1
	}
	if width > 2 {
		i := 2
		c.Ctx = &i
	}
	return c
}

func looksLikeHeader(fields []string) bool {
	for _, f := range fields {
		f = strings.ToLower(strings.TrimSpace(f))
		if headerKeyNames[f] || headerTextNames[f] || headerCtxNames[f] {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- 三种解析

func parseQuoted(body, delim string, cols Columns, hasHeader bool) ([]Row, error) {
	if len(delim) != 1 || delim[0] > utf8.RuneSelf {
		return nil, errors.New("分隔符不支持")
	}
	r := csv.NewReader(strings.NewReader(body))
	r.Comma = rune(delim[0])
	r.FieldsPerRecord = -1
	r.LazyQuotes = false

	var rows []Row
	first := true
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return rows, err
		}
		if first && hasHeader {
			first = false
			continue
		}
		first = false
		if blankFields(rec) {
			continue
		}
		start, _ := r.FieldPos(0)
		end := start
		for _, f := range rec {
			end += strings.Count(f, "\n")
		}
		rows = append(rows, buildRow(rec, cols, start, end))
	}
	return rows, nil
}

func parseLine(body, delim string, cols Columns, hasHeader bool) ([]Row, error) {
	var rows []Row
	lines := splitLines(body)
	first := true
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if first && hasHeader {
			first = false
			continue
		}
		first = false
		rows = append(rows, buildRow(splitFields(ln, delim), cols, i+1, i+1))
	}
	return rows, nil
}

// parseMiddle 把"首段之后的全部内容"当作台词，末段当备注。
// 用来处理台词里带分隔符、但没加引号的表。
func parseMiddle(body, delim string, cols Columns, hasHeader bool) ([]Row, error) {
	var rows []Row
	lines := splitLines(body)
	first := true
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if first && hasHeader {
			first = false
			continue
		}
		first = false
		parts := strings.Split(ln, delim)
		var rec []string
		switch len(parts) {
		case 0, 1:
			rec = parts
		case 2:
			rec = parts
		default:
			rec = []string{parts[0], strings.Join(parts[1:len(parts)-1], delim), parts[len(parts)-1]}
		}
		for j := range rec {
			rec[j] = unquote(rec[j])
		}
		rows = append(rows, buildRow(rec, Columns{Key: 0, Text: 1, Ctx: ctxIfLong(rec)}, i+1, i+1))
	}
	return rows, nil
}

func ctxIfLong(rec []string) *int {
	if len(rec) > 2 {
		i := 2
		return &i
	}
	return nil
}

func buildRow(rec []string, cols Columns, start, end int) Row {
	row := Row{Fields: rec, LineStart: start, LineEnd: end}
	row.Key = fieldAt(rec, cols.Key)
	row.Text = fieldAt(rec, cols.Text)
	if cols.Ctx != nil {
		row.Ctx = fieldAt(rec, *cols.Ctx)
	}
	if end > start {
		row.Notes = append(row.Notes, "multiline")
	}
	return row
}

func fieldAt(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

func blankFields(rec []string) bool {
	for _, f := range rec {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}

func splitLines(body string) []string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\r", "\n")
	return strings.Split(strings.TrimSuffix(body, "\n"), "\n")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
