package windows

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeGrownPrepared struct {
	text     string
	hasState bool
	released bool
}

type fakeGrownLayout struct {
	text     string
	width    driver.Points
	refs     int
	released bool
}

type fakeGrownHarness struct {
	cache         *grownCache[*fakeGrownPrepared, *fakeGrownLayout]
	now           time.Time
	fontGen       uint64
	prepareCalls  int
	preparedBytes int
	measureCalls  int
	layoutCalls   int
	livePrepared  int
	liveLayouts   int
}

func newFakeGrownHarness() *fakeGrownHarness {
	h := &fakeGrownHarness{now: time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)}
	h.cache = newGrownCache(grownOps[*fakeGrownPrepared, *fakeGrownLayout]{
		prepare: func(t *driver.AttributedText) *fakeGrownPrepared {
			h.prepareCalls++
			h.preparedBytes += len(t.Text)
			h.livePrepared++
			return &fakeGrownPrepared{text: t.Text}
		},
		releasePrep: func(p *fakeGrownPrepared) {
			if p != nil && !p.released {
				p.released = true
				h.livePrepared--
			}
		},
		hasNativeState: func(p *fakeGrownPrepared) bool {
			return p != nil && p.hasState
		},
		measurePiece: func(p *fakeGrownPrepared, maxWidth driver.Points) (grownPieceMeasure, bool) {
			h.measureCalls++
			p.hasState = true
			lines := float32(max(strings.Count(p.text, "\n"), 1))
			return grownPieceMeasure{height: lines * 20, left: 0, right: 120}, true
		},
		layoutPiece: func(p *fakeGrownPrepared, width driver.Points) (*fakeGrownLayout, float32, bool) {
			h.layoutCalls++
			p.hasState = false // mirrors DirectWrite stealing pt.layout on Layout
			h.liveLayouts++
			lines := float32(max(strings.Count(p.text, "\n"), 1))
			return &fakeGrownLayout{text: p.text, width: width, refs: 1}, lines * 20, true
		},
		retainLayout: func(l *fakeGrownLayout) {
			l.refs++
		},
		releaseLayout: func(l *fakeGrownLayout) {
			l.refs--
			if l.refs == 0 && !l.released {
				l.released = true
				h.liveLayouts--
			}
		},
		fontGen: func() uint64 { return h.fontGen },
		now:     func() time.Time { return h.now },
	})
	return h
}

func makeLongParagraphs(n int, sep string) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "paragraph %04d with enough characters to clear the 1024-unit threshold quickly", i)
		if i+1 < n {
			b.WriteString(sep)
		}
	}
	return b.String()
}

func TestGrownFirstSightRecordsWithoutSplittingAndStreamReusesPieces(t *testing.T) {
	h := newFakeGrownHarness()
	defer func() {
		h.cache.clear()
		if h.livePrepared != 0 || h.liveLayouts != 0 {
			t.Fatalf("leaked resources: prepared=%d layouts=%d", h.livePrepared, h.liveLayouts)
		}
	}()

	// First sight: records without splitting.
	base := &driver.AttributedText{Text: makeLongParagraphs(20, "\n")}
	if gp, ok := h.cache.prepare(base); ok || gp != nil {
		t.Fatal("first sight split static text")
	}
	if h.prepareCalls != 0 {
		t.Fatalf("first sight called prepare %d times, want 0", h.prepareCalls)
	}

	// Stream 40 more paragraphs one by one: each step should prepare only the
	// newly finished paragraph + tail, not the entire accumulated text.
	cur := base.Text
	for step := range 40 {
		cur += fmt.Sprintf("\nstreamed paragraph %04d tail token", step)
		at := &driver.AttributedText{Text: cur}
		gp, ok := h.cache.prepare(at)
		if !ok || gp == nil {
			t.Fatalf("step %d did not reuse grown cache", step)
		}
		_, _, _, _ = gp.measurePieces(400)
		laid, _ := gp.layoutPieces(400)
		for _, pc := range laid {
			h.cache.ops.releaseLayout(pc.layout)
		}
		gp.release()
	}

	// Total bytes prepared across all 40 streaming commits must be linear in
	// final text length (O(N)), nowhere near quadratic (40 * len(cur)/2).
	if h.preparedBytes > 4*len(cur) {
		t.Fatalf("preparedBytes = %d for final len %d (looks quadratic, want O(N))", h.preparedBytes, len(cur))
	}
	if h.measureCalls > 45 || h.layoutCalls > 45 {
		t.Fatalf("measureCalls=%d layoutCalls=%d across 40 streamed paragraphs, want ~41", h.measureCalls, h.layoutCalls)
	}
}

func TestGrownParagraphCutsAndIndentRule(t *testing.T) {
	// LF, CRLF (after LF only), U+2029, standalone CR (not before LF) are cuts.
	// Trailing CR at EOF, U+2028, VT (\v), FF (\f) are NOT cuts.
	s := "a\nb\r\nc\rd\u2029e\u2028f\vg\fh\r"
	wantCuts := map[int]bool{
		strings.Index(s, "b"): true, // after \n
		strings.Index(s, "c"): true, // after \r\n
		strings.Index(s, "d"): true, // after standalone \r
		strings.Index(s, "e"): true, // after U+2029
	}
	for pos := 0; pos <= len(s); pos++ {
		got := isParagraphCut(s, nil, false, pos)
		if got != wantCuts[pos] {
			t.Errorf("isParagraphCut(%d) = %v, want %v", pos, got, wantCuts[pos])
		}
	}

	// When indented, a cut where a span ends is disallowed.
	cutAt := strings.Index(s, "b")
	spans := []driver.TextSpan{{Start: 0, End: cutAt}}
	if isParagraphCut(s, spans, true, cutAt) {
		t.Fatal("indented text allowed cut at span end")
	}
	if !isParagraphCut(s, spans, false, cutAt) {
		t.Fatal("unindented text disallowed cut at span end")
	}
}

func TestGrownWidthChangeMergesChunks(t *testing.T) {
	h := newFakeGrownHarness()
	defer func() {
		h.cache.clear()
		if h.livePrepared != 0 || h.liveLayouts != 0 {
			t.Fatalf("leaked resources: prepared=%d layouts=%d", h.livePrepared, h.liveLayouts)
		}
	}()

	cur := makeLongParagraphs(20, "\n")
	h.cache.prepare(&driver.AttributedText{Text: cur})
	// Grow by 12 individual paragraphs so we accumulate multiple single-paragraph pieces.
	var lastGP *grownPrepared[*fakeGrownPrepared, *fakeGrownLayout]
	for i := range 12 {
		cur += fmt.Sprintf("\nnew line %03d", i)
		gp, ok := h.cache.prepare(&driver.AttributedText{Text: cur})
		if !ok {
			t.Fatalf("step %d missed cache", i)
		}
		_, _, _, _ = gp.measurePieces(400)
		laid, _ := gp.layoutPieces(400)
		for _, pc := range laid {
			h.cache.ops.releaseLayout(pc.layout)
		}
		if lastGP != nil {
			lastGP.release()
		}
		lastGP = gp
	}
	beforeCount := len(lastGP.entry.pieces)
	if beforeCount < 10 {
		t.Fatalf("pieces before width change = %d, want >= 10", beforeCount)
	}
	// Resize to a new width: idle stale pieces merge into a single chunk.
	_, _, _, _ = lastGP.measurePieces(280)
	afterCount := len(lastGP.entry.pieces)
	if afterCount >= beforeCount {
		t.Fatalf("width change did not merge pieces: %d -> %d", beforeCount, afterCount)
	}
	lastGP.release()
}

func TestGrownPrefixEditFontGenLRUAndIdleExpiry(t *testing.T) {
	h := newFakeGrownHarness()
	defer func() {
		h.cache.clear()
		if h.livePrepared != 0 || h.liveLayouts != 0 {
			t.Fatalf("leaked resources: prepared=%d layouts=%d", h.livePrepared, h.liveLayouts)
		}
	}()

	// Prefix edit / shrink drops affected pieces instead of reusing them.
	p1 := makeLongParagraphs(20, "\n")
	h.cache.prepare(&driver.AttributedText{Text: p1})
	p2 := p1 + "\nmore text here"
	gp, ok := h.cache.prepare(&driver.AttributedText{Text: p2})
	if !ok {
		t.Fatal("expected grown hit")
	}
	gp.release()

	edited := "CHANGED" + p2[7:] + "\neven more"
	if gp2, ok := h.cache.prepare(&driver.AttributedText{Text: edited}); ok || gp2 != nil {
		t.Fatal("prefix edit reused stale grown entry")
	}

	// Font generation change invalidates prior entries.
	p3 := makeLongParagraphs(20, "\n")
	h.cache.prepare(&driver.AttributedText{Text: p3})
	h.fontGen++
	if gp3, ok := h.cache.prepare(&driver.AttributedText{Text: p3 + "\nnext"}); ok || gp3 != nil {
		t.Fatal("font generation change reused stale grown entry")
	}

	// Recent LRU limit is capped at grownRecentLimit (4).
	for i := range 8 {
		txt := fmt.Sprintf("doc-%d-%s", i, makeLongParagraphs(20, "\n"))
		h.cache.prepare(&driver.AttributedText{Text: txt})
	}
	if got := h.cache.recentLen(); got != grownRecentLimit {
		t.Fatalf("recentLen = %d, want %d", got, grownRecentLimit)
	}

	// Idle TTL drops expired entries.
	h.now = h.now.Add(grownIdleTTL + time.Second)
	h.cache.sweep(h.now)
	if got := h.cache.recentLen(); got != 0 {
		t.Fatalf("recentLen after idle TTL = %d, want 0", got)
	}
}
