package core

import (
	"fmt"
	"testing"
	"time"
)

func TestCommitPhasesOffByDefaultAndResetOnTake(t *testing.T) {
	var count *Signal[int]
	h := newHost(t, Size{Width: 320, Height: 240}, func(cx *Scope) Node {
		count = NewSignal(cx, 0)
		return View{Children: []Node{
			Text{ContentFunc: func() string { return fmt.Sprintf("count %d", count.Get()) }},
		}}
	})
	_ = h.commit()
	if got := h.tree.TakeCommitPhases(); got.Total() != 0 {
		t.Fatalf("phases with timing off = %+v, want all zero", got)
	}

	h.tree.SetPhaseTiming(true)
	count.Set(1)
	started := time.Now()
	_ = h.commit()
	elapsed := time.Since(started)
	p := h.tree.TakeCommitPhases()
	if p.Apply != 0 {
		t.Fatalf("Tree CommitPhases.Apply = %v, want 0 (Apply is timed by the platform)", p.Apply)
	}
	if p.Total() <= 0 {
		t.Fatalf("CommitPhases.Total() = %v, want > 0 when timing is enabled", p.Total())
	}
	// Allow tiny clock-resolution slack while verifying phases stay bounded by elapsed.
	if p.Total() > elapsed+5*time.Millisecond {
		t.Fatalf("CommitPhases.Total() = %v > commit elapsed %v", p.Total(), elapsed)
	}
	if p.Named()[0].Name != "apply" || len(p.Named()) != 9 {
		t.Fatalf("Named() = %+v, want 9 named phases starting with apply", p.Named())
	}
	if again := h.tree.TakeCommitPhases(); again.Total() != 0 {
		t.Fatalf("second TakeCommitPhases() = %+v, want reset to zero", again)
	}

	h.tree.SetPhaseTiming(false)
	count.Set(2)
	_ = h.commit()
	if off := h.tree.TakeCommitPhases(); off.Total() != 0 {
		t.Fatalf("phases after SetPhaseTiming(false) = %+v, want zero", off)
	}
}

func TestWorkCountsTrackCacheHitsAndIgnoreCheckCommits(t *testing.T) {
	var tick *Signal[int]
	h := newHost(t, Size{Width: 320, Height: 240}, func(cx *Scope) Node {
		tick = NewSignal(cx, 0)
		items := make([]Node, 0, 12)
		for i := range 12 {
			// Two widths per label exercise both SharedPrepared (different
			// boxes) and TextLayoutShared (matching boxes).
			w := Pt(100)
			if i%2 == 1 {
				w = Pt(140)
			}
			items = append(items, View{
				Class: "p-2 bg-gray-100 rounded",
				Style: Style{Width: w},
				Children: []Node{
					Text{Content: fmt.Sprintf("label-%d", i%3)},
				},
			})
		}
		return View{
			Class: "flex flex-col",
			Children: []Node{
				View{
					StyleFunc: func() Style {
						return Style{Height: Pt(Points(20 + tick.Get()*4))}
					},
					Children: []Node{
						Text{ContentFunc: func() string { return fmt.Sprintf("tick %d", tick.Get()) }},
					},
				},
				View{Children: items},
				List{
					Style: Style{Height: Pt(120)},
					Count: func() int { return 6 },
					Row: func(cx *Scope, row ListRow) Node {
						return View{
							Style: Style{Height: Pt(24)},
							Children: []Node{
								Text{ContentFunc: func() string { return fmt.Sprintf("row %d", row.Index()) }},
							},
						}
					},
				},
			},
		}
	})
	_ = h.commit()
	w1 := h.tree.WorkCounts()
	if w1.Commits != 1 {
		t.Fatalf("Commits = %d, want 1", w1.Commits)
	}
	if w1.MountItems == 0 {
		t.Fatal("MountItems = 0 after initial commit")
	}
	if w1.Layouts == 0 {
		t.Fatal("Layouts = 0 after initial commit")
	}
	if w1.StyleCacheMisses == 0 || w1.StyleCacheHits == 0 {
		t.Fatalf("StyleCache hits=%d misses=%d, want both > 0 for shared classes", w1.StyleCacheHits, w1.StyleCacheMisses)
	}
	if w1.TextPrepares == 0 || w1.TextPreparedHits == 0 {
		t.Fatalf("TextPrepares=%d TextPreparedHits=%d, want both > 0 for repeated labels", w1.TextPrepares, w1.TextPreparedHits)
	}
	if w1.ListBinds == 0 {
		t.Fatalf("ListBinds = %d, want > 0", w1.ListBinds)
	}

	// Second commit changes the ticking row's height so layout runs and
	// unchanged sibling views hit the layout cache.
	tick.Set(1)
	_ = h.commit()
	w2 := h.tree.WorkCounts()
	d := w2.Since(w1)
	if d.Commits != 1 {
		t.Fatalf("delta Commits = %d, want 1", d.Commits)
	}
	if d.LayoutCacheHits == 0 {
		t.Fatalf("delta LayoutCacheHits = 0 on single-row relayout, want > 0 (delta=%+v)", d)
	}

	// Enabling CheckCommits runs a verification layout pass that must NOT
	// pollute WorkCounts relative to an unchecked commit.
	h.tree.rt.checkCommits = true
	tick.Set(2)
	_ = h.commit()
	wChecked := h.tree.WorkCounts()
	dChecked := wChecked.Since(w2)

	h.tree.rt.checkCommits = false
	tick.Set(3)
	_ = h.commit()
	wUnchecked := h.tree.WorkCounts()
	dUnchecked := wUnchecked.Since(wChecked)

	if dChecked.Layouts != dUnchecked.Layouts || dChecked.LayoutCacheHits != dUnchecked.LayoutCacheHits {
		t.Fatalf("CheckCommits polluted layout stats: checked=%+v vs unchecked=%+v", dChecked, dUnchecked)
	}
	if dChecked.TextMeasures != dUnchecked.TextMeasures || dChecked.TextPrepares != dUnchecked.TextPrepares {
		t.Fatalf("CheckCommits polluted text stats: checked=%+v vs unchecked=%+v", dChecked, dUnchecked)
	}
}
