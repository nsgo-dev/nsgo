package core_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type transcriptRow struct {
	id     int
	height core.Points
}

func makeTranscript(startID, n int, h core.Points) []transcriptRow {
	rows := make([]transcriptRow, n)
	for i := range rows {
		rows[i] = transcriptRow{id: startID + i, height: h}
	}
	return rows
}

func rowScreenTop(t *testing.T, app *nsgotest.App, list *nsgotest.View, id int) core.Points {
	t.Helper()
	row := app.Find(fmt.Sprintf("id:row-%d", id)).Parent
	y := row.Frame.Origin.Y
	for p := row.Parent; p != nil && p != list; p = p.Parent {
		y += p.Frame.Origin.Y
	}
	return y - list.Offset.Y
}

// Issue #4324 transcript example: 600pt viewport at bottom. A 20pt line and
// 149pt update follow immediately, while the exact 150pt (25%) boundary and a
// 240pt chart animate smoothly. Dragging away stops following until the user
// returns within the follow threshold, and prepending older rows preserves the
// visible anchor.
func TestListAnimateFollowEndTranscriptExample(t *testing.T) {
	var rows *core.Signal[[]transcriptRow]
	ref := &core.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rows = core.NewSignalFunc(cx, makeTranscript(100, 20, 50), nil)
		return core.List{
			Ref:                            ref,
			TestID:                         "list",
			Style:                          core.Style{Height: core.Pt(600)},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &core.VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return len(rows.Get()) },
			Key:                            func(i int) any { return rows.Get()[i].id },
			Row: func(cx *core.Scope, r core.ListRow) core.Node {
				return core.View{
					TestIDFunc: func() string { return fmt.Sprintf("row-%d", rows.Get()[r.Index()].id) },
					StyleFunc:  func() core.Style { return core.Style{Height: core.Pt(rows.Get()[r.Index()].height)} },
				}
			},
		}
	}, nsgotest.Size(320, 600))

	list := app.Find("id:list")
	app.ScrollTo("id:list", core.Point{Y: 400}) // 20*50 - 600 = 400
	list.Scrolls = nil

	// 20pt line follows immediately (not animated).
	cur := slices.Clone(rows.Get())
	cur[len(cur)-1].height += 20
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 20 {
		t.Fatalf("20pt growth scrolls = %+v, want single immediate By Y=20", got)
	}
	if list.Offset.Y != 420 {
		t.Fatalf("offset after 20pt = %v, want 420", list.Offset.Y)
	}

	// 149pt growth (< 25% of 600 = 150pt) follows immediately.
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur[len(cur)-1].height += 149
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 149 {
		t.Fatalf("149pt growth scrolls = %+v, want single immediate By Y=149", got)
	}

	// Exact 150pt boundary (25% of 600pt viewport) animates smoothly.
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur[len(cur)-1].height += 150
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || got[0].By || !got[0].Animated || got[0].Point.Y != 719 {
		t.Fatalf("150pt boundary scrolls = %+v, want single animated ScrollTo Y=719", got)
	}

	// 240pt chart appended as a new row (EstimatedSize 50 -> measured 240) animates smoothly.
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur = append(cur, transcriptRow{id: 200, height: 240})
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || got[0].By || !got[0].Animated || got[0].Point.Y != 959 {
		t.Fatalf("240pt chart scrolls = %+v, want single animated ScrollTo Y=959", got)
	}

	// Dragging away leaves the reading position alone on subsequent appends.
	app.Scroll("id:list", -200)
	dragged := list.Offset.Y
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur = append(cur, transcriptRow{id: 201, height: 240})
	rows.Set(cur)
	app.Settle()
	if len(list.Scrolls) != 0 || list.Offset.Y != dragged {
		t.Fatalf("after drag away: scrolls=%+v offset=%v, want none at %v", list.Scrolls, list.Offset.Y, dragged)
	}

	// Prepending older rows while scrolled up preserves the visible anchor and does not jump to bottom.
	anchorID := 112
	topBefore := rowScreenTop(t, app, list, anchorID)
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	rows.Set(slices.Concat(makeTranscript(1, 8, 50), cur)) // +400pt above
	app.Settle()
	if got := rowScreenTop(t, app, list, anchorID); got != topBefore {
		t.Fatalf("prepend scrolled up moved row %d from %v to %v", anchorID, topBefore, got)
	}
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 400 {
		t.Fatalf("prepend scrolled up scrolls = %+v, want immediate By Y=400", got)
	}

	// Return within follow threshold -> resumes following, and prepending at the end preserves anchor.
	end := list.Content.Height - 600
	app.ScrollTo("id:list", core.Point{Y: end - 10})
	list.Scrolls = nil
	anchorAtEnd := 201
	topAtEndBefore := rowScreenTop(t, app, list, anchorAtEnd)
	cur = slices.Clone(rows.Get())
	rows.Set(slices.Concat(makeTranscript(50, 5, 50), cur)) // +250pt prepended
	app.Settle()
	if got := rowScreenTop(t, app, list, anchorAtEnd); got != topAtEndBefore {
		t.Fatalf("prepend at end moved row %d from %v to %v", anchorAtEnd, topAtEndBefore, got)
	}
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 250 {
		t.Fatalf("prepend at end scrolls = %+v, want immediate By Y=250", got)
	}

	// Now a 240pt chart arrives again -> animates smoothly.
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur = append(cur, transcriptRow{id: 202, height: 240})
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || got[0].By || !got[0].Animated {
		t.Fatalf("after returning to end, 240pt chart scrolls = %+v, want animated ScrollTo", got)
	}
}

// With AnimateFollowEnd off OR ReduceMotion enabled, large jumps follow immediately.
func TestListAnimateFollowEndOptOutAndReducedMotion(t *testing.T) {
	for _, tc := range []struct {
		name         string
		animate      bool
		reduceMotion bool
	}{
		{"opt-out", false, false},
		{"reduced-motion", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var last *core.Signal[core.Points]
			opts := []nsgotest.Option{nsgotest.Size(320, 600)}
			if tc.reduceMotion {
				opts = append(opts, nsgotest.Environment(core.Environment{ReduceMotion: true}))
			}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				last = core.NewSignal[core.Points](cx, 50)
				return core.List{
					TestID:                         "list",
					Style:                          core.Style{Height: core.Pt(600)},
					EstimatedSize:                  50,
					MaintainVisibleContentPosition: &core.VisibleContentPosition{AutoscrollToBottomThreshold: 20},
					AnimateFollowEnd:               tc.animate,
					Count:                          func() int { return 20 },
					Row: func(cx *core.Scope, r core.ListRow) core.Node {
						return core.View{StyleFunc: func() core.Style {
							if r.Index() == 19 {
								return core.Style{Height: core.Pt(last.Get())}
							}
							return core.Style{Height: core.Pt(50)}
						}}
					},
				}
			}, opts...)

			list := app.Find("id:list")
			app.ScrollTo("id:list", core.Point{Y: 400})
			list.Scrolls = nil

			last.Set(290) // +240pt
			app.Settle()
			if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 240 {
				t.Fatalf("%s 240pt scrolls = %+v, want immediate By Y=240", tc.name, got)
			}
			if list.Offset.Y != 640 {
				t.Fatalf("%s offset = %v, want 640", tc.name, list.Offset.Y)
			}
		})
	}
}

// ListAlignEnd opens immediately on first mount without animating, then animates
// large follow-end jumps when AnimateFollowEnd is enabled.
func TestListAlignEndWithAnimateFollowEnd(t *testing.T) {
	var rows *core.Signal[[]transcriptRow]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rows = core.NewSignalFunc(cx, makeTranscript(1, 20, 80), nil)
		return core.List{
			TestID:           "list",
			Style:            core.Style{Height: core.Pt(600)},
			Alignment:        core.ListAlignEnd,
			AnimateFollowEnd: true,
			EstimatedSize:    50,
			Count:            func() int { return len(rows.Get()) },
			Key:              func(i int) any { return rows.Get()[i].id },
			Row: func(cx *core.Scope, r core.ListRow) core.Node {
				return core.View{StyleFunc: func() core.Style {
					return core.Style{Height: core.Pt(rows.Get()[r.Index()].height)}
				}}
			},
		}
	}, nsgotest.Size(320, 600))

	list := app.Find("id:list")
	// Initial mount must open immediately (no animated scroll).
	for _, sc := range list.Scrolls {
		if sc.Animated {
			t.Fatalf("ListAlignEnd animated on initial open: %+v", list.Scrolls)
		}
	}
	if list.Offset.Y != list.Content.Height-600 {
		t.Fatalf("ListAlignEnd initial offset = %v, want %v", list.Offset.Y, list.Content.Height-600)
	}

	// 20pt growth follows immediately.
	list.Scrolls = nil
	cur := slices.Clone(rows.Get())
	cur[len(cur)-1].height += 20
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.Y != 20 {
		t.Fatalf("ListAlignEnd 20pt scrolls = %+v, want immediate By Y=20", got)
	}

	// 240pt chart animates smoothly.
	list.Scrolls = nil
	cur = slices.Clone(rows.Get())
	cur = append(cur, transcriptRow{id: 21, height: 240})
	rows.Set(cur)
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || got[0].By || !got[0].Animated {
		t.Fatalf("ListAlignEnd 240pt scrolls = %+v, want animated ScrollTo", got)
	}
}

// Horizontal lists apply the same 25% viewport threshold along the X axis.
func TestListAnimateFollowEndHorizontal(t *testing.T) {
	var last *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		last = core.NewSignal[core.Points](cx, 50)
		return core.List{
			TestID:                         "list",
			Horizontal:                     true,
			Style:                          core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &core.VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return 20 },
			Row: func(cx *core.Scope, r core.ListRow) core.Node {
				return core.View{StyleFunc: func() core.Style {
					if r.Index() == 19 {
						return core.Style{Width: core.Pt(last.Get()), Height: core.Pt(100)}
					}
					return core.Style{Width: core.Pt(50), Height: core.Pt(100)}
				}}
			},
		}
	}, nsgotest.Size(600, 100))

	list := app.Find("id:list")
	app.ScrollTo("id:list", core.Point{X: 400})
	list.Scrolls = nil

	last.Set(70) // +20pt -> immediate
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || !got[0].By || got[0].Animated || got[0].Point.X != 20 {
		t.Fatalf("horizontal 20pt scrolls = %+v, want immediate By X=20", got)
	}

	list.Scrolls = nil
	last.Set(220) // +150pt (25% of 600) -> animated
	app.Settle()
	if got := list.Scrolls; len(got) != 1 || got[0].By || !got[0].Animated || got[0].Point.X != 570 {
		t.Fatalf("horizontal 150pt scrolls = %+v, want animated ScrollTo X=570", got)
	}
}

// startTrimmedLog opens a keyed list of rows 100 to 199, 32 points high, at its end, which it follows within 40 points, so the rows at its front keep their estimated size. update appends add rows and drops as many as drop from the front, times times, each in a post of its own that the one before it queued.
func startTrimmedLog(t *testing.T, estimated core.Points, animate bool) (app *nsgotest.App, list *nsgotest.View, update func(add, drop, times int)) {
	t.Helper()
	var rows *core.Signal[[]transcriptRow]
	var scope *core.Scope
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		rows = core.NewSignalFunc(cx, makeTranscript(100, 100, 32), nil)
		return core.List{
			TestID:                         "list",
			Style:                          core.Style{Height: core.Pt(320)},
			EstimatedSize:                  estimated,
			InitialScrollIndex:             99,
			MaintainVisibleContentPosition: &core.VisibleContentPosition{AutoscrollToBottomThreshold: 40},
			AnimateFollowEnd:               animate,
			Count:                          func() int { return len(rows.Get()) },
			Key:                            func(i int) any { return rows.Get()[i].id },
			Row: func(cx *core.Scope, r core.ListRow) core.Node {
				return core.View{
					TestIDFunc: func() string { return fmt.Sprintf("row-%d", rows.Get()[r.Index()].id) },
					Style:      core.Style{Height: core.Pt(32)},
				}
			},
		}
	}, nsgotest.Size(300, 320))
	list = app.Find("id:list")
	// The rows at the end measure once they show, which moves the end.
	for range 3 {
		app.ScrollTo("id:list", core.Point{Y: list.Content.Height - 320})
		app.Settle()
	}
	if d := list.Content.Height - 320 - list.Offset.Y; d != 0 {
		t.Fatalf("list starts %v short of its end", d)
	}
	update = func(add, drop, times int) {
		var step func()
		step = func() {
			cur := rows.GetUntracked()
			rows.Set(slices.Concat(cur[drop:], makeTranscript(cur[len(cur)-1].id+1, add, 32)))
			if times--; times > 0 {
				scope.Post(step)
			}
		}
		scope.Post(step)
		app.Settle()
	}
	return app, list, update
}

// A list that follows its end stays there as rows are appended and others dropped from the front, also when an update comes before the last one's scroll is reported (#5956).
func TestListFollowsEndWhileFrontIsTrimmed(t *testing.T) {
	for _, animate := range []bool{false, true} {
		for _, estimated := range []core.Points{20, 32, 50} {
			for _, n := range []struct{ add, drop, times int }{{5, 5, 1}, {5, 5, 2}, {5, 5, 10}, {1, 5, 10}, {8, 3, 10}, {0, 5, 10}} {
				t.Run(fmt.Sprintf("animate=%v/estimated=%v/add=%d,drop=%d,times=%d", animate, estimated, n.add, n.drop, n.times), func(t *testing.T) {
					_, list, update := startTrimmedLog(t, estimated, animate)
					list.Scrolls = nil
					update(n.add, n.drop, n.times)
					if d := list.Content.Height - 320 - list.Offset.Y; d != 0 {
						t.Errorf("list ends %v short of its end after scrolls %+v", d, list.Scrolls)
					}
				})
			}
		}
	}
}

// The same updates keep the rows of a reader who scrolled away from the end in place (#5956).
func TestListKeepsReaderInPlaceWhileFrontIsTrimmed(t *testing.T) {
	for _, animate := range []bool{false, true} {
		for _, away := range []core.Points{100, 600} {
			for _, n := range []struct{ add, drop, times int }{{5, 5, 1}, {5, 5, 2}, {5, 5, 10}, {1, 5, 10}, {8, 3, 10}, {0, 5, 10}} {
				t.Run(fmt.Sprintf("animate=%v/away=%v/add=%d,drop=%d,times=%d", animate, away, n.add, n.drop, n.times), func(t *testing.T) {
					app, list, update := startTrimmedLog(t, 50, animate)
					app.ScrollTo("id:list", core.Point{Y: list.Offset.Y - away})
					app.Settle()
					id := 199 - int(away/32) - 4
					before := rowScreenTop(t, app, list, id)
					list.Scrolls = nil
					update(n.add, n.drop, n.times)
					if got := rowScreenTop(t, app, list, id); got != before {
						t.Errorf("row %d moved from %v to %v after scrolls %+v", id, before, got, list.Scrolls)
					}
				})
			}
		}
	}
}
