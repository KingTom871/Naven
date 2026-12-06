package audio

import (
	"encoding/binary"
	"io"
	"os"
)

// Meta 是从 Ogg 容器里读出来的最小信息（不解码音频）。
type Meta struct {
	Channels int     `json:"channels"`
	Rate     int     `json:"rate"`
	Samples  int64   `json:"samples"`
	Seconds  float64 `json:"seconds"`
}

// ReadMeta 只读文件头 64 字节和尾部 64KB：
// 头页给声道/采样率，末页的 granulepos 就是总样本数（Vorbis 的时长口径）。
func ReadMeta(path string) Meta {
	var m Meta
	f, err := os.Open(path)
	if err != nil {
		return m
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil || st.Size() < 64 {
		return m
	}

	head := make([]byte, 64)
	if _, err := io.ReadFull(f, head); err != nil {
		return m
	}
	// 页头 27 字节 + 段表 1 字节 = 识别头从 28 开始；要求 0x01 'vorbis'
	if string(head[0:4]) != "OggS" || head[28] != 0x01 || string(head[29:35]) != "vorbis" {
		return m
	}
	m.Channels = int(head[39])
	m.Rate = int(int32(binary.LittleEndian.Uint32(head[40:44])))

	back := int64(64 << 10)
	if st.Size() < back {
		back = st.Size()
	}
	tail := make([]byte, back)
	if _, err := f.ReadAt(tail, st.Size()-back); err != nil {
		return m
	}
	// 从后往前找最后一个 OggS 的 granulepos
	for i := len(tail) - 27; i >= 0; i-- {
		if tail[i] == 'O' && tail[i+1] == 'g' && tail[i+2] == 'g' && tail[i+3] == 'S' {
			g := int64(binary.LittleEndian.Uint64(tail[i+6 : i+14]))
			if g >= 0 {
				m.Samples = g
				if m.Rate > 0 {
					m.Seconds = float64(g) / float64(m.Rate)
				}
				return m
			}
		}
	}
	return m
}
