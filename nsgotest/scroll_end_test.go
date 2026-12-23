package nsgotest_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestInstantScrollToEmitsOnScrollEndWhenOffsetChanges verifies that a
// non-animated Ref.ScrollTo or Ref.ScrollToEnd reports OnScrollEnd when the
// offset actually changes, and emits nothing when called again at the same
// offset.
func TestInstantScrollToEmitsOnScrollEndWhenOffsetChanges(t *testing.T) {
	var ref core.Ref
	var ends []core.Points
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{
			Ref:    &ref,
			TestID: "s",
			Style:  core.Style{Height: core.Pt(200)},
			OnScrollEnd: func(e core.ScrollEvent) {
				ends = append(ends, e.Offset.Y)
			},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}},
		}
	}, nsgotest.Size(300, 200))

	app.Post(func() { ref.ScrollTo(core.Point{Y: 120}, false) })
	app.Settle()
	if !slices.Equal(ends, []core.Points{120}) {
		t.Fatalf("ends after instant ScrollTo(120) = %v, want [120]", ends)
	}

	// Repeating the same offset changes nothing and emits no ScrollEnd.
	app.Post(func() { ref.ScrollTo(core.Point{Y: 120}, false) })
	app.Settle()
	if !slices.Equal(ends, []core.Points{120}) {
		t.Fatalf("ends after repeated ScrollTo(120) = %v, want [120]", ends)
	}

	// Instant ScrollToEnd moves to 800 and emits OnScrollEnd once.
	app.Post(func() { ref.ScrollToEnd(false) })
	app.Settle()
	if !slices.Equal(ends, []core.Points{120, 800}) {
		t.Fatalf("ends after instant ScrollToEnd = %v, want [120 800]", ends)
	}
}
