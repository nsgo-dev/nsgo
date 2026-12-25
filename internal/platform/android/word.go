//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

var (
	_ driver.WordBreaker = (*surface)(nil)
	_ driver.WordBreaker = (*overlay)(nil)
)

func (s *surface) fetchWordBoundaries(segment string) ([]byte, bool) {
	if s == nil || s.textRPC == nil || s.protocolFeatures.Load()&featWordBreak == 0 {
		return nil, false
	}
	return s.requestText(textWordBreak, func(w *writer) {
		encodeWordBreakBody(w, segment)
	})
}

func (s *surface) wordBreaker() wordBreaker {
	if s == nil {
		return wordBreaker{}
	}
	return wordBreaker{
		cache: &s.wordCache,
		fetch: s.fetchWordBoundaries,
	}
}

// WordRange implements driver.WordBreaker using Android's BreakIterator when
// the runtime negotiated featWordBreak, falling back to Unicode word
// boundaries otherwise.
func (s *surface) WordRange(text string, offset int) (int, int) {
	return s.wordBreaker().WordRange(text, offset)
}

// NextWord implements driver.WordBreaker using Android's BreakIterator when
// the runtime negotiated featWordBreak, falling back to Unicode word
// boundaries otherwise.
func (s *surface) NextWord(text string, offset int, dir int) int {
	return s.wordBreaker().NextWord(text, offset, dir)
}

// WordRange implements driver.WordBreaker for an overlay or client surface.
func (o *overlay) WordRange(text string, offset int) (int, int) {
	return o.s.WordRange(text, offset)
}

// NextWord implements driver.WordBreaker for an overlay or client surface.
func (o *overlay) NextWord(text string, offset int, dir int) int {
	return o.s.NextWord(text, offset, dir)
}
