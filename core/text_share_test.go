package core

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func newHostWithEngine(t *testing.T, size Size, eng driver.TextEngine, app func(cx *Scope) Node) *host {
	t.Helper()
	h := &host{t: t, clock: NewManualClock(time.Unix(0, 0))}
	h.root = testRoot(RootOptions{
		Post: func(fn func()) {
			h.mu.Lock()
			h.posts = append(h.posts, fn)
			h.mu.Unlock()
		},
		Clock:        h.clock,
		Report:       func(err error) { h.errs = append(h.errs, err) },
		RequestFrame: func() { h.frameWanted = true },
	})
	h.tree = NewTree(h.root, eng)
	h.tree.Resize(size, Geometry{})
	if app != nil {
		h.tree.Mount(app)
	}
	return h
}

// trackedTextEngine wraps ApproxTextEngine while counting every Prepare,
// PrepareBatch, Layout, and live (unreleased) PreparedText and TextLayout.
type trackedTextEngine struct {
	base           ApproxTextEngine
	colorAtDraw    bool
	prepares       atomic.Int64
	batchCalls     atomic.Int64
	batchItems     atomic.Int64
	layouts        atomic.Int64
	livePrepared   atomic.Int64
	liveLayouts    atomic.Int64
	nextPrepareErr bool
}

func (e *trackedTextEngine) DrawsColorsFromText() bool { return e.colorAtDraw }

func (e *trackedTextEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	e.prepares.Add(1)
	e.livePrepared.Add(1)
	return &trackedPrepared{e: e, inner: e.base.Prepare(t)}
}

func (e *trackedTextEngine) PrepareBatch(texts []*driver.AttributedText) []driver.PreparedText {
	e.batchCalls.Add(1)
	e.batchItems.Add(int64(len(texts)))
	out := make([]driver.PreparedText, len(texts))
	for i, t := range texts {
		e.livePrepared.Add(1)
		out[i] = &trackedPrepared{e: e, inner: e.base.Prepare(t)}
	}
	return out
}

type trackedPrepared struct {
	e        *trackedTextEngine
	inner    driver.PreparedText
	released atomic.Bool
}

func (p *trackedPrepared) Measure(maxWidth Points) Size { return p.inner.Measure(maxWidth) }

func (p *trackedPrepared) Layout(size Size) driver.TextLayout {
	p.e.layouts.Add(1)
	p.e.liveLayouts.Add(1)
	return &trackedLayout{e: p.e, inner: p.inner.Layout(size)}
}

func (p *trackedPrepared) Release() {
	if p.released.CompareAndSwap(false, true) {
		p.inner.Release()
		p.e.livePrepared.Add(-1)
	}
}

type trackedLayout struct {
	e         *trackedTextEngine
	inner     driver.TextLayout
	extraRefs atomic.Int32
	freed     atomic.Bool
}

func (l *trackedLayout) Retain() { l.extraRefs.Add(1) }

func (l *trackedLayout) Release() {
	if l.extraRefs.Add(-1) >= 0 {
		return
	}
	if l.freed.CompareAndSwap(false, true) {
		l.inner.Release()
		l.e.liveLayouts.Add(-1)
	}
}

func (l *trackedLayout) TextLines() []driver.TextLine {
	if ll, ok := l.inner.(LineLayout); ok {
		return ll.TextLines()
	}
	return nil
}

// trackedPlainEngine omits TextPreparer to exercise single-prepare sharing.
type trackedPlainEngine struct {
	e *trackedTextEngine
}

func (e trackedPlainEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	return e.e.Prepare(t)
}

func (e trackedPlainEngine) DrawsColorsFromText() bool {
	return e.e.colorAtDraw
}

// drainBatchLayouts mirrors a platform backend replacing and releasing
// mounted ItemText layouts as batches land.
type mountedLayouts struct {
	byID map[driver.NodeID]driver.TextLayout
}

func (m *mountedLayouts) apply(b *driver.MountBatch) {
	if b == nil {
		return
	}
	if m.byID == nil {
		m.byID = map[driver.NodeID]driver.TextLayout{}
	}
	for _, it := range b.Items {
		switch it.Kind {
		case driver.ItemText:
			if old := m.byID[it.ID]; old != nil {
				old.Release()
			}
			m.byID[it.ID] = it.Text.Layout
		case driver.ItemDelete:
			if old := m.byID[it.ID]; old != nil {
				old.Release()
				delete(m.byID, it.ID)
			}
		}
	}
}

func (m *mountedLayouts) releaseAll() {
	for id, l := range m.byID {
		if l != nil {
			l.Release()
		}
		delete(m.byID, id)
	}
}

func TestEqualTextsSharePreparedInCommitAndClearAfterCommit(t *testing.T) {
	eng := &trackedTextEngine{colorAtDraw: true}
	var mounted mountedLayouts
	var round *Signal[int]

	h := newHostWithEngine(t, Size{Width: 400, Height: 600}, trackedPlainEngine{eng}, func(cx *Scope) Node {
		round = NewSignal(cx, 0)
		kids := make([]Node, 100)
		for i := range kids {
			// Different foreground colors and distinct box widths force each
			// node to need PreparedText while sharing the single prepared state
			// within the commit.
			col := RGB(0x111111)
			if i%2 == 1 {
				col = RGB(0xCC2222)
			}
			kids[i] = Text{
				Style:       Style{Color: col, Width: Pt(Points(100 + i))},
				ContentFunc: func() string { return fmt.Sprintf("same-row-%d", round.Get()) },
			}
		}
		return View{Children: kids}
	})

	mounted.apply(h.commit())
	if got := eng.prepares.Load(); got != 1 {
		t.Fatalf("100 equal texts (2 colors) called Prepare %d times, want 1", got)
	}
	if got := h.tree.WorkCounts().TextPreparedHits; got < 99 {
		t.Fatalf("TextPreparedHits = %d, want >= 99", got)
	}

	// Next commit with a new label prepares fresh (SharedPrepared cleared at commit end).
	round.Set(1)
	mounted.apply(h.commit())
	if got := eng.prepares.Load(); got != 2 {
		t.Fatalf("second commit Prepare count = %d, want 2", got)
	}

	mounted.releaseAll()
	h.root.Dispose()
	if live := eng.livePrepared.Load(); live != 0 {
		t.Fatalf("leaked %d PreparedText(s) after disposal", live)
	}
	if live := eng.liveLayouts.Load(); live != 0 {
		t.Fatalf("leaked %d TextLayout(s) after disposal", live)
	}
}

func TestTextPreparerDeduplicatesBatch(t *testing.T) {
	eng := &trackedTextEngine{colorAtDraw: true}
	var mounted mountedLayouts
	var round *Signal[int]

	h := newHostWithEngine(t, Size{Width: 400, Height: 600}, eng, func(cx *Scope) Node {
		round = NewSignal(cx, 0)
		kids := make([]Node, 24)
		for i := range kids {
			labelIdx := i % 3
			kids[i] = Text{
				ContentFunc: func() string { return fmt.Sprintf("r%d-label-%d", round.Get(), labelIdx) },
			}
		}
		return View{Children: kids}
	})

	mounted.apply(h.commit())
	if calls, items := eng.batchCalls.Load(), eng.batchItems.Load(); calls != 1 || items != 3 {
		t.Fatalf("24 texts of 3 labels: PrepareBatch calls=%d items=%d, want 1 call with 3 items", calls, items)
	}
	if got := eng.prepares.Load(); got != 0 {
		t.Fatalf("single Prepare calls = %d, want 0", got)
	}

	// Next commit with 3 fresh labels uses another deduplicated PrepareBatch of 3.
	round.Set(1)
	mounted.apply(h.commit())
	if calls, items := eng.batchCalls.Load(), eng.batchItems.Load(); calls != 2 || items != 6 {
		t.Fatalf("after second commit: PrepareBatch calls=%d items=%d, want 2 calls, 6 items", calls, items)
	}

	mounted.releaseAll()
	h.root.Dispose()
	if eng.livePrepared.Load() != 0 || eng.liveLayouts.Load() != 0 {
		t.Fatalf("leaks after disposal: prepared=%d layouts=%d", eng.livePrepared.Load(), eng.liveLayouts.Load())
	}
}

func TestEqualTextsKeepFinalLayoutAcrossCommits(t *testing.T) {
	eng := &trackedTextEngine{colorAtDraw: true}
	var mounted mountedLayouts
	var (
		order  *Signal[int]
		ticker *Signal[int]
		deco   *Signal[TextDecoration]
	)
	var lineCallbacks int

	h := newHostWithEngine(t, Size{Width: 400, Height: 400}, eng, func(cx *Scope) Node {
		order = NewSignal(cx, 0)
		ticker = NewSignal(cx, 0)
		deco = NewSignal(cx, TextDecorationNone)
		return View{
			Children: []Node{
				Text{
					Style: Style{Width: Pt(120)},
					ContentFunc: func() string {
						if order.Get()%2 == 0 {
							return "Alpha"
						}
						return "Beta"
					},
					OnTextLayout: func(lines []TextLine) {
						if len(lines) > 0 {
							lineCallbacks++
						}
					},
				},
				Text{
					Style: Style{Width: Pt(120)},
					ContentFunc: func() string {
						if order.Get()%2 == 0 {
							return "Beta"
						}
						return "Alpha"
					},
				},
				Text{
					StyleFunc: func() Style {
						return Style{Width: Pt(120), TextDecoration: deco.Get()}
					},
					Content: "Alpha",
				},
				Text{
					Style:       Style{Width: Pt(120)},
					ContentFunc: func() string { return fmt.Sprintf("tick-%d", ticker.Get()) },
				},
			},
		}
	})

	mounted.apply(h.commit())
	if lineCallbacks != 1 {
		t.Fatalf("initial OnTextLayout callbacks = %d, want 1", lineCallbacks)
	}

	// Evict MeasureCache/Laid cache by ticking another text many times, then
	// swap Alpha <-> Beta across rows: outgoing layouts are returned to the
	// cache so the swap does ZERO prepares and ZERO layouts!
	for i := 1; i <= 1100; i++ {
		ticker.Set(i)
		mounted.apply(h.commit())
	}
	prepBefore := eng.prepares.Load()
	batchBefore := eng.batchItems.Load()
	layoutsBefore := eng.layouts.Load()
	sharedBefore := h.tree.WorkCounts().TextLayoutShared
	callbacksBefore := lineCallbacks

	order.Set(1)
	mounted.apply(h.commit())
	if eng.prepares.Load() != prepBefore || eng.batchItems.Load() != batchBefore {
		t.Fatalf("row swap prepared again: prepares %d->%d, batchItems %d->%d",
			prepBefore, eng.prepares.Load(), batchBefore, eng.batchItems.Load())
	}
	if eng.layouts.Load() != layoutsBefore {
		t.Fatalf("row swap laid out again: layouts %d->%d", layoutsBefore, eng.layouts.Load())
	}
	if got := h.tree.WorkCounts().TextLayoutShared; got < sharedBefore+2 {
		t.Fatalf("TextLayoutShared = %d -> %d, want at least +2", sharedBefore, got)
	}
	if lineCallbacks != callbacksBefore+1 {
		t.Fatalf("OnTextLayout not invoked on shared layout: %d -> %d", callbacksBefore, lineCallbacks)
	}

	// Changing decoration on "Alpha" must NOT reuse the undecorated layout.
	layoutsBefore = eng.layouts.Load()
	deco.Set(TextDecorationUnderline)
	mounted.apply(h.commit())
	if eng.layouts.Load() <= layoutsBefore {
		t.Fatal("decoration change reused undecorated layout")
	}

	// Changing pixel ratio or FontsChanged must clear the laid cache and lay out fresh.
	layoutsBefore = eng.layouts.Load()
	h.tree.SetEnvironment(Environment{PixelRatio: 2})
	order.Set(2)
	mounted.apply(h.commit())
	if eng.layouts.Load() <= layoutsBefore {
		t.Fatal("SetPixelRatio reused stale layout")
	}

	layoutsBefore = eng.layouts.Load()
	h.tree.FontsChanged()
	order.Set(3)
	mounted.apply(h.commit())
	if eng.layouts.Load() <= layoutsBefore {
		t.Fatal("FontsChanged reused stale layout")
	}

	mounted.releaseAll()
	h.root.Dispose()
	if eng.livePrepared.Load() != 0 || eng.liveLayouts.Load() != 0 {
		t.Fatalf("leaks after disposal: prepared=%d layouts=%d", eng.livePrepared.Load(), eng.liveLayouts.Load())
	}
}
