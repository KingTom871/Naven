// Package audio 扫描语音目录、解析族名，并缓存索引。
//
// 族（family）的规则：文件名去掉扩展名后，去掉尾部的 `_数字`，剩下的是族名；
// 开头的 `[XXX]` 是标签（CALL / RESPONSE / 其他）。例如
//
//	[CALL]ArrestingCivilian_3.ogg -> tag=CALL, family=ArrestingCivilian, idx=3
//	PortContainer_0.ogg           -> tag=NONE, family=PortContainer,      idx=0
//	[CALL]EnvRigS_2.ogg           -> family=EnvRigS（与 EnvRig 是两个族）
package audio

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Slot 是一个音频文件。
type Slot struct {
	Key      string  `json:"key"`
	File     string  `json:"file"`
	Tag      string  `json:"tag"`
	Family   string  `json:"family"`
	Idx      *int    `json:"idx"`
	Bytes    int64   `json:"bytes"`
	Seconds  float64 `json:"seconds"`
	Channels int     `json:"channels"`
	Rate     int     `json:"rate"`
	Mtime    int64   `json:"mtime"`
}

// Family 是一组同族变体。
type Family struct {
	Tag    string `json:"tag"`
	Family string `json:"family"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Done   int    `json:"done"`
	Slots  []Slot `json:"slots"`
}

var idxRe = regexp.MustCompile(`^(.*)_(\d+)$`)

// SplitKey 拆出标签、族名、序号。
func SplitKey(key string) (tag, family string, idx *int) {
	tag = "NONE"
	rest := key
	if strings.HasPrefix(key, "[") {
		if i := strings.IndexByte(key, ']'); i > 0 {
			t := strings.ToUpper(strings.TrimSpace(key[1:i]))
			switch t {
			case "CALL", "RESPONSE":
				tag = t
			}
			rest = key[i+1:]
		}
	}
	if m := idxRe.FindStringSubmatch(rest); m != nil {
		if n, err := strconv.Atoi(m[2]); err == nil {
			family = m[1]
			idx = &n
			return
		}
	}
	return tag, rest, nil
}

func tagOrder(tag string) int {
	switch tag {
	case "CALL":
		return 0
	case "RESPONSE":
		return 1
	default:
		return 2
	}
}

// Index 是一个库的完整音频索引。
type Index struct {
	Sig     string `json:"sig"`
	LibID   string `json:"libId"`
	Source  string `json:"source"`
	Slots   []Slot `json:"slots"`
}

// Build 扫描目录并生成索引（并行读元数据）。
func Build(dir, libID string) (*Index, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(e.Name()), ".ogg") {
			names = append(names, e.Name())
		}
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})

	slots := make([]Slot, len(names))
	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	ch := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				name := names[i]
				full := filepath.Join(dir, name)
				key := strings.TrimSuffix(name, filepath.Ext(name))
				tag, family, idx := SplitKey(key)
				var size int64
				var mtime int64
				if st, err := os.Stat(full); err == nil {
					size = st.Size()
					mtime = st.ModTime().Unix()
				}
				meta := ReadMeta(full)
				slots[i] = Slot{
					Key: key, File: name, Tag: tag, Family: family, Idx: idx,
					Bytes: size, Seconds: round3(meta.Seconds),
					Channels: meta.Channels, Rate: meta.Rate, Mtime: mtime,
				}
			}
		}()
	}
	for i := range names {
		ch <- i
	}
	close(ch)
	wg.Wait()

	return &Index{Sig: Signature(dir), LibID: libID, Source: filepath.Base(dir), Slots: slots}, nil
}

// Signature 只统计文件数量/总大小/最新修改时间，用来判断缓存是否失效。
func Signature(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "err"
	}
	var count int
	var total, latest int64
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".ogg") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		count++
		total += info.Size()
		if t := info.ModTime().Unix(); t > latest {
			latest = t
		}
	}
	return fmt.Sprintf("v1|ogg:%d:%d:%d", count, total, latest)
}

// Families 按 标签 -> 族名 -> 序号 归组。
func (ix *Index) Families() []Family {
	byKey := map[[2]string]*Family{}
	for _, s := range ix.Slots {
		k := [2]string{s.Tag, s.Family}
		f, ok := byKey[k]
		if !ok {
			f = &Family{Tag: s.Tag, Family: s.Family, Label: s.Family}
			byKey[k] = f
		}
		f.Slots = append(f.Slots, s)
	}
	out := make([]Family, 0, len(byKey))
	for _, f := range byKey {
		sort.SliceStable(f.Slots, func(i, j int) bool {
			a, b := f.Slots[i].Idx, f.Slots[j].Idx
			switch {
			case a == nil && b == nil:
				return f.Slots[i].Key < f.Slots[j].Key
			case a == nil:
				return false
			case b == nil:
				return true
			default:
				return *a < *b
			}
		})
		f.Count = len(f.Slots)
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool {
		if oi, oj := tagOrder(out[i].Tag), tagOrder(out[j].Tag); oi != oj {
			return oi < oj
		}
		return strings.ToLower(out[i].Family) < strings.ToLower(out[j].Family)
	})
	return out
}

// Cached 读缓存；sig 不一致则返回 nil。
func Cached(path, sig string) *Index {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var ix Index
	if err := json.Unmarshal(raw, &ix); err != nil || ix.Sig != sig {
		return nil
	}
	return &ix
}

// Store 写缓存（失败不影响主流程）。
func (ix *Index) Store(path string) {
	raw, err := json.Marshal(ix)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, raw, 0o644)
}

func round3(v float64) float64 {
	return float64(int64(v*1000+0.5)) / 1000
}
