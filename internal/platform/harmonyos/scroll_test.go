package harmonyos

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHarmonyFriction(t *testing.T) {
	if got := harmonyFriction(nil); got != 0 {
		t.Fatalf("nil behavior friction = %v, want 0", got)
	}
	if got := harmonyFriction(&driver.ScrollBehavior{}); got != 0 {
		t.Fatalf("default behavior friction = %v, want 0 (ArkUI default)", got)
	}
	normal := harmonyFriction(&driver.ScrollBehavior{DecelerationRate: driver.DecelerationNormal})
	if math.Abs(normal-defaultArkUIFriction) > 1e-6 {
		t.Fatalf("DecelerationNormal friction = %v, want %v", normal, defaultArkUIFriction)
	}
	fast := harmonyFriction(&driver.ScrollBehavior{DecelerationRate: driver.DecelerationFast})
	wantFast := defaultArkUIFriction * math.Log(float64(driver.DecelerationFast)) / math.Log(float64(driver.DecelerationNormal))
	if math.Abs(fast-wantFast) > 1e-5 || fast <= normal*4 {
		t.Fatalf("DecelerationFast friction = %v, want %v", fast, wantFast)
	}
	snapDefault := harmonyFriction(&driver.ScrollBehavior{SnapToInterval: 100})
	if math.Abs(snapDefault-wantFast) > 1e-5 {
		t.Fatalf("snapping default friction = %v, want %v", snapDefault, wantFast)
	}
	mid := harmonyFriction(&driver.ScrollBehavior{DecelerationRate: 0.995})
	if !(mid > normal && mid < fast) {
		t.Fatalf("intermediate friction = %v, want between %v and %v", mid, normal, fast)
	}
}

func TestHarmonySnapPoints(t *testing.T) {
	vp := driver.Size{Width: 300, Height: 400}
	content := driver.Size{Width: 1000, Height: 1000}

	// Pure viewport paging uses ArkUI enablePaging, not custom snap points.
	paging := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{Paging: true}}
	if !harmonyPaging(paging) {
		t.Fatal("pure Paging should enable ArkUI enablePaging")
	}
	if pts := harmonySnapPoints(paging, vp, content); len(pts) != 0 {
		t.Fatalf("pure Paging snap points = %v, want none", pts)
	}

	// SnapToInterval with SnapCenter aligns against ScrollBehavior.SnapPoints and
	// shifts past the leading ContentInset.
	interval := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{
		Paging:          true, // overridden by SnapToInterval
		SnapToInterval:  150,
		SnapToAlignment: driver.SnapCenter,
		ContentInset:    driver.Edges{Top: 20, Bottom: 40},
	}}
	if harmonyPaging(interval) {
		t.Fatal("custom SnapToInterval should disable ArkUI enablePaging")
	}
	wantRaw := interval.Behavior.SnapPoints(400, 1040)
	got := harmonySnapPoints(interval, vp, content)
	var want []driver.Points
	for _, p := range wantRaw {
		at := max(p+20, 0)
		if len(want) == 0 || at > want[len(want)-1]+0.01 {
			want = append(want, at)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("SnapToInterval points = %v, want %v", got, want)
	}
	if s := harmonySnapPointsJSON(interval, vp, content); s == "" || s[0] != '[' || s[len(s)-1] != ']' {
		t.Fatalf("harmonySnapPointsJSON = %q", s)
	}

	// Horizontal SnapToOffsets sorts, clamps, deduplicates and shifts by Left inset.
	offsets := &driver.ScrollConfig{
		Horizontal: true,
		Behavior: driver.ScrollBehavior{
			SnapToOffsets: []driver.Points{500, 0, -10, 200, 200, 9999},
			ContentInset:  driver.Edges{Left: 16, Right: 24},
		},
	}
	// Limit = 1000 + 24 - 300 = 724; clamped offsets = [0, 0, 200, 200, 500, 724]
	// Shifted by +16 and deduplicated = [16, 216, 516, 740].
	if got := harmonySnapPoints(offsets, vp, content); !slices.Equal(got, []driver.Points{16, 216, 516, 740}) {
		t.Fatalf("horizontal SnapToOffsets = %v, want [16 216 516 740]", got)
	}

	// Zooming scroll views do not snap.
	zooming := &driver.ScrollConfig{
		MinZoomScale: 1,
		MaxZoomScale: 3,
		Behavior:     driver.ScrollBehavior{SnapToInterval: 100},
	}
	if pts := harmonySnapPoints(zooming, vp, content); len(pts) != 0 {
		t.Fatalf("zooming snap points = %v, want none", pts)
	}
}

func TestHarmonyTouchSceneContentInsetAndRefresh(t *testing.T) {
	items := slices.Concat(
		box(1, 0, driver.KindView, 0, 0, 300, 400, 0),
		box(2, 1, driver.KindScroll, 0, 0, 300, 400, 0),
		box(3, 2, driver.KindView, 0, 0, 300, 80, pressEvents),
		scrollItems(2, 800, driver.ScrollConfig{
			Refreshable: true,
			Behavior:    driver.ScrollBehavior{ContentInset: driver.Edges{Top: 30, Bottom: 20}},
		}),
	)
	r := newRig(t, items...)

	// ContentInset puts the resting scroll offset at -Top so child y=0..80 sits at page y=30..110.
	if got := r.in.scene.nodes[2].offset; got != (driver.Point{Y: -30}) {
		t.Fatalf("initial inset offset = %+v, want {0 -30}", got)
	}
	r.tap(50, 15) // inside top inset, above child
	if ids := r.ids(driver.EventPress); len(ids) != 0 {
		t.Fatalf("tap in top inset pressed %v, want none", ids)
	}
	r.tap(50, 50) // lands on child shifted down by 30
	if ids := r.ids(driver.EventPress); !slices.Equal(ids, []driver.NodeID{3}) {
		t.Fatalf("tap on inset child pressed %v, want [3]", ids)
	}

	// Pulling down from resting offset -30 triggers refresh.
	r.finger(0, driver.GestureBegan, 50, 100)
	r.finger(0, driver.GestureChanged, 50, 180)
	r.finger(0, driver.GestureEnded, 50, 180)
	if !slices.Equal(r.refreshed, []driver.NodeID{2}) {
		t.Fatalf("pull with ContentInset refreshed %v, want [2]", r.refreshed)
	}
}

func TestHarmonyKeyboardShouldPersistTaps(t *testing.T) {
	setup := func(taps driver.KeyboardTaps) (*rig, *[]string) {
		var order []string
		items := slices.Concat(
			box(1, 0, driver.KindView, 0, 0, 300, 400, 0),
			box(2, 1, driver.KindScroll, 0, 0, 300, 400, 0),
			box(3, 2, driver.KindView, 0, 0, 300, 400, 0),
			box(4, 3, driver.KindView, 0, 0, 300, 80, pressEvents),
			box(5, 3, driver.KindInput, 0, 100, 300, 40, 0),
			scrollItems(2, 800, driver.ScrollConfig{Behavior: driver.ScrollBehavior{KeyboardShouldPersistTaps: taps}}),
		)
		r := newRig(t, items...)
		origSend := r.in.send
		r.in.send = func(ev driver.Event) {
			if ev.Kind == driver.EventPress {
				order = append(order, "press")
			}
			origSend(ev)
		}
		r.in.dismissKeyboard = func() { order = append(order, "dismiss") }
		return r, &order
	}

	// Never: dismisses on button tap (before EventPress) and on empty space, never on input or long press.
	r, order := setup(driver.KeyboardTapsNever)
	r.tap(50, 40) // button
	if !slices.Equal(*order, []string{"dismiss", "press"}) {
		t.Fatalf("Never button tap = %v, want [dismiss press]", *order)
	}
	*order = nil
	r.tap(50, 200) // empty space
	if !slices.Equal(*order, []string{"dismiss"}) {
		t.Fatalf("Never empty tap = %v, want [dismiss]", *order)
	}
	*order = nil
	r.tap(50, 120) // input
	if len(*order) != 0 {
		t.Fatalf("Never input tap = %v, want none", *order)
	}
	// Long press dismisses nothing.
	*order = nil
	r.finger(0, driver.GestureBegan, 50, 40)
	r.wait(longPressDelay + 10*time.Millisecond)
	r.finger(0, driver.GestureEnded, 50, 40)
	if len(*order) != 0 {
		t.Fatalf("Never long press = %v, want none", *order)
	}

	// Handled: preserves on button tap, dismisses on empty space.
	r, order = setup(driver.KeyboardTapsHandled)
	r.tap(50, 40)
	if !slices.Equal(*order, []string{"press"}) {
		t.Fatalf("Handled button tap = %v, want [press]", *order)
	}
	*order = nil
	r.tap(50, 200)
	if !slices.Equal(*order, []string{"dismiss"}) {
		t.Fatalf("Handled empty tap = %v, want [dismiss]", *order)
	}

	// Always: preserves on both button and empty space.
	r, order = setup(driver.KeyboardTapsAlways)
	r.tap(50, 40)
	r.tap(50, 200)
	if !slices.Equal(*order, []string{"press"}) {
		t.Fatalf("Always taps = %v, want [press]", *order)
	}

	// Nested scroll views: innermost scroll view decides.
	var dismissed int
	nested := slices.Concat(
		box(1, 0, driver.KindView, 0, 0, 300, 400, 0),
		box(2, 1, driver.KindScroll, 0, 0, 300, 400, 0),
		box(3, 2, driver.KindScroll, 0, 0, 300, 200, 0),
		box(4, 3, driver.KindView, 0, 0, 300, 200, 0),
		scrollItems(2, 800, driver.ScrollConfig{Behavior: driver.ScrollBehavior{KeyboardShouldPersistTaps: driver.KeyboardTapsNever}}),
		scrollItems(3, 400, driver.ScrollConfig{Behavior: driver.ScrollBehavior{KeyboardShouldPersistTaps: driver.KeyboardTapsAlways}}),
	)
	nr := newRig(t, nested...)
	nr.in.dismissKeyboard = func() { dismissed++ }
	nr.tap(50, 50) // inside inner Always scroll
	if dismissed != 0 {
		t.Fatalf("inner Always scroll dismissed %d times, want 0", dismissed)
	}
	nr.tap(50, 300) // inside outer Never scroll
	if dismissed != 1 {
		t.Fatalf("outer Never scroll dismissed %d times, want 1", dismissed)
	}
}
