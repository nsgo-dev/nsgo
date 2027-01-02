package scrollbar

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInsetsScrollWithTheContent(t *testing.T) {
	c := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{ContentInset: driver.Edges{Top: 20, Bottom: 30}}}
	frame, content := driver.Size{Width: 100, Height: 200}, driver.Size{Width: 100, Height: 800}
	if got := Clamp(c, frame, content, driver.Point{Y: -50}); got.Y != -20 {
		t.Fatalf("clamped the start to %v, want -20", got.Y)
	}
	if got := Clamp(c, frame, content, driver.Point{Y: 900}); got.Y != 630 {
		t.Fatalf("clamped the end to %v, want 630", got.Y)
	}
	// The thumb spans the content and its insets: 850 points.
	b := Bar{Frame: frame, Content: content, Offset: driver.Point{Y: -20}, Inset: c.Behavior.ContentInset}
	if thumb, _ := b.Thumb(); thumb.Origin.Y != 0 {
		t.Fatalf("thumb at the inset's start at %v", thumb.Origin.Y)
	}
	if got := b.Press(driver.Point{X: 95, Y: 1}).Offset(driver.Point{X: 95, Y: 1000}); got.Y != 630 {
		t.Fatalf("dragging to the end scrolls to %v, want 630", got.Y)
	}
}

func TestRefreshingBoundsRetainRoomWithoutExtendingTheEnd(t *testing.T) {
	frame := driver.Size{Width: 100, Height: 200}
	for _, tc := range []struct {
		name       string
		height     driver.Points
		indicator  driver.Points
		horizontal bool
		wantTop    driver.Points
		wantEnd    driver.Points
	}{
		{name: "long", height: 800, wantTop: -76, wantEnd: 630},
		{name: "short", height: 100, wantTop: -76, wantEnd: -20},
		{name: "custom", height: 800, indicator: 80, wantTop: -100, wantEnd: 630},
		{name: "horizontal", height: 800, horizontal: true, wantTop: -20, wantEnd: 630},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &driver.ScrollConfig{Horizontal: tc.horizontal, Behavior: driver.ScrollBehavior{
				ContentInset: driver.Edges{Top: 20, Bottom: 30}, RefreshIndicator: tc.indicator,
			}}
			content := driver.Size{Width: 100, Height: tc.height}
			if got := ClampRefreshing(c, frame, content, driver.Point{X: -100, Y: -1000}, true); got != (driver.Point{Y: tc.wantTop}) {
				t.Fatalf("before start: %v, want {0 %v}", got, tc.wantTop)
			}
			if got := ClampRefreshing(c, frame, content, driver.Point{Y: 1000}, true); got.Y != tc.wantEnd {
				t.Fatalf("past end: %v, want %v", got.Y, tc.wantEnd)
			}
			if got := ClampRefreshing(c, frame, content, driver.Point{Y: -1000}, false); got.Y != -20 {
				t.Fatalf("not refreshing: %v, want -20", got.Y)
			}
			if got := KeepStart(RestInset(c, true), RestInset(c, true), driver.Point{Y: tc.wantTop}); got.Y != tc.wantTop {
				t.Fatalf("confirmation: %v, want %v", got.Y, tc.wantTop)
			}
			// A larger top inset keeps a view resting at its start there, with the refresh room above it.
			moved := *c
			moved.Behavior.ContentInset.Top += 10
			if got := KeepStart(RestInset(c, true), RestInset(&moved, true), driver.Point{Y: tc.wantTop}); got.Y != tc.wantTop-10 {
				t.Fatalf("inset change: %v, want %v", got.Y, tc.wantTop-10)
			}
		})
	}
}

func TestWheelsSettleOnSnapPoints(t *testing.T) {
	c := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{Paging: true}}
	frame, content := driver.Size{Width: 100, Height: 200}, driver.Size{Width: 100, Height: 1000}
	var w Wheel
	now := time.Now()
	w.Turn(now, 48)
	w.Turn(now.Add(50*time.Millisecond), 48)
	if _, ok := w.Settled(now.Add(100 * time.Millisecond)); ok {
		t.Fatal("settled while turning")
	}
	v, ok := w.Settled(now.Add(250 * time.Millisecond))
	if !ok || v <= 0 || w.Turning() {
		t.Fatalf("settled %v %v", v, ok)
	}
	// A wheel turned down moves on to the next page.
	if to, ok := Settle(c, frame, content, driver.Point{Y: 96}, v); !ok || to.Y != 200 {
		t.Fatalf("settled at %v %v, want 200", to, ok)
	}
	// A released thumb settles at the nearest.
	if to, _ := Settle(c, frame, content, driver.Point{Y: 260}, 0); to.Y != 200 {
		t.Fatalf("released at %v, want 200", to)
	}
	if _, ok := Settle(&driver.ScrollConfig{}, frame, content, driver.Point{Y: 96}, v); ok {
		t.Fatal("a free view snapped")
	}
}

func TestThumbFollowsTheOffset(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 200}, Content: driver.Size{Width: 100, Height: 800}}
	thumb, ok := b.Thumb()
	want := driver.Bounds{Origin: driver.Point{X: 91}, Size: driver.Size{Width: Thickness, Height: 50}}
	if !ok || thumb != want {
		t.Fatalf("thumb = %v %v, want %v", thumb, ok, want)
	}
	b.Offset.Y = 600
	if thumb, _ := b.Thumb(); thumb.Origin.Y != 150 {
		t.Fatalf("thumb at the end starts at %v, want 150", thumb.Origin.Y)
	}
	if _, ok := (Bar{Frame: b.Frame, Content: b.Frame}).Thumb(); ok {
		t.Fatal("content that fits has a thumb")
	}
}

func TestContainsTheStripAlongTheEdge(t *testing.T) {
	b := Bar{Horizontal: true, Frame: driver.Size{Width: 200, Height: 100}, Content: driver.Size{Width: 400, Height: 100}}
	if !b.Contains(driver.Point{X: 150, Y: 95}) || b.Contains(driver.Point{X: 150, Y: 50}) || b.Contains(driver.Point{X: 250, Y: 95}) {
		t.Fatal("the bar's strip is not its bottom edge")
	}
}

func TestShortViewNarrowsTheGrabStrip(t *testing.T) {
	// A 23-point row of tabs that overflows: the strip is a third of it, not Grab.
	b := Bar{Horizontal: true, Frame: driver.Size{Width: 300, Height: 23}, Content: driver.Size{Width: 1200, Height: 23}}
	if got, want := b.GrabWidth(), driver.Points(23)/3; got != want {
		t.Fatalf("grab width = %v, want %v", got, want)
	}
	if !b.Contains(driver.Point{X: 10, Y: 19}) {
		t.Error("the strip misses the indicator 4 points above the edge")
	}
	if b.Contains(driver.Point{X: 10, Y: 14}) {
		t.Error("the strip takes presses above the short view's bottom third")
	}
	// A view at least three times Grab across keeps the whole strip.
	tall := Bar{Frame: driver.Size{Width: 36, Height: 200}, Content: driver.Size{Width: 36, Height: 800}}
	if got := tall.GrabWidth(); got != Grab {
		t.Fatalf("grab width = %v, want %v", got, Grab)
	}
	if !tall.OnEdge(driver.Point{X: 36 - Grab, Y: 10}) || tall.OnEdge(driver.Point{X: 36 - Grab - 1, Y: 10}) {
		t.Error("a 36-point view's strip is not Grab wide")
	}
}

func TestDragMovesTheContentByTheThumb(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 200}, Content: driver.Size{Width: 100, Height: 800}}
	d := b.Press(driver.Point{X: 95, Y: 10}) // on the thumb, 0 to 50
	// The thumb travels 150 for 600 of content.
	if got := d.Offset(driver.Point{X: 95, Y: 40}); got.Y != 120 {
		t.Fatalf("dragging 30 scrolls to %v, want 120", got.Y)
	}
	if got := d.Offset(driver.Point{X: 95, Y: 1000}); got.Y != 600 {
		t.Fatalf("dragging past the end scrolls to %v, want 600", got.Y)
	}
	// Off the thumb, it centers under the pointer.
	d = b.Press(driver.Point{X: 95, Y: 100})
	if got := d.Offset(driver.Point{X: 95, Y: 100}); got.Y != 300 {
		t.Fatalf("pressing the middle scrolls to %v, want 300", got.Y)
	}
}

func TestIndicatorIsMacOSs(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600}}
	rect, travel, ok := b.Indicator()
	// The track is 296 long, the thumb 148, and it starts a margin in.
	want := driver.Bounds{Origin: driver.Point{X: 91, Y: 2}, Size: driver.Size{Width: Thickness, Height: 148}}
	if !ok || rect != want || travel != 148 {
		t.Fatalf("indicator = %v %v %v, want %v and 148", rect, travel, ok, want)
	}
	b.Offset.Y = 300
	if rect, _, _ := b.Indicator(); rect.Origin.Y != 150 {
		t.Fatalf("indicator at the end starts at %v, want 150", rect.Origin.Y)
	}
	// Pulled past the start, it shrinks; long content stops at the minimum.
	b.Offset.Y = -40
	if rect, _, _ := b.Indicator(); rect.Size.Height >= 148 {
		t.Fatalf("pulled indicator is %v long, want shorter than 148", rect.Size.Height)
	}
	long := Bar{Frame: b.Frame, Content: driver.Size{Width: 100, Height: 1e6}}
	if rect, _, _ := long.Indicator(); rect.Size.Height != indicatorMin {
		t.Fatalf("indicator on long content is %v long, want %v", rect.Size.Height, indicatorMin)
	}
	if _, _, ok := (Bar{Frame: b.Frame, Content: b.Frame}).Indicator(); ok {
		t.Fatal("content that fits has an indicator")
	}
}

func TestIndicatorDragMovesTheContentByTheThumb(t *testing.T) {
	b := Bar{Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600}}
	d := b.PressIndicator(driver.Point{X: 95, Y: 10}) // on the thumb, 2 to 150
	// The thumb travels 148 for 300 of content.
	if got := d.Offset(driver.Point{X: 95, Y: 84}); got.Y != 150 {
		t.Fatalf("dragging 74 scrolls to %v, want 150", got.Y)
	}
	if got := d.Offset(driver.Point{X: 95, Y: 1000}); got.Y != 300 {
		t.Fatalf("dragging past the end scrolls to %v, want 300", got.Y)
	}
	// Off the thumb, it centers under the pointer, margin aside.
	d = b.PressIndicator(driver.Point{X: 95, Y: 150})
	if got := d.Offset(driver.Point{X: 95, Y: 150}); got.Y != 150 {
		t.Fatalf("pressing the middle scrolls to %v, want 150", got.Y)
	}
}

func TestVerticalBarMirrorsInRTL(t *testing.T) {
	b := Bar{RTL: true, Frame: driver.Size{Width: 100, Height: 300}, Content: driver.Size{Width: 100, Height: 600}}
	thumb, ok := b.Thumb()
	if !ok || thumb.Origin.X != Inset {
		t.Fatalf("RTL thumb = %v %v, want X=%v", thumb, ok, Inset)
	}
	ind, _, ok := b.Indicator()
	if !ok || ind.Origin.X != Inset {
		t.Fatalf("RTL indicator = %v %v, want X=%v", ind, ok, Inset)
	}
	if !b.Contains(driver.Point{X: 4, Y: 20}) {
		t.Fatal("RTL vertical bar does not contain left edge")
	}
	if b.Contains(driver.Point{X: 96, Y: 20}) {
		t.Fatal("RTL vertical bar still hits right edge")
	}
}

func TestVirtualBarIndicatorThumbAndDrag(t *testing.T) {
	// 1,000,000-row table (28,000,000 pt) shown through a 1,000,000 pt 1:1 window.
	b := Bar{
		Frame:         driver.Size{Width: 100, Height: 600},
		Content:       driver.Size{Width: 100, Height: 1_000_000},
		Offset:        driver.Point{Y: 500_000},
		VirtualTotal:  28_000_000,
		VirtualOrigin: 13_500_000,
	}
	ind, travel, ok := b.Indicator()
	if !ok || travel <= 0 {
		t.Fatalf("virtual indicator = %v %v %v, want visible", ind, travel, ok)
	}
	// Logical offset is 14,000,000 out of 27,999,400 (~50% down the track).
	mid := IndicatorMargin + travel/2
	if ind.Origin.Y < mid-1 || ind.Origin.Y > mid+1 {
		t.Fatalf("virtual indicator Y = %v, want near middle %v", ind.Origin.Y, mid)
	}
	if ind.Size.Height != indicatorMin {
		t.Fatalf("virtual indicator height = %v, want %v", ind.Size.Height, indicatorMin)
	}
	// Dragging the indicator to the bottom reaches the virtual end.
	d := b.PressIndicator(driver.Point{X: 95, Y: ind.Origin.Y + ind.Size.Height/2})
	got, isVirtual := d.VirtualOffset(driver.Point{X: 95, Y: 1000})
	if !isVirtual || got != 28_000_000-600 {
		t.Fatalf("VirtualOffset(bottom) = (%v, %v), want (%v, true)", got, isVirtual, 28_000_000-600)
	}
	// Dragging a classic Thumb() bar off-thumb centers under the pointer across the virtual range.
	td := b.Press(driver.Point{X: 95, Y: 300})
	got, isVirtual = td.VirtualOffset(driver.Point{X: 95, Y: 300})
	if !isVirtual || got < 13_900_000 || got > 14_100_000 {
		t.Fatalf("Thumb Press(middle) = (%v, %v), want near 14,000,000", got, isVirtual)
	}
	// Overscrolling at row 0 (VirtualOrigin == 0) shrinks the indicator like an ordinary scroll view.
	top := Bar{
		Frame:        driver.Size{Width: 100, Height: 300},
		Content:      driver.Size{Width: 100, Height: 600},
		Offset:       driver.Point{Y: -40},
		VirtualTotal: 600,
	}
	topInd, _, _ := top.Indicator()
	if topInd.Size.Height >= 148 {
		t.Fatalf("overscrolled virtual indicator height = %v, want < 148", topInd.Size.Height)
	}
}

func TestBarOnThumbAndOnIndicatorThumb(t *testing.T) {
	b := Bar{
		Frame:   driver.Size{Width: 200, Height: 200},
		Content: driver.Size{Width: 200, Height: 1000},
		Offset:  driver.Point{},
	}
	// Over content: neither thumb nor indicator thumb.
	if b.OnThumb(driver.Point{X: 50, Y: 10}, 4) || b.OnIndicatorThumb(driver.Point{X: 50, Y: 10}, 4) {
		t.Fatal("content point matched scroll bar thumb")
	}
	// Over the thumb near the top edge.
	if !b.OnThumb(driver.Point{X: 195, Y: 15}, 4) || !b.OnIndicatorThumb(driver.Point{X: 195, Y: 15}, 4) {
		t.Fatal("point over thumb did not match OnThumb / OnIndicatorThumb")
	}
	// Track below the thumb must not match OnThumb / OnIndicatorThumb.
	if b.OnThumb(driver.Point{X: 195, Y: 150}, 4) || b.OnIndicatorThumb(driver.Point{X: 195, Y: 150}, 4) {
		t.Fatal("point on track below thumb matched OnThumb / OnIndicatorThumb")
	}
}

func TestCustomIndicatorThicknessPreservesDragHitArea(t *testing.T) {
	base := Bar{
		Frame:   driver.Size{Width: 100, Height: 200},
		Content: driver.Size{Width: 100, Height: 1000},
	}

	// Default thickness (6 pt) is unchanged when Thickness is 0 or invalid.
	for _, invalid := range []driver.Points{0, -3, driver.Points(math.NaN()), driver.Points(math.Inf(1))} {
		b := base
		b.Thickness = invalid
		ind, _, ok := b.Indicator()
		if !ok || ind.Size.Width != Thickness || ind.Origin.X != 100-Inset-Thickness {
			t.Fatalf("Thickness=%v: ind=%+v ok=%v, want width=%v x=%v", invalid, ind, ok, Thickness, 100-Inset-Thickness)
		}
		if b.GrabWidth() != Grab {
			t.Fatalf("Thickness=%v: GrabWidth=%v, want %v", invalid, b.GrabWidth(), Grab)
		}
	}

	// Thinner thumb (5 pt) keeps the full 12 pt drag hit strip along the edge.
	thin := base
	thin.Thickness = 5
	ind, _, ok := thin.Indicator()
	if !ok || ind.Size.Width != 5 || ind.Origin.X != 100-Inset-5 {
		t.Fatalf("thin indicator = %+v ok=%v, want width=5 x=%v", ind, ok, 100-Inset-5)
	}
	if got := thin.GrabWidth(); got != Grab {
		t.Fatalf("thin GrabWidth = %v, want %v", got, Grab)
	}
	// X=89 is inside the 12 pt grab strip [88, 100] even though the 5 pt thumb starts at X=92.
	if !thin.OnEdge(driver.Point{X: 89, Y: 10}) || !thin.OnIndicatorThumb(driver.Point{X: 89, Y: 10}, 4) {
		t.Fatal("thinner indicator shrank its drag hit strip")
	}
	if thin.OnEdge(driver.Point{X: 87, Y: 10}) {
		t.Fatal("point outside 12 pt grab strip matched OnEdge")
	}

	// RTL vertical bar stays Inset from the left edge with custom thickness.
	rtl := thin
	rtl.RTL = true
	rtlInd, _, ok := rtl.Indicator()
	if !ok || rtlInd.Size.Width != 5 || rtlInd.Origin.X != Inset {
		t.Fatalf("RTL thin indicator = %+v ok=%v, want width=5 x=%v", rtlInd, ok, Inset)
	}
	if !rtl.OnEdge(driver.Point{X: 11, Y: 10}) || rtl.OnEdge(driver.Point{X: 13, Y: 10}) {
		t.Fatal("RTL thinner indicator grab strip mismatch")
	}

	// Horizontal bar applies custom thickness to height and keeps bottom grab strip.
	horiz := Bar{
		Horizontal: true,
		Frame:      driver.Size{Width: 200, Height: 100},
		Content:    driver.Size{Width: 1000, Height: 100},
		Thickness:  5,
	}
	hInd, _, ok := horiz.Indicator()
	if !ok || hInd.Size.Height != 5 || hInd.Origin.Y != 100-Inset-5 {
		t.Fatalf("horizontal thin indicator = %+v ok=%v, want height=5 y=%v", hInd, ok, 100-Inset-5)
	}
	if !horiz.OnEdge(driver.Point{X: 10, Y: 89}) || horiz.OnEdge(driver.Point{X: 10, Y: 87}) {
		t.Fatal("horizontal thinner indicator grab strip mismatch")
	}

	// Thicker thumb (> Grab-Inset) expands the grab strip to cover the drawn thumb, still capped at Frame/3.
	thick := base
	thick.Thickness = 12
	if got, want := thick.GrabWidth(), Inset+12; got != want {
		t.Fatalf("thick GrabWidth = %v, want %v", got, want)
	}
	short := Bar{Horizontal: true, Frame: driver.Size{Width: 300, Height: 24}, Content: driver.Size{Width: 1200, Height: 24}, Thickness: 12}
	if got, want := short.GrabWidth(), driver.Points(24)/3; got != want {
		t.Fatalf("short strip GrabWidth = %v, want %v", got, want)
	}
}

func TestIndicatorColorDefaultsAndCustom(t *testing.T) {
	if got, want := IndicatorBaseColor(0, false), driver.RGBA(0x000000, 0.45); got != want {
		t.Fatalf("default light base = %#x, want %#x", got, want)
	}
	if got, want := IndicatorBaseColor(0, true), driver.RGBA(0xffffff, 0.55); got != want {
		t.Fatalf("default dark base = %#x, want %#x", got, want)
	}
	if got, want := IndicatorColor(0, false, 0.5), driver.RGBA(0x000000, 0.45*0.5); got != want {
		t.Fatalf("default light faded = %#x, want %#x", got, want)
	}
	custom := driver.RGBA(0x000000, 0.28)
	if got := IndicatorBaseColor(custom, false); got != custom {
		t.Fatalf("custom light base = %#x, want %#x", got, custom)
	}
	if got := IndicatorBaseColor(custom, true); got != custom {
		t.Fatalf("custom dark base = %#x, want %#x", got, custom)
	}
	if got, want := IndicatorColor(custom, false, 0.5), custom.Faded(0.5); got != want {
		t.Fatalf("custom faded = %#x, want %#x", got, want)
	}
}
