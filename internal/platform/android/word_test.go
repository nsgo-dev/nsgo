package android

import (
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func encodeWordBreakReply(bounds []int) []byte {
	var w writer
	w.u32(uint32(len(bounds)))
	for _, b := range bounds {
		w.u32(uint32(b))
	}
	return w.buf
}

func sliceUTF16Units(s string, start, end int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[start:end]))
}

func TestDecodeWordBreakReplyValidation(t *testing.T) {
	valid := encodeWordBreakReply([]int{0, 2, 4, 7})
	got, ok := decodeWordBreakReply(valid, 7)
	if !ok || !slices.Equal(got, []int{0, 2, 4, 7}) {
		t.Fatalf("decodeWordBreakReply valid = (%v, %t), want ([0 2 4 7], true)", got, ok)
	}

	for _, tc := range []struct {
		name string
		data []byte
		want int
	}{
		{"empty_data", nil, 4},
		{"zero_utf16", encodeWordBreakReply([]int{0, 1}), 0},
		{"count_too_small", encodeWordBreakReply([]int{0}), 4},
		{"non_zero_start", encodeWordBreakReply([]int{1, 4}), 4},
		{"non_increasing", encodeWordBreakReply([]int{0, 2, 2, 4}), 4},
		{"wrong_end", encodeWordBreakReply([]int{0, 2, 3}), 4},
		{"past_end", encodeWordBreakReply([]int{0, 2, 5}), 4},
		{"trailing_bytes", append(encodeWordBreakReply([]int{0, 4}), 0x99), 4},
	} {
		if b, ok := decodeWordBreakReply(tc.data, tc.want); ok {
			t.Errorf("%s: unexpectedly accepted %v", tc.name, b)
		}
	}
}

func TestWordBreakerDictionaryCacheAndFallback(t *testing.T) {
	cjkReplies := map[string][]int{
		"我们明天去北京大学吃饭": {0, 2, 4, 5, 7, 9, 11},
		"東京都渋谷区":      {0, 3, 6},
		"调试NSGo输入框":   {0, 2, 6, 9},
		"https://git.demo.io/org/sample-tool": {
			0, 5, 6, 7, 8, 19, 20, 23, 24, 30, 31, 35,
		},
		"pi=3.14": {0, 2, 3, 7},
	}
	calls := map[string]int{}
	var cache wordBreakCache
	wb := wordBreaker{
		cache: &cache,
		fetch: func(segment string) ([]byte, bool) {
			calls[segment]++
			bounds, ok := cjkReplies[segment]
			if !ok {
				return nil, false
			}
			return encodeWordBreakReply(bounds), true
		},
	}

	// Chinese dictionary word boundaries.
	zh := "我们明天去北京大学吃饭"
	if s, e := wb.WordRange(zh, 0); sliceUTF16Units(zh, s, e) != "我们" {
		t.Errorf("WordRange(%q, 0) = %q, want 我们", zh, sliceUTF16Units(zh, s, e))
	}
	if s, e := wb.WordRange(zh, 5); sliceUTF16Units(zh, s, e) != "北京" {
		t.Errorf("WordRange(%q, 5) = %q, want 北京", zh, sliceUTF16Units(zh, s, e))
	}
	if got := wb.NextWord(zh, 0, 1); got != 2 {
		t.Errorf("NextWord(%q, 0, +1) = %d, want 2", zh, got)
	}
	if got := wb.NextWord(zh, 4, -1); got != 2 {
		t.Errorf("NextWord(%q, 4, -1) = %d, want 2", zh, got)
	}
	if calls[zh] != 1 {
		t.Errorf("segment %q fetched %d times, want 1 (cached)", zh, calls[zh])
	}

	// Japanese dictionary word boundaries.
	ja := "東京都渋谷区"
	if s, e := wb.WordRange(ja, 0); sliceUTF16Units(ja, s, e) != "東京都" {
		t.Errorf("WordRange(%q, 0) = %q, want 東京都", ja, sliceUTF16Units(ja, s, e))
	}
	if got := wb.NextWord(ja, 0, 1); got != 3 {
		t.Errorf("NextWord(%q, 0, +1) = %d, want 3", ja, got)
	}
	if got := wb.NextWord(ja, 6, -1); got != 3 {
		t.Errorf("NextWord(%q, 6, -1) = %d, want 3", ja, got)
	}

	// Mixed CJK + Latin and code/URL punctuation refinement.
	mixed := "调试NSGo输入框"
	if s, e := wb.WordRange(mixed, 3); sliceUTF16Units(mixed, s, e) != "NSGo" {
		t.Errorf("WordRange(%q, 3) = %q, want NSGo", mixed, sliceUTF16Units(mixed, s, e))
	}
	if s, e := wb.WordRange("https://git.demo.io/org/sample-tool", 12); sliceUTF16Units("https://git.demo.io/org/sample-tool", s, e) != "demo" {
		t.Errorf("URL domain word = %q, want demo", sliceUTF16Units("https://git.demo.io/org/sample-tool", s, e))
	}
	if s, e := wb.WordRange("pi=3.14", 4); sliceUTF16Units("pi=3.14", s, e) != "3.14" {
		t.Errorf("decimal word = %q, want 3.14", sliceUTF16Units("pi=3.14", s, e))
	}

	// Attachments and failed/missing fetches fall back cleanly to driver.WordRange / driver.NextWord.
	if s, e := wb.WordRange("hello \ufffc world", 6); s != 6 || e != 7 {
		t.Errorf("attachment WordRange = (%d, %d), want (6, 7)", s, e)
	}
	if s, e := wb.WordRange("don't stop", 2); sliceUTF16Units("don't stop", s, e) != "don't" {
		t.Errorf("fallback contraction = %q, want don't", sliceUTF16Units("don't stop", s, e))
	}
	if got := wb.NextWord("a😀b", 1, 1); got != driver.NextWord("a😀b", 1, 1) {
		t.Errorf("emoji NextWord = %d, want %d", got, driver.NextWord("a😀b", 1, 1))
	}
}

func TestWordBreakCacheEviction(t *testing.T) {
	var cache wordBreakCache
	for i := range maxWordBreakCacheEntries + 5 {
		seg := string(rune('a' + i))
		cache.put(seg, []int{0, 1})
	}
	if _, ok := cache.get("a"); ok {
		t.Fatal("oldest entry was not evicted past cache capacity")
	}
	last := string(rune('a' + maxWordBreakCacheEntries + 4))
	if got, ok := cache.get(last); !ok || !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("newest entry = (%v, %t), want ([0 1], true)", got, ok)
	}
}
