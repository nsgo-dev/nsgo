package android

import (
	"slices"
	"sort"
	"sync"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const maxWordBreakCacheEntries = 32

type wordBreakCacheEntry struct {
	segment string
	bounds  []int
}

// wordBreakCache memoizes recent BreakIterator boundary arrays by segment so
// repeated WordRange and NextWord queries across the same line or paragraph
// avoid redundant pipe round-trips.
type wordBreakCache struct {
	mu      sync.Mutex
	entries []wordBreakCacheEntry
}

func (c *wordBreakCache) get(segment string) ([]int, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, entry := range slices.Backward(c.entries) {
		if entry.segment == segment {
			if i != len(c.entries)-1 {
				copy(c.entries[i:], c.entries[i+1:])
				c.entries[len(c.entries)-1] = entry
			}
			return entry.bounds, true
		}
	}
	return nil, false
}

func (c *wordBreakCache) put(segment string, bounds []int) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.entries {
		if c.entries[i].segment == segment {
			c.entries[i].bounds = bounds
			return
		}
	}
	if len(c.entries) >= maxWordBreakCacheEntries {
		copy(c.entries, c.entries[1:])
		c.entries[len(c.entries)-1] = wordBreakCacheEntry{segment: segment, bounds: bounds}
		return
	}
	c.entries = append(c.entries, wordBreakCacheEntry{segment: segment, bounds: bounds})
}

func encodeWordBreakBody(w *writer, segment string) {
	w.str(segment)
}

func utf16CodeUnits(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// decodeWordBreakReply decodes a TEXT_WORD_BREAK reply into strictly increasing
// UTF-16 boundary offsets covering [0, wantUTF16Len].
func decodeWordBreakReply(data []byte, wantUTF16Len int) ([]int, bool) {
	if wantUTF16Len <= 0 || len(data) < 4 {
		return nil, false
	}
	r := reader{buf: data}
	count := int(r.u32())
	if count < 2 || count > wantUTF16Len+1 || len(r.buf) != count*4 {
		return nil, false
	}
	bounds := make([]int, count)
	for i := range count {
		b := int(int32(r.u32()))
		if i == 0 {
			if b != 0 {
				return nil, false
			}
		} else if b <= bounds[i-1] || b > wantUTF16Len {
			return nil, false
		}
		bounds[i] = b
	}
	if bounds[count-1] != wantUTF16Len {
		return nil, false
	}
	return bounds, true
}

func wordBoundariesTokenAt(bounds []int, localUTF16 int) (int, int, bool) {
	if len(bounds) < 2 || localUTF16 < 0 || localUTF16 >= bounds[len(bounds)-1] {
		return 0, 0, false
	}
	// Find the greatest index i with bounds[i] <= localUTF16.
	i := sort.SearchInts(bounds, localUTF16+1) - 1
	if i < 0 || i+1 >= len(bounds) {
		return 0, 0, false
	}
	return bounds[i], bounds[i+1], true
}

func wordBoundariesEach(bounds []int, yield func(start, end int) bool) bool {
	if len(bounds) < 2 {
		return false
	}
	for i := 0; i+1 < len(bounds); i++ {
		if !yield(bounds[i], bounds[i+1]) {
			break
		}
	}
	return true
}

type wordBreaker struct {
	cache *wordBreakCache
	fetch func(segment string) ([]byte, bool)
}

func (wb wordBreaker) boundaries(segment string) ([]int, bool) {
	if segment == "" || wb.fetch == nil {
		return nil, false
	}
	if cached, ok := wb.cache.get(segment); ok {
		return cached, true
	}
	raw, ok := wb.fetch(segment)
	if !ok {
		return nil, false
	}
	bounds, ok := decodeWordBreakReply(raw, utf16CodeUnits(segment))
	if !ok {
		return nil, false
	}
	wb.cache.put(segment, slices.Clone(bounds))
	return bounds, true
}

func (wb wordBreaker) WordRange(text string, offset int) (int, int) {
	return driver.WordRangeWith(text, offset, func(segment string, localUTF16 int) (int, int, bool) {
		bounds, ok := wb.boundaries(segment)
		if !ok {
			return 0, 0, false
		}
		return wordBoundariesTokenAt(bounds, localUTF16)
	})
}

func (wb wordBreaker) NextWord(text string, offset int, dir int) int {
	return driver.NextWordWith(text, offset, dir, func(segment string, yield func(start, end int) bool) bool {
		bounds, ok := wb.boundaries(segment)
		if !ok {
			return false
		}
		return wordBoundariesEach(bounds, yield)
	})
}
