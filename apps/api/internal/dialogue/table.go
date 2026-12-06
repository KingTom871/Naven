package dialogue

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Options 是用户在界面上手动指定的覆盖项；零值表示全部自动探测。
type Options struct {
	Encoding  string
	Delimiter string
	HasHeader *bool
	Strategy  string
	Map       *Columns
}

type Anomaly struct {
	Type   string `json:"type"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Detail string `json:"detail,omitempty"`
	Keys   []string `json:"keys,omitempty"`
	Lines  []int    `json:"lines,omitempty"`
}

type SampleRow struct {
	Key      string `json:"key"`
	Text     string `json:"text"`
	Ctx      string `json:"ctx,omitempty"`
	AsColumn string `json:"asColumn,omitempty"`
	AsJoined string `json:"asJoined,omitempty"`
}

// Profile 是给界面看的"体检报告"。
type Profile struct {
	OK             bool       `json:"ok"`
	Path           string     `json:"path"`
	Name           string     `json:"name"`
	Error          string     `json:"error,omitempty"`
	Encoding       string     `json:"encoding,omitempty"`
	BOM            string     `json:"bom,omitempty"`
	EOLStyle       string     `json:"eolStyle,omitempty"`
	Delimiter      string     `json:"delimiter,omitempty"`
	DelimiterLabel string     `json:"delimiterLabel,omitempty"`
	HasHeader      bool       `json:"hasHeader"`
	Columns        []string   `json:"columns,omitempty"`
	Map            Columns    `json:"map"`
	Strategy       string     `json:"strategy,omitempty"`
	StrategyLabel  string     `json:"strategyLabel,omitempty"`
	Reason         string     `json:"reason,omitempty"`
	Records        int        `json:"records"`
	Keys           int        `json:"keys"`
	Dupes          int        `json:"dupes"`
	FileKeys       int        `json:"fileKeys"`
	Swallowed      int        `json:"swallowed"`
	Ambiguity      int        `json:"ambiguity"`
	Anomalies      []Anomaly  `json:"anomalies"`
	Sample         []SampleRow `json:"sample,omitempty"`
	SampleAmbiguous []SampleRow `json:"sampleAmbiguous,omitempty"`
	Override       Options    `json:"override"`
}

// Table 是解析结果，按 key 索引。
type Table struct {
	Profile Profile
	Rows    []Row
	ByKey   map[string]Row
}

var keyLike = regexp.MustCompile(`^(\[[^\]]{1,16}\][^\s,;|\t]*|[A-Za-z0-9_#\-]{2,})$`)

// Load 读表、探测格式、选策略，返回可直接使用的结构。
func Load(path string, opts Options) *Table {
	t := &Table{ByKey: map[string]Row{}}
	p := Profile{Path: path, Name: filepath.Base(path), Override: opts, Map: Columns{}}

	raw, err := os.ReadFile(path)
	if err != nil {
		p.Error = "读不到文件：" + err.Error()
		t.Profile = p
		return t
	}
	txt, err := Decode(raw)
	if err != nil {
		p.Error = "解码失败：" + err.Error()
		t.Profile = p
		return t
	}
	enc := txt.Enc
	if opts.Encoding != "" {
		enc = opts.Encoding
	}
	p.Encoding, p.BOM, p.EOLStyle = enc, bomName(txt.BOM), txt.EOLStyle

	lines := splitLines(txt.Body)
	delim, delimLabel := SniffDelimiter(lines)
	if opts.Delimiter != "" {
		delim = opts.Delimiter
		delimLabel = labelOf(opts.Delimiter)
	}
	p.Delimiter, p.DelimiterLabel = delim, delimLabel

	firstLine := ""
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			firstLine = ln
			break
		}
	}
	firstFields := splitFields(firstLine, delim)
	hasHeader := looksLikeHeader(firstFields)
	if opts.HasHeader != nil {
		hasHeader = *opts.HasHeader
	}
	p.HasHeader = hasHeader
	if hasHeader {
		p.Columns = firstFields
	}
	width := 2
	for i, ln := range lines {
		if i > 400 {
			break
		}
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if n := countFields(ln, delim); n > width {
			width = n
		}
	}
	cols := ColumnsFrom(p.Columns, width)
	if opts.Map != nil {
		cols = *opts.Map
	}
	p.Map = cols

	results := []strategyResult{
		{"quote", strategyLabels["quote"], nil, nil},
		{"line", strategyLabels["line"], nil, nil},
		{"middle", strategyLabels["middle"], nil, nil},
	}
	for i := range results {
		var rows []Row
		var err error
		switch results[i].name {
		case "quote":
			rows, err = parseQuoted(txt.Body, delim, cols, hasHeader)
		case "line":
			rows, err = parseLine(txt.Body, delim, cols, hasHeader)
		default:
			rows, err = parseMiddle(txt.Body, delim, cols, hasHeader)
		}
		results[i].rows, results[i].err = rows, err
	}

	fileKeys := rawKeys(lines, delim, hasHeader)
	chosen, reason := pickStrategy(results, fileKeys, len(cols.expected()), delim, opts.Strategy)
	p.Strategy, p.StrategyLabel = chosen.name, chosen.label
	p.Reason = reason
	t.Rows = chosen.rows
	for _, r := range t.Rows {
		if r.Key == "" {
			continue
		}
		if _, dup := t.ByKey[r.Key]; dup {
			continue
		}
		t.ByKey[r.Key] = r
	}

	p.OK = true
	p.Records = len(t.Rows)
	p.Keys = len(t.ByKey)
	p.Dupes = p.Records - p.Keys
	p.FileKeys = len(fileKeys)
	p.Anomalies = anomaliesOf(lines, t.Rows, fileKeys, results, delim)
	for _, a := range p.Anomalies {
		if a.Type == "swallowed" {
			p.Swallowed = a.Count
		}
		if a.Type == "ambiguous_split" {
			p.Ambiguity = a.Count
		}
	}
	p.Sample = sampleOf(t.Rows, 3)
	p.SampleAmbiguous = ambiguousSamples(results, cols, delim)
	t.Profile = p
	return t
}

func (c Columns) expected() []int {
	if c.Ctx != nil {
		return []int{c.Key, c.Text, *c.Ctx}
	}
	return []int{c.Key, c.Text}
}

// pickStrategy 先试标准 CSV；读不全时在逐行切分和首尾取值里挑。
//
// 首尾取值能把"台词里带逗号"救回来，但它会把行尾的空列也拼进正文
// （例如 `Chemlight,,` 变成 `Chemlight,`），所以只在拼接结果干净时才用它。
func pickStrategy(results []strategyResult, fileKeys map[string]bool, width int, delim, forced string) (strategyResult, string) {
	byName := map[string]strategyResult{}
	for _, r := range results {
		byName[r.name] = r
	}
	if forced != "" {
		if r, ok := byName[forced]; ok && r.err == nil {
			return r, "手动指定「" + r.label + "」"
		}
	}

	q := byName["quote"]
	if q.err == nil && !hasOverflow(q.rows, width) {
		return q, "结构正常，按标准 CSV 读取"
	}

	line := byName["line"]
	mid := byName["middle"]
	lineOK := line.err == nil && len(line.rows) > 0
	midOK := mid.err == nil && len(mid.rows) > 0

	if hasOverflow(q.rows, width) && midOK && middleDirty(mid.rows, delim) == 0 {
		if !lineOK || countSwallowed(mid.rows, fileKeys) <= countSwallowed(line.rows, fileKeys) {
			return mid, "台词里带分隔符，改用「首尾取值」"
		}
	}
	if lineOK {
		if q.err != nil {
			return line, "引号不闭合（" + q.err.Error() + "），改用「逐行切分」"
		}
		return line, "标准读取会丢内容，改用「逐行切分」"
	}
	if midOK {
		return mid, "改用「首尾取值」"
	}
	return q, "只有标准读取可用"
}

// middleDirty 数一下"拼接后正文末尾多了分隔符"的行数。
func middleDirty(rows []Row, delim string) int {
	n := 0
	for _, r := range rows {
		t := strings.TrimRight(r.Text, " ")
		if strings.HasSuffix(t, delim) || strings.HasPrefix(t, delim) {
			n++
		}
	}
	return n
}

func hasOverflow(rows []Row, width int) bool {
	for _, r := range rows {
		if len(r.Fields) > width {
			for _, f := range r.Fields[width:] {
				if strings.TrimSpace(f) != "" {
					return true
				}
			}
		}
	}
	return false
}

func countSwallowed(rows []Row, fileKeys map[string]bool) int {
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Key != "" {
			seen[r.Key] = true
		}
	}
	n := 0
	for k := range fileKeys {
		if !seen[k] {
			n++
		}
	}
	return n
}

func dupCount(rows []Row) int {
	seen := map[string]int{}
	for _, r := range rows {
		if r.Key != "" {
			seen[r.Key]++
		}
	}
	n := 0
	for _, c := range seen {
		if c > 1 {
			n++
		}
	}
	return n
}

// rawKeys 只看行首，不依赖引号解析，用来判断"表里到底有哪些 key"。
func rawKeys(lines []string, delim string, hasHeader bool) map[string]bool {
	out := map[string]bool{}
	skippedHeader := false
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if hasHeader && !skippedHeader {
			skippedHeader = true
			continue
		}
		head := strings.TrimSpace(strings.SplitN(ln, delim, 2)[0])
		head = strings.Trim(head, `"`)
		if head != "" && (strings.HasPrefix(head, "[") || keyLike.MatchString(head)) {
			out[head] = true
		}
	}
	return out
}

func anomaliesOf(lines []string, rows []Row, fileKeys map[string]bool, results []strategyResult, delim string) []Anomaly {
	var out []Anomaly

	var oddLines []int
	for i, ln := range lines {
		if strings.Count(ln, `"`)%2 == 1 {
			oddLines = append(oddLines, i+1)
		}
	}
	if len(oddLines) > 0 {
		out = append(out, Anomaly{
			Type: "unbalanced_quote", Label: "引号不闭合", Count: len(oddLines),
			Lines:  headInts(oddLines, 20),
			Detail: "这些行的引号数量是奇数，标准 CSV 读取会串行",
		})
	}

	var multiline int
	for _, r := range rows {
		if r.LineEnd > r.LineStart {
			multiline++
		}
	}
	if multiline > 0 {
		out = append(out, Anomaly{
			Type: "multiline", Label: "跨行记录", Count: multiline,
			Detail: "有记录占了多个物理行",
		})
	}

	dupes := duplicateKeys(rows)
	if len(dupes) > 0 {
		out = append(out, Anomaly{
			Type: "duplicate_key", Label: "重复 Key", Count: len(dupes),
			Keys: headStrings(dupes, 10), Detail: "同名 Key 出现多次，只取第一条",
		})
	}

	blank := 0
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			blank++
		}
	}
	if blank > 0 {
		out = append(out, Anomaly{
			Type: "blank_line", Label: "空行", Count: blank,
			Detail: "空白行，读取时跳过，写回时保留",
		})
	}

	widths := map[int]int{}
	for _, r := range rows {
		widths[len(r.Fields)]++
	}
	if len(widths) > 1 {
		out = append(out, Anomaly{
			Type: "column_variance", Label: "列数不一致", Detail: "各行列数不同",
		})
	}

	seen := map[string]bool{}
	for _, r := range rows {
		if r.Key != "" {
			seen[r.Key] = true
		}
	}
	var missing []string
	for k := range fileKeys {
		if !seen[k] {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		out = append(out, Anomaly{
			Type: "swallowed", Label: "有条目读不到", Count: len(missing),
			Keys: headStrings(missing, 15), Detail: "这些 Key 在表里有行，但当前读法拿不到",
		})
	}

	if n := len(ambiguousSamples(results, Columns{}, delim)); n > 0 {
		out = append(out, Anomaly{
			Type: "ambiguous_split", Label: "台词/备注边界不明确", Count: n,
			Detail: "第 2 列和第 3 列拼起来像完整一句，可在设置里换读法",
		})
	}
	return out
}

// ambiguousSamples 找出"按列读"和"首尾拼接"结果不同的行，最多两例。
func ambiguousSamples(results []strategyResult, cols Columns, delim string) []SampleRow {
	var q, m []Row
	for _, r := range results {
		switch r.name {
		case "quote":
			q = r.rows
		case "middle":
			m = r.rows
		}
	}
	if len(q) == 0 || len(m) == 0 {
		return nil
	}
	qm := map[string]Row{}
	for _, r := range q {
		qm[r.Key] = r
	}
	var out []SampleRow
	for _, r := range m {
		base, ok := qm[r.Key]
		if !ok || base.Ctx == "" {
			continue
		}
		joined := base.Text + delim + base.Ctx
		if strings.TrimSpace(r.Text) == strings.TrimSpace(joined) && r.Text != base.Text {
			out = append(out, SampleRow{Key: r.Key, AsColumn: base.Text, AsJoined: r.Text})
			if len(out) >= 2 {
				break
			}
		}
	}
	return out
}

func duplicateKeys(rows []Row) []string {
	seen := map[string]int{}
	for _, r := range rows {
		if r.Key != "" {
			seen[r.Key]++
		}
	}
	var out []string
	for k, c := range seen {
		if c > 1 {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func sampleOf(rows []Row, n int) []SampleRow {
	out := make([]SampleRow, 0, n)
	for _, r := range rows {
		if len(out) >= n {
			break
		}
		out = append(out, SampleRow{Key: r.Key, Text: r.Text, Ctx: r.Ctx})
	}
	return out
}

func bomName(b []byte) string {
	switch {
	case len(b) == 0:
		return ""
	case b[0] == 0xEF:
		return "utf-8"
	case b[0] == 0xFF:
		return "utf-16-le"
	default:
		return "utf-16-be"
	}
}

func labelOf(delim string) string {
	for _, d := range delimiters {
		if d.ch == delim {
			return d.label
		}
	}
	return delim
}

func headInts(v []int, n int) []int {
	if len(v) > n {
		return v[:n]
	}
	return v
}

func headStrings(v []string, n int) []string {
	if len(v) > n {
		return v[:n]
	}
	return v
}
