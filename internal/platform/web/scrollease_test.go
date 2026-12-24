//go:build js && wasm

package web

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// An animated scroll whose target moves each frame, as a list's does while rows on the way are measured, still arrives soon after the last move, and ends once.
func TestAnAnimatedScrollKeepsGoingAsItsTargetMoves(t *testing.T) {
	var ends int
	s, mount := mountTestApp(t, "nsgo-scroll-retarget", 200, 300, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(300)},
			OnScrollEnd: func(core.ScrollEvent) { ends++ },
			Children:    []core.Node{core.View{Style: core.Style{Height: core.Pt(20000)}}}}
	})
	v := waitViewByTestID(t, s, mount, "scroll")
	time.Sleep(200 * time.Millisecond)
	to := driver.Points(10000)
	for range 30 {
		to += 10
		s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: to}, Animated: true}}})
		time.Sleep(16 * time.Millisecond)
	}
	if at := v.offset().Y; at < 5000 {
		t.Errorf("half a second on, the scroll is at %v on its way to %v", at, to)
	}
	time.Sleep(600 * time.Millisecond)
	if at := v.offset().Y; at != to {
		t.Errorf("the scroll rests at %v, want %v", at, to)
	}
	if ends != 1 {
		t.Errorf("the scroll ended %d times, want once", ends)
	}
}

// Content added above a view that was told to scroll, animated, to where it is already keeps what shows in place at once.
func TestAnchoringAfterAScrollThatMovedNothing(t *testing.T) {
	s, mount := mountTestApp(t, "nsgo-audit-anchor", 200, 300, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(300)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(2000)}}}}
	})
	v := waitViewByTestID(t, s, mount, "scroll")
	time.Sleep(200 * time.Millisecond)
	apply := func(items ...driver.MountItem) { s.mount(&driver.MountBatch{Items: items}) }
	apply(driver.MountItem{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: 1700}})
	time.Sleep(300 * time.Millisecond)
	apply(driver.MountItem{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: 1700}, Animated: true})
	time.Sleep(2 * time.Second)
	apply(
		driver.MountItem{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 200, Height: 2500}},
		driver.MountItem{Kind: driver.ItemScrollBy, ID: v.id, Point: driver.Point{Y: 500}},
	)
	if got := v.offset().Y; got != 2200 {
		t.Errorf("500 points added above left the view at %v, want 2200 at once", got)
	}
}
