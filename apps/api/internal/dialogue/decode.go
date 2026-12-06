package dialogue

import (
	"bytes"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// 文本解码结果。
type Text struct {
	Body string // 去掉 BOM 之后的正文
	Enc  string // utf-8 / utf-8-bom / gbk / utf-16-le / utf-16-be
	BOM  []byte // 原样保留，写回时要放回去
	EOL  string // 主要换行符
	EOLStyle string
}

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// Decode 猜测编码并转成 UTF-8 字符串。顺序：BOM -> 严格 UTF-8 -> GBK。
func Decode(raw []byte) (Text, error) {
	t := Text{EOL: "\r\n", EOLStyle: "CRLF"}

	switch {
	case bytes.HasPrefix(raw, bomUTF8):
		t.Enc, t.BOM = "utf-8-bom", bomUTF8
		t.Body = string(raw[len(bomUTF8):])
	case bytes.HasPrefix(raw, bomUTF16LE):
		t.Enc, t.BOM = "utf-16-le", bomUTF16LE
		t.Body = decodeUTF16(raw[2:], false)
	case bytes.HasPrefix(raw, bomUTF16BE):
		t.Enc, t.BOM = "utf-16-be", bomUTF16BE
		t.Body = decodeUTF16(raw[2:], true)
	case utf8.Valid(raw):
		t.Enc, t.Body = "utf-8", string(raw)
	default:
		dec, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw)
		if err != nil {
			// 退而求其次：按 ISO-8859-1 硬转，至少不丢字节
			runes := make([]rune, len(raw))
			for i, b := range raw {
				runes[i] = rune(b)
			}
			t.Enc, t.Body = "latin-1", string(runes)
		} else {
			t.Enc, t.Body = "gbk", string(dec)
		}
	}

	crlf := bytes.Count([]byte(t.Body), []byte("\r\n"))
	lf := bytes.Count([]byte(t.Body), []byte("\n")) - crlf
	switch {
	case crlf > 0 && lf == 0:
		t.EOL, t.EOLStyle = "\r\n", "CRLF"
	case lf > 0 && crlf == 0:
		t.EOL, t.EOLStyle = "\n", "LF"
	case crlf == 0 && lf == 0:
		t.EOLStyle = "单行"
	default:
		t.EOLStyle = "混合"
	}
	return t, nil
}

// Encode 用原来的编码写回（BOM 也一并加回）。
func (t Text) Encode(body string) []byte {
	var out []byte
	switch t.Enc {
	case "utf-16-le":
		out = encodeUTF16(body, false)
	case "utf-16-be":
		out = encodeUTF16(body, true)
	case "gbk":
		if enc, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(body)); err == nil {
			out = enc
		} else {
			out = []byte(body)
		}
	default:
		out = []byte(body)
	}
	return append(append([]byte{}, t.BOM...), out...)
}

func decodeUTF16(b []byte, bigEndian bool) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		if bigEndian {
			u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
		} else {
			u = append(u, uint16(b[i+1])<<8|uint16(b[i]))
		}
	}
	return string(utf16.Decode(u))
}

func encodeUTF16(s string, bigEndian bool) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 0, len(u)*2)
	for _, v := range u {
		if bigEndian {
			out = append(out, byte(v>>8), byte(v))
		} else {
			out = append(out, byte(v), byte(v>>8))
		}
	}
	return out
}
