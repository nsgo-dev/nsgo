//go:build js && wasm

package web

import (
	"sync"
	"syscall/js"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var _ driver.WordBreaker = (*surface)(nil)

var (
	wordSegmenterOnce sync.Once
	wordSegmenterVal  js.Value
)

func wordSegmenter() js.Value {
	wordSegmenterOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(js.Error); !ok {
					panic(r)
				}
				wordSegmenterVal = js.Undefined()
			}
		}()
		intl := js.Global().Get("Intl")
		if !intl.Truthy() {
			return
		}
		ctor := intl.Get("Segmenter")
		if ctor.Type() != js.TypeFunction {
			return
		}
		opts := js.Global().Get("Object").New()
		opts.Set("granularity", "word")
		wordSegmenterVal = ctor.New(js.Undefined(), opts)
	})
	return wordSegmenterVal
}

func wordUTF16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// WordRange returns the UTF-16 word range at offset in text using the
// browser's Intl.Segmenter, preserving hard boundaries on line breaks and
// inline attachments and splitting '.' and ':' outside digit pairs.
func WordRange(text string, offset int) (int, int) {
	return driver.WordRangeWith(text, offset, intlTokenAt)
}

// NextWord returns the UTF-16 offset of the next word boundary from offset in
// direction dir (< 0 backward, > 0 forward) using Intl.Segmenter.
func NextWord(text string, offset int, dir int) int {
	return driver.NextWordWith(text, offset, dir, intlEachToken)
}

// WordRange implements driver.WordBreaker.
func (*surface) WordRange(text string, offset int) (int, int) {
	return WordRange(text, offset)
}

// NextWord implements driver.WordBreaker.
func (*surface) NextWord(text string, offset int, dir int) int {
	return NextWord(text, offset, dir)
}

func intlTokenAt(segment string, localUTF16 int) (start, end int, ok bool) {
	seg := wordSegmenter()
	if !seg.Truthy() || segment == "" || localUTF16 < 0 {
		return 0, 0, false
	}
	defer func() {
		if r := recover(); r != nil {
			if _, isJS := r.(js.Error); !isJS {
				panic(r)
			}
			start, end, ok = 0, 0, false
		}
	}()
	hit := seg.Call("segment", segment).Call("containing", localUTF16)
	if !hit.Truthy() {
		return 0, 0, false
	}
	idx := hit.Get("index").Int()
	part := hit.Get("segment").String()
	partLen := wordUTF16Len(part)
	if partLen <= 0 {
		return 0, 0, false
	}
	return idx, idx + partLen, true
}

func intlEachToken(segment string, yield func(start, end int) bool) (seen bool) {
	seg := wordSegmenter()
	if !seg.Truthy() || segment == "" {
		return false
	}
	defer func() {
		if r := recover(); r != nil {
			if _, isJS := r.(js.Error); !isJS {
				panic(r)
			}
			seen = false
		}
	}()
	arr := js.Global().Get("Array").Call("from", seg.Call("segment", segment))
	n := arr.Length()
	if n == 0 {
		return false
	}
	for i := range n {
		item := arr.Index(i)
		start := item.Get("index").Int()
		partLen := wordUTF16Len(item.Get("segment").String())
		if partLen <= 0 {
			continue
		}
		seen = true
		if !yield(start, start+partLen) {
			break
		}
	}
	return seen
}
