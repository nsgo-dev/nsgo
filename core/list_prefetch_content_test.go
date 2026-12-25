package core_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestListOnPrefetchReportsLookaheadRanges(t *testing.T) {
	var seen [][2]int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.List{
			TestID:        "list",
			Count:         func() int { return 200 },
			EstimatedSize: 50,
			Style:         core.Style{FlexGrow: 1},
			OnPrefetch: func(first, last int) {
				seen = append(seen, [2]int{first, last})
			},
			Row: func(cx *core.Scope, r core.ListRow) core.Node {
				return core.View{Style: core.Style{Height: core.Pt(50)}}
			},
		}
	}, nsgotest.Size(300, 400))

	if len(seen) != 1 {
		t.Fatalf("initial OnPrefetch calls = %v, want 1", seen)
	}
	firstRange := seen[0]
	if firstRange[1]-firstRange[0]+1 != 6 {
		t.Fatalf("initial OnPrefetch range = %v, want 6 rows", firstRange)
	}
	// An idle commit reports nothing more.
	app.Advance(0)
	if len(seen) != 1 {
		t.Fatalf("idle OnPrefetch calls = %v, want 1", seen)
	}
	// Scrolling forward reports newly entered rows past the initial lookahead
	// with no duplicates across incremental scroll steps.
	app.Scroll("list", 1000)
	if len(seen) < 2 {
		t.Fatalf("after scroll OnPrefetch calls = %v, want new ranges", seen)
	}
	prevEnd := firstRange[1]
	for _, r := range seen[1:] {
		if r[0] <= prevEnd || r[1] < r[0] {
			t.Fatalf("after scroll OnPrefetch calls = %v, range %v overlaps or precedes %d", seen, r, prevEnd)
		}
		prevEnd = r[1]
	}
	if prevEnd <= firstRange[1]+10 {
		t.Fatalf("after scroll OnPrefetch reached only %d, want well past %d", prevEnd, firstRange[1])
	}
}

func TestListOnContentSizeChangeReportsMeasuredGrowth(t *testing.T) {
	var sizes []core.Size
	var count *core.Signal[int]
	var unrelated *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		count = core.NewSignal(cx, 1)
		unrelated = core.NewSignal(cx, 0)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.Text{ContentFunc: func() string {
				_ = unrelated.Get()
				return "header"
			}},
			core.List{
				TestID:        "list",
				Count:         count.Get,
				EstimatedSize: 80, // intentionally different from measured 20 pt row height
				Style:         core.Style{FlexGrow: 1},
				OnContentSizeChange: func(s core.Size) {
					sizes = append(sizes, s)
				},
				Row: func(cx *core.Scope, r core.ListRow) core.Node {
					return core.View{Style: core.Style{Height: core.Pt(20)}}
				},
			},
		}}
	}, nsgotest.Size(300, 400))

	// First report must reflect the measured 20 pt row, not the transient 80 pt estimate.
	want := []core.Size{{Width: 300, Height: 20}}
	if !slices.Equal(sizes, want) {
		t.Fatalf("initial OnContentSizeChange = %v, want %v", sizes, want)
	}
	// Unrelated tree update must not fire a duplicate callback.
	unrelated.Set(1)
	app.Advance(0)
	if !slices.Equal(sizes, want) {
		t.Fatalf("after unrelated update OnContentSizeChange = %v, want %v", sizes, want)
	}
	// Growing row count reports each committed measured size step without scrolling.
	for n := 2; n <= 4; n++ {
		count.Set(n)
		app.Advance(0)
		want = append(want, core.Size{Width: 300, Height: core.Points(n * 20)})
	}
	if !slices.Equal(sizes, want) {
		t.Fatalf("after growth OnContentSizeChange = %v, want %v", sizes, want)
	}
}

func TestListOnContentSizeChangeParentViewportAndNested(t *testing.T) {
	var outerSizes, innerSizes []core.Size
	var innerCount *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		innerCount = core.NewSignal(cx, 2)
		return core.Scroll{
			TestID: "outer-scroll",
			Style:  core.Style{FlexGrow: 1},
			Children: []core.Node{
				core.List{
					TestID:        "outer-list",
					Viewport:      core.ListViewportParent,
					Count:         func() int { return 1 },
					EstimatedSize: 100,
					OnContentSizeChange: func(s core.Size) {
						outerSizes = append(outerSizes, s)
					},
					Row: func(cx *core.Scope, _ core.ListRow) core.Node {
						return core.List{
							TestID:        "inner-list",
							Viewport:      core.ListViewportParent,
							Count:         innerCount.Get,
							EstimatedSize: 90,
							OnContentSizeChange: func(s core.Size) {
								innerSizes = append(innerSizes, s)
							},
							Row: func(cx *core.Scope, _ core.ListRow) core.Node {
								return core.View{Style: core.Style{Height: core.Pt(30)}}
							},
						}
					},
				},
			},
		}
	}, nsgotest.Size(320, 400))

	if len(innerSizes) == 0 || innerSizes[len(innerSizes)-1] != (core.Size{Width: 320, Height: 60}) {
		t.Fatalf("initial inner ListViewportParent sizes = %v, want last {320 60}", innerSizes)
	}
	if len(outerSizes) == 0 || outerSizes[len(outerSizes)-1] != (core.Size{Width: 320, Height: 60}) {
		t.Fatalf("initial outer ListViewportParent sizes = %v, want last {320 60}", outerSizes)
	}
	innerCount.Set(4)
	app.Advance(0)
	if innerSizes[len(innerSizes)-1] != (core.Size{Width: 320, Height: 120}) {
		t.Fatalf("grown inner sizes = %v, want last {320 120}", innerSizes)
	}
	if outerSizes[len(outerSizes)-1] != (core.Size{Width: 320, Height: 120}) {
		t.Fatalf("grown outer sizes = %v, want last {320 120}", outerSizes)
	}
}
