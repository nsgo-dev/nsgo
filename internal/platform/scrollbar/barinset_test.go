package scrollbar

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A bar keeps within BarInset: its track runs between the insets along
// its axis, it sits in from the inset edge across it, and its strip takes
// no presses under the bars floating over the content.
func TestBarKeepsWithinItsInset(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600},
		BarInset: driver.Edges{Top: 50, Right: 10, Bottom: 50}}
	// The track is 200 long: the thumb takes half of it.
	thumb, ok := b.Thumb()
	want := driver.Bounds{Origin: driver.Point{X: 100 - 10 - Inset - Thickness, Y: 50}, Size: driver.Size{Width: Thickness, Height: 100}}
	if !ok || thumb != want {
		t.Fatalf("thumb = %v %v, want %v", thumb, ok, want)
	}
	rect, travel, ok := b.Indicator()
	want = driver.Bounds{Origin: driver.Point{X: 81, Y: 50 + IndicatorMargin}, Size: driver.Size{Width: Thickness, Height: 98}}
	if !ok || rect != want || travel != 98 {
		t.Fatalf("indicator = %v %v %v, want %v and 98", rect, travel, ok, want)
	}
	end := b
	end.Offset.Y = 300
	if thumb, _ := end.Thumb(); thumb.Origin.Y+thumb.Size.Height != 250 {
		t.Fatalf("thumb at the end ends at %v, want 250", thumb.Origin.Y+thumb.Size.Height)
	}
	if rect, _, _ := end.Indicator(); rect.Origin.Y+rect.Size.Height != 250-IndicatorMargin {
		t.Fatalf("indicator at the end ends at %v, want %v", rect.Origin.Y+rect.Size.Height, 250-IndicatorMargin)
	}
	// Dragging follows the shorter track: 100 of it for 300 of content.
	if got := b.Press(driver.Point{X: 85, Y: 60}).Offset(driver.Point{X: 85, Y: 110}); got.Y != 150 {
		t.Fatalf("dragging the thumb 50 scrolls to %v, want 150", got.Y)
	}
	if got := b.Press(driver.Point{X: 85, Y: 175}).Offset(driver.Point{X: 85, Y: 175}); got.Y != 225 {
		t.Fatalf("pressing the track below the thumb scrolls to %v, want 225", got.Y)
	}
	if got := b.PressIndicator(driver.Point{X: 85, Y: 60}).Offset(driver.Point{X: 85, Y: 109}); got.Y != 150 {
		t.Fatalf("dragging the indicator 49 scrolls to %v, want 150", got.Y)
	}
	for _, c := range []struct {
		at   driver.Point
		want bool
	}{{driver.Point{X: 85, Y: 100}, true}, {driver.Point{X: 95, Y: 100}, false}, {driver.Point{X: 85, Y: 20}, false}, {driver.Point{X: 85, Y: 290}, false}} {
		if got := b.OnEdge(c.at); got != c.want {
			t.Errorf("OnEdge(%v) = %v, want %v", c.at, got, c.want)
		}
	}
	// Insets that leave no room take the bar away.
	none := Bar{Frame: b.Frame, Content: b.Content, BarInset: driver.Edges{Top: 150, Bottom: 150}}
	if _, ok := none.Thumb(); ok {
		t.Error("a bar with no room has a thumb")
	}
	if _, _, ok := none.Indicator(); ok {
		t.Error("a bar with no room has an indicator")
	}
}

func TestHorizontalAndMirroredBarsKeepWithinTheirInset(t *testing.T) {
	h := Bar{Horizontal: true, Frame: driver.Size{Width: 300, Height: 100}, Content: driver.Size{Width: 600, Height: 100},
		BarInset: driver.Edges{Right: 40, Bottom: 30, Left: 20}}
	thumb, ok := h.Thumb()
	want := driver.Bounds{Origin: driver.Point{X: 20, Y: 100 - 30 - Inset - Thickness}, Size: driver.Size{Width: 120, Height: Thickness}}
	if !ok || thumb != want {
		t.Fatalf("horizontal thumb = %v %v, want %v", thumb, ok, want)
	}
	if !h.OnEdge(driver.Point{X: 100, Y: 65}) || h.OnEdge(driver.Point{X: 100, Y: 90}) || h.OnEdge(driver.Point{X: 290, Y: 65}) {
		t.Error("the horizontal strip is not along the inset bottom edge")
	}
	rtl := Bar{RTL: true, Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600},
		BarInset: driver.Edges{Left: 12}}
	if rect, _, ok := rtl.Indicator(); !ok || rect.Origin.X != 12+Inset {
		t.Fatalf("RTL indicator = %v %v, want X=%v", rect, ok, 12+Inset)
	}
	if rtl.OnEdge(driver.Point{X: 5, Y: 100}) || !rtl.OnEdge(driver.Point{X: 15, Y: 100}) {
		t.Error("the RTL strip is not along the inset left edge")
	}
}

func TestVirtualBarKeepsWithinItsInset(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600},
		VirtualTotal: 6000, BarInset: driver.Edges{Top: 50, Bottom: 50}}
	if thumb, ok := b.Thumb(); !ok || thumb.Origin.Y != 50 || thumb.Size.Height != MinLength {
		t.Fatalf("virtual thumb = %v %v, want at 50, %v long", thumb, ok, MinLength)
	}
	if rect, travel, ok := b.Indicator(); !ok || rect.Origin.Y != 50+IndicatorMargin || travel != 200-2*IndicatorMargin-rect.Size.Height {
		t.Fatalf("virtual indicator = %v %v %v", rect, travel, ok)
	}
}
