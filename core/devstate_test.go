package core

import (
	goruntime "runtime"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// devHost is a host under DevTools, its surfaces unregistered when the test ends.
func devHost(t *testing.T, app func(cx *Scope) Node) *host {
	t.Helper()
	devtools.Enabled = true
	t.Cleanup(func() {
		devtools.Enabled = false
		for _, s := range devtools.Surfaces() {
			devtools.Unregister(s)
		}
	})
	return newHost(t, Size{Width: 200, Height: 200}, app)
}

// What DevTools recorded of a list's rows and a branch goes with them, however long the list or the Show that made them stays.
func TestDevToolsForgetRowsAndBranchesThatGo(t *testing.T) {
	var items *Signal[[]int]
	var shown *Signal[bool]
	h := devHost(t, func(cx *Scope) Node {
		items = NewSignalFunc[[]int](cx, nil, nil)
		shown = NewSignal(cx, false)
		return Group{
			Each(items.Get, func(i int) int { return i }, func(cx *Scope, item func() int, _ func() int) Node {
				return Text{ContentFunc: func() string { return strconv.Itoa(item()) }}
			}),
			Show{When: shown.Get, Then: func(cx *Scope) Node {
				NewSignal(cx, "branch")
				return View{}
			}},
		}
	})
	h.commit()
	d := h.root.rt.dev
	values, owners := len(d.byID), len(d.values)
	items.Set([]int{1, 2, 3})
	h.commit()
	if got := len(d.byID); got != values+6 {
		t.Fatalf("3 rows recorded %d signals, want 6, an item and an index each", got-values)
	}
	items.Set([]int{2})
	h.commit()
	items.Set(nil)
	h.commit()
	for range 3 {
		shown.Set(true)
		h.commit()
		shown.Set(false)
		h.commit()
	}
	if len(d.byID) != values || len(d.values) != owners {
		t.Fatalf("DevTools hold %d signals of %d owners after the rows and branches went, want %d of %d", len(d.byID), len(d.values), values, owners)
	}
}

// A signal its code dropped, as a collection's deleted item, leaves DevTools' state, though its owner stays.
func TestDevToolsDropSignalsNothingHolds(t *testing.T) {
	var app *Scope
	h := devHost(t, func(cx *Scope) Node {
		app = cx
		return View{}
	})
	h.commit()
	d := h.root.rt.dev
	listed := func() []string {
		var out []string
		var walk func(o devtools.Owner)
		walk = func(o devtools.Owner) {
			for _, v := range o.Values {
				out = append(out, v.Text)
			}
			for _, c := range o.Children {
				walk(c)
			}
		}
		walk((&devSurface{h.tree}).Owners())
		return out
	}
	before, values := len(listed()), len(d.byID)
	kept := NewSignal(app, -1)
	for i := range 10 {
		NewSignal(app, i)
	}
	goruntime.GC()
	after := listed()
	if len(after) != before+1 || after[len(after)-1] != "-1" || len(d.byID) != values+1 {
		t.Fatalf("DevTools list %v and hold %d signals more, want only the one kept more", after, len(d.byID)-values)
	}
	goruntime.KeepAlive(kept)
}

// Under nsgo dev -devtools without -highlight, the overlay turns outlines off before the first commit's are drawn: the first screen does not flash.
func TestDevToolsHighlightsOffFromTheFirstCommit(t *testing.T) {
	h := devHost(t, func(cx *Scope) Node {
		cx.Post(func() {
			for _, s := range devtools.Surfaces() {
				s.Highlight(false)
			}
		})
		return Group{View{Style: Style{Width: Pt(50), Height: Pt(50)}}, UpdateHighlights{}}
	})
	h.commit()
	h.drain()
	if n := len(h.tree.highlights.boxes.GetUntracked()); n != 0 {
		t.Fatalf("the first commit outlined %d views with outlines off", n)
	}
}

// Multiple embedded engines (separate roots) share local surface ID 0, so commit records carry each root's graph ID alongside the local surface ID and preserve distinction after a graph closes and another opens.
func TestDevToolsCommitRecordsPreserveGraphIdentity(t *testing.T) {
	prevEnabled := devtools.Enabled
	devtools.Enabled = true
	t.Cleanup(func() {
		devtools.Enabled = prevEnabled
		for _, s := range devtools.Surfaces() {
			devtools.Unregister(s)
		}
	})

	var records []devtools.CommitRecord
	remove := devtools.AddCommitListener(func(rec devtools.CommitRecord) {
		records = append(records, rec)
	})
	t.Cleanup(remove)

	newEmbedded := func() (*Scope, *Tree) {
		r := NewRoot(RootOptions{})
		tr := NewTree(r, ApproxTextEngine{})
		tr.Resize(Size{Width: 40, Height: 40}, Geometry{})
		tr.Mount(func(*Scope) Node {
			return View{Style: Style{Width: Pt(40), Height: Pt(40), Background: RGB(0x2563eb)}}
		})
		return r, tr
	}

	r1, t1 := newEmbedded()
	defer r1.Dispose()
	r2, t2 := newEmbedded()
	defer r2.Dispose()

	g1, g2 := t1.devSurface.Graph(), t2.devSurface.Graph()
	if g1 <= 0 || g2 <= 0 || g1 == g2 {
		t.Fatalf("concurrent graph IDs = (%d, %d), want distinct positive IDs", g1, g2)
	}
	if t1.devSurface.ID() != 0 || t2.devSurface.ID() != 0 {
		t.Fatalf("local surface IDs = (%d, %d), want (0, 0)", t1.devSurface.ID(), t2.devSurface.ID())
	}

	if b := t1.Commit(); b == nil {
		t.Fatal("tree 1 first commit returned nil")
	}
	if b := t2.Commit(); b == nil {
		t.Fatal("tree 2 first commit returned nil")
	}

	if len(records) != 2 {
		t.Fatalf("got %d commit records, want 2: %+v", len(records), records)
	}
	if records[0].Graph != g1 || records[0].Surface != 0 {
		t.Fatalf("record[0] = (graph=%d, surface=%d), want (graph=%d, surface=0)", records[0].Graph, records[0].Surface, g1)
	}
	if records[1].Graph != g2 || records[1].Surface != 0 {
		t.Fatalf("record[1] = (graph=%d, surface=%d), want (graph=%d, surface=0)", records[1].Graph, records[1].Surface, g2)
	}

	// Closing graph 1 and opening a new graph that reuses local surface ID 0 must preserve a distinct graph identity.
	r1.Dispose()

	r3, t3 := newEmbedded()
	defer r3.Dispose()
	g3 := t3.devSurface.Graph()
	if g3 <= 0 || g3 == g1 || g3 == g2 {
		t.Fatalf("reopened graph ID = %d, want positive ID distinct from %d and %d", g3, g1, g2)
	}
	if t3.devSurface.ID() != 0 {
		t.Fatalf("reopened local surface ID = %d, want 0", t3.devSurface.ID())
	}
	if b := t3.Commit(); b == nil {
		t.Fatal("tree 3 first commit returned nil")
	}
	if len(records) != 3 {
		t.Fatalf("got %d commit records after reopen, want 3: %+v", len(records), records)
	}
	if records[2].Graph != g3 || records[2].Surface != 0 {
		t.Fatalf("record[2] = (graph=%d, surface=%d), want (graph=%d, surface=0)", records[2].Graph, records[2].Surface, g3)
	}

	// Removing all listeners restores the fast no-listener path.
	remove()
	if devtools.HasCommitListeners() {
		t.Fatal("HasCommitListeners() = true after removing listener")
	}
	t3.Resize(Size{Width: 50, Height: 50}, Geometry{})
	t3.Commit()
	if len(records) != 3 {
		t.Fatalf("listener received commit after removal: %+v", records)
	}
}
