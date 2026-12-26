package diff

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// wrapTexts are two texts of 120 lines, every third too long for a side of
// a 500-point view and every tenth changed.
func wrapTexts() (string, string) {
	var o, n strings.Builder
	for i := range 120 {
		line := fmt.Sprintf("line %d", i)
		if i%3 == 0 {
			line += strings.Repeat(" alpha beta", 12)
		}
		o.WriteString(line + "\n")
		if i%10 == 5 {
			line = "changed " + line + strings.Repeat(" gamma", 10)
		}
		n.WriteString(line + "\n")
	}
	return o.String(), n.String()
}

// wrapDiff is a 500 by 200 view, or a fitted one in a scroll view that tall,
// with an annotation under a changed line and a gap expanded. Without its
// signals it is built with SoftWrap and Unified, which say what is right.
type wrapDiff struct {
	app           *nsgotest.App
	ref           *Ref
	wrap, unified *core.Signal[bool]
	last          core.ScrollEvent
}

func startWrapDiff(t *testing.T, unified, fit bool) *wrapDiff {
	t.Helper()
	d := &wrapDiff{ref: &Ref{}}
	d.start(t, fit, func(cx *core.Scope, view *DiffView) {
		d.wrap, d.unified = core.NewSignal(cx, false), core.NewSignal(cx, unified)
		view.SoftWrapFunc, view.UnifiedFunc = d.wrap.Get, d.unified.Get
	})
	return d
}

func builtWrapDiff(t *testing.T, wrap, unified, fit bool) *wrapDiff {
	t.Helper()
	d := &wrapDiff{ref: &Ref{}}
	d.start(t, fit, func(_ *core.Scope, view *DiffView) { view.SoftWrap, view.Unified = wrap, unified })
	return d
}

func (d *wrapDiff) start(t *testing.T, fit bool, setup func(*core.Scope, *DiffView)) {
	t.Helper()
	oldText, newText := wrapTexts()
	d.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		view := DiffView{Ref: d.ref, TestID: "dv", LineHeight: 20, FitContent: fit,
			OldValue: func() string { return oldText }, NewValue: func() string { return newText },
			OnScroll:    func(e core.ScrollEvent) { d.last = e },
			Annotations: func() []Annotation { return []Annotation{{ID: "note", Side: New, Line: 15}} },
			RenderAnnotation: func(_ *core.Scope, a Annotation) core.Node {
				return core.View{TestID: a.ID, Style: core.Style{Height: core.Pt(30)}}
			}}
		setup(cx, &view)
		if fit {
			return core.Scroll{Style: core.Style{Width: core.Pt(500), Height: core.Pt(200)}, Children: []core.Node{view}}
		}
		view.Style = core.Style{Width: core.Pt(500), Height: core.Pt(200)}
		return view
	}, nsgotest.Size(600, 400))
	d.app.Settle()
	// The gaps hold the lines between two changes that the context leaves.
	d.ref.Expand(1, ExpandEvery, 0)
	d.app.Settle()
}

func (d *wrapDiff) set(wrap, unified bool) {
	d.app.Post(func() {
		d.wrap.Set(wrap)
		d.unified.Set(unified)
	})
	d.app.Settle()
}

// layout is everything the wrapping decides: each row's place, the text's
// size in each column and the view's.
func (d *wrapDiff) layout() string {
	var b strings.Builder
	v := d.ref.v
	for i, r := range v.rows {
		fmt.Fprintf(&b, "%d %d/%d in %d lines at %v-%v\n", r.kind, r.old, r.new, v.lineCount(r), v.rowTop(i), v.rowBottom(i))
	}
	for _, rows := range d.app.Query("id:diff-rows") {
		fmt.Fprintf(&b, "text %v in %v\n", rows.Bounds().Size, rows.Parent.Bounds().Size)
	}
	fmt.Fprintf(&b, "view %v\n", d.app.Find("id:dv").Bounds().Size)
	return b.String()
}

// Switched to a value, split or unified, fitted or not, a view lays out as
// one built with it, without building its columns again.
func TestSoftWrapFuncLaysOutAsSoftWrap(t *testing.T) {
	for _, fit := range []bool{false, true} {
		for _, unified := range []bool{false, true} {
			t.Run(fmt.Sprintf("unified %v, fitted %v", unified, fit), func(t *testing.T) {
				want, events := map[bool]string{}, map[bool]core.ScrollEvent{}
				for _, wrap := range []bool{false, true} {
					d := builtWrapDiff(t, wrap, unified, fit)
					want[wrap], events[wrap] = d.layout(), d.last
				}
				if want[true] == want[false] {
					t.Fatal("the lines lay out the same wrapped")
				}
				first := &wrapDiff{ref: &Ref{}}
				first.start(t, fit, func(_ *core.Scope, view *DiffView) {
					view.SoftWrapFunc, view.Unified = func() bool { return true }, unified
				})
				if got := first.layout(); got != want[true] {
					t.Fatalf("wrapped from the start:\n%s\nwant\n%s", got, want[true])
				}

				d := startWrapDiff(t, unified, fit)
				v, columns := d.ref.v, d.app.Query("id:diff-rows")
				for _, wrap := range []bool{true, false, true} {
					d.set(wrap, unified)
					if got := d.layout(); got != want[wrap] {
						t.Fatalf("switched to %v:\n%s\nwant\n%s", wrap, got, want[wrap])
					}
					if d.last != events[wrap] {
						t.Fatalf("switched to %v reports %+v, want %+v", wrap, d.last, events[wrap])
					}
				}
				same := func(a, b *nsgotest.View) bool { return a.ID == b.ID }
				if d.ref.v != v || !slices.EqualFunc(d.app.Query("id:diff-rows"), columns, same) {
					t.Fatal("the switch built the view again")
				}
			})
		}
	}
}

// Wrapping and the layout switch together or one after the other.
func TestSoftWrapFuncWithUnifiedFunc(t *testing.T) {
	want := map[[2]bool]string{}
	modes := [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}}
	for _, m := range modes {
		want[m] = builtWrapDiff(t, m[0], m[1], false).layout()
	}
	d := startWrapDiff(t, false, false)
	for _, i := range []int{3, 0, 2, 1, 2, 3, 1, 0} {
		d.set(modes[i][0], modes[i][1])
		if got := d.layout(); got != want[modes[i]] {
			t.Fatalf("switched to wrapped %v, unified %v:\n%s\nwant\n%s", modes[i][0], modes[i][1], got, want[modes[i]])
		}
	}
}

// The first visible line stays at the top, with the part of it cut off above.
func TestSoftWrapFuncKeepsTheFirstVisibleLine(t *testing.T) {
	for _, unified := range []bool{false, true} {
		t.Run(fmt.Sprintf("unified %v", unified), func(t *testing.T) {
			d := startWrapDiff(t, unified, false)
			v := d.ref.v
			top := func() (int, float32) {
				t.Helper()
				y := float32(d.app.Find("id:dv").Offset.Y)
				if y != float32(d.ref.ScrollOffset()) {
					t.Fatalf("the scroll view is at %v, the view at %v", y, d.ref.ScrollOffset())
				}
				return v.rowAt(y), y - v.rowTop(v.rowAt(y))
			}
			for _, row := range []int{0, 5, 12, 20} {
				d.set(false, unified)
				d.ref.SetScrollOffset(core.Points(v.rowTop(row) + 7))
				d.app.Settle()
				for _, wrap := range []bool{true, false, true} {
					d.set(wrap, unified)
					if at, cut := top(); at != row || cut != 7 {
						t.Fatalf("switched to %v at row %d, 7 points cut: at row %d, %v points", wrap, row, at, cut)
					}
				}
			}
			// A place in a row's wrapped lines comes back to the row, and one in
			// its annotations stays in them.
			tall := slices.IndexFunc(v.rows, func(r row) bool { return v.lineCount(r) > 2 })
			d.ref.SetScrollOffset(core.Points(v.rowTop(tall) + 45))
			d.app.Settle()
			d.set(false, unified)
			if at, cut := top(); at != tall || cut != 5 {
				t.Fatalf("unwrapped at row %d, %v points cut, want row %d and 5", at, cut, tall)
			}
			noted := v.newRow[15]
			d.ref.SetScrollOffset(core.Points(v.rowBottom(noted) - 10))
			d.app.Settle()
			d.set(true, unified)
			if y := float32(d.ref.ScrollOffset()); y != v.rowBottom(noted)-10 {
				t.Fatalf("wrapped at %v, want 10 points of the annotation above %v", y, v.rowBottom(noted))
			}
		})
	}
}

// The split sides return to the start of their lines, and scroll sideways
// again once unwrapped.
func TestSoftWrapFuncResetsTheHorizontalOffset(t *testing.T) {
	d := startWrapDiff(t, false, false)
	check := func(x core.Points, still bool) {
		t.Helper()
		for _, rows := range d.app.Query("id:diff-rows") {
			if side := rows.Parent; side.Kind != nsgotest.KindScroll || side.Offset.X != x || side.Scroll.Behavior.NoScroll != still {
				t.Fatalf("a side is a %v at %v, NoScroll %v, want at %v, NoScroll %v", side.Kind, side.Offset.X, side.Scroll.Behavior.NoScroll, x, still)
			}
		}
	}
	for range 2 {
		d.ref.v.hs[0].ScrollTo(core.Point{X: 90}, false)
		d.app.Settle()
		check(90, false)
		d.set(true, false)
		check(0, true)
		d.set(false, false)
		check(0, false)
	}
}

// Expanded gaps, selected lines, annotations and the change gone to stay.
func TestSoftWrapFuncKeepsTheViewsState(t *testing.T) {
	d := startWrapDiff(t, false, false)
	rows, height := len(d.ref.v.rows), d.ref.v.height()
	lines := LineRange{Side: New, Start: 14, End: 16}
	d.ref.SetSelectedLines(&lines)
	d.ref.GoToHunk(3)
	d.app.Settle()
	for _, wrap := range []bool{true, false, true} {
		d.set(wrap, false)
		if (d.ref.v.height() == height) == wrap {
			t.Fatalf("switched to %v: %v tall, unwrapped %v", wrap, d.ref.v.height(), height)
		}
		if got, ok := d.ref.SelectedLines(); !ok || got != lines {
			t.Fatalf("switched to %v: selected %+v, want %+v", wrap, got, lines)
		}
		if got := len(d.ref.v.rows); got != rows {
			t.Fatalf("switched to %v: %d rows, want the expanded gap's %d", wrap, got, rows)
		}
		if got, _ := d.ref.CurrentHunk(); got != 3 || d.ref.v.nav == nil {
			t.Fatalf("switched to %v: at change %d, want still gone to 3", wrap, got)
		}
	}
	d.ref.SetScrollOffset(core.Points(d.ref.v.rowTop(d.ref.v.newRow[15])))
	d.app.Settle()
	d.app.Find("id:note")
}
