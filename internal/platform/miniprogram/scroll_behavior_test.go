package miniprogram

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func batchOps(t *testing.T, batch []any) [][]any {
	t.Helper()
	ops := make([][]any, 0, len(batch))
	for _, raw := range batch {
		op, ok := raw.([]any)
		if !ok {
			t.Fatalf("unexpected op %T: %#v", raw, raw)
		}
		ops = append(ops, op)
	}
	return ops
}

func TestMiniProgramScrollConfigFastDecelInsetAndSnapping(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindScroll},
		frame(1, 0, 0, 300, 400),
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{
				Paging:                  true, // overridden by SnapToInterval
				SnapToInterval:          150,
				SnapToAlignment:         driver.SnapStart,
				DisableIntervalMomentum: true,
				DecelerationRate:        driver.DecelerationFast,
				ContentInset:            driver.Edges{Top: 20, Right: 10, Bottom: 40, Left: 5},
			},
		}},
		{Kind: driver.ItemScrollContent, ID: 1, Size: driver.Size{Width: 300, Height: 1000}},
		{Kind: driver.ItemEvents, ID: 1, Events: 1<<driver.EventScroll | 1<<driver.EventScrollDragEnd | 1<<driver.EventScrollEnd},
	}})

	ops := batchOps(t, h.batches[len(h.batches)-1])
	var sc map[string]any
	for _, op := range ops {
		if op[0] == "sc" {
			sc = op[2].(map[string]any)
		}
	}
	if sc == nil {
		t.Fatal("missing sc op")
	}
	if sc["paging"] != false {
		t.Errorf("paging = %v, want false when SnapToInterval is active", sc["paging"])
	}
	if sc["fast"] != true {
		t.Errorf("fast = %v, want true for DecelerationFast", sc["fast"])
	}
	if sc["snap"] != true {
		t.Errorf("snap = %v, want true", sc["snap"])
	}
	if got, _ := json.Marshal(sc["in"]); string(got) != "[20,10,40,5]" {
		t.Errorf("in = %s, want [20,10,40,5]", got)
	}

	// Resting offset starts at (-Left, -Top).
	if got := m.view(1).offset; got != (driver.Point{X: -5, Y: -20}) {
		t.Fatalf("initial offset = %+v, want {-5 -20}", got)
	}

	// ItemScrollTo shifts by +ContentInset in op "so".
	h.batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{X: 0, Y: 100}, Animated: true},
	}})
	ops = batchOps(t, h.batches[len(h.batches)-1])
	if len(ops) != 1 || ops[0][0] != "so" || ops[0][2] != float64(5) || ops[0][3] != float64(120) || ops[0][4] != true {
		t.Fatalf("ScrollTo op = %v, want [so 1 5 120 true]", ops)
	}

	// nativeScrolled translates render-layer scrollTop (120) back to UIKit contentOffset (100).
	h.events = nil
	m.nativeScrolled(1, driver.Point{X: 5, Y: 120})
	if m.view(1).offset != (driver.Point{X: 0, Y: 100}) {
		t.Fatalf("offset after nativeScrolled = %+v, want {0 100}", m.view(1).offset)
	}
	if len(h.events) != 1 || h.events[0].Point != (driver.Point{X: 0, Y: 100}) {
		t.Fatalf("EventScroll = %+v, want offset {0 100}", h.events)
	}

	// Fast fling with DisableIntervalMomentum steps one interval (100 -> 150),
	// emitting op "so" at 150 + top inset (170).
	h.batches = nil
	m.scrollDragEnd(1, driver.Point{Y: 2.5}) // 2.5 pt/ms fast fling
	ops = batchOps(t, h.batches[len(h.batches)-1])
	if len(ops) != 1 || ops[0][0] != "so" || ops[0][3] != float64(170) || ops[0][4] != true {
		t.Fatalf("DisableIntervalMomentum snap op = %v, want [so 1 5 170 true]", ops)
	}

	// Settling scrollend after Go-driven snap does not re-emit "so".
	h.batches = nil
	m.scrollPhase(1, driver.EventScrollEnd)
	if len(h.batches) != 0 {
		t.Fatalf("scrollend after snap emitted extra ops: %v", h.batches[0])
	}

	// Without DisableIntervalMomentum, a fast fling projects forward via SnapTarget.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{
				SnapToInterval: 150,
				ContentInset:   driver.Edges{Top: 20, Bottom: 40},
			},
		}},
	}})
	m.nativeScrolled(1, driver.Point{X: 0, Y: 120}) // contentOffset Y=100
	h.batches = nil
	m.scrollDragEnd(1, driver.Point{Y: 3.0}) // projected ~100 + 300 = 400 -> snaps to 450 (+20 = 470)
	ops = batchOps(t, h.batches[len(h.batches)-1])
	if len(ops) != 1 || ops[0][0] != "so" || ops[0][3] != float64(470) {
		t.Fatalf("momentum snap op = %v, want target 470", ops)
	}

	// Changing ContentInset while scrolled emits compensating op "so" to preserve contentOffset.
	m.nativeScrolled(1, driver.Point{X: 0, Y: 220}) // contentOffset Y=200 with Top=20
	h.batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{
				ContentInset: driver.Edges{Top: 50},
			},
		}},
	}})
	ops = batchOps(t, h.batches[len(h.batches)-1])
	foundSO := false
	for _, op := range ops {
		if op[0] == "so" && op[3] == float64(250) {
			foundSO = true
		}
	}
	if !foundSO {
		t.Fatalf("changing ContentInset while scrolled did not compensate so: %v", ops)
	}
}

func TestMiniProgramPageKeyboardDismissAndPersistTaps(t *testing.T) {
	setup := func(dismiss driver.KeyboardDismissMode, taps driver.KeyboardTaps) (*mounter, *fakeHost) {
		h := &fakeHost{}
		m := newMounter(h)
		m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
			{Kind: driver.ItemCreate, ID: 3, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 4, View: driver.KindInput},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemInsert, ID: 3, Parent: 2},
			{Kind: driver.ItemInsert, ID: 4, Parent: 2},
			frame(1, 0, 0, 300, 400),
			frame(2, 0, 0, 300, 400),
			frame(3, 0, 0, 300, 80),
			frame(4, 0, 100, 300, 40),
			{Kind: driver.ItemEvents, ID: 3, Events: 1 << driver.EventPress},
			{Kind: driver.ItemInput, ID: 4, Payload: &driver.InputConfig{}},
			{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{
				Behavior: driver.ScrollBehavior{
					KeyboardDismissMode:       dismiss,
					KeyboardShouldPersistTaps: taps,
				},
			}},
			{Kind: driver.ItemFocus, ID: 4},
		}})
		return m, h
	}

	dismissCount := func(h *fakeHost) int {
		n := 0
		for _, kind := range h.services {
			if kind == driver.ItemDismissKeyboard {
				n++
			}
		}
		return n
	}
	tapAt := func(m *mounter, seq int, x, y driver.Points) {
		m.touch(1, seq, driver.GestureBegan, at(1, x, y), at(1, x, y), 0)
		m.touch(1, seq+1, driver.GestureEnded, at(1, x, y), nil, 20*time.Millisecond)
	}

	// KeyboardDismissOnDrag dismisses on dragstart; None does not.
	m, h := setup(1, driver.KeyboardTapsNever)
	m.scrollPhase(2, driver.EventScrollDragStart)
	if got := dismissCount(h); got != 1 {
		t.Fatalf("OnDrag dismisses = %d, want 1", got)
	}

	m, h = setup(0, driver.KeyboardTapsNever)
	m.scrollPhase(2, driver.EventScrollDragStart)
	if got := dismissCount(h); got != 0 {
		t.Fatalf("None drag dismisses = %d, want 0", got)
	}

	// KeyboardTapsNever: dismisses on button tap and empty space, never on input.
	tapAt(m, 10, 50, 40) // button
	if got := dismissCount(h); got != 1 {
		t.Fatalf("Never button tap dismisses = %d, want 1", got)
	}
	h.services = nil
	tapAt(m, 20, 50, 200) // empty space
	if got := dismissCount(h); got != 1 {
		t.Fatalf("Never empty tap dismisses = %d, want 1", got)
	}
	h.services = nil
	tapAt(m, 30, 50, 120) // input
	if got := dismissCount(h); got != 0 {
		t.Fatalf("Never input tap dismisses = %d, want 0", got)
	}

	// KeyboardTapsHandled: sets hk:true on input, keeps keyboard on button, dismisses on empty space.
	m, h = setup(0, driver.KeyboardTapsHandled)
	var hasHK bool
	for _, batch := range h.batches {
		raw, _ := json.Marshal(batch)
		if strings.Contains(string(raw), `"hk":true`) {
			hasHK = true
		}
	}
	if !hasHK {
		t.Fatal("KeyboardTapsHandled did not emit hold-keyboard (hk:true) on input")
	}
	h.services = nil
	tapAt(m, 10, 50, 40) // handled button
	if got := dismissCount(h); got != 0 {
		t.Fatalf("Handled button tap dismisses = %d, want 0", got)
	}
	tapAt(m, 20, 50, 200) // unhandled empty space
	if got := dismissCount(h); got != 1 {
		t.Fatalf("Handled empty tap dismisses = %d, want 1", got)
	}

	// KeyboardTapsAlways: never dismisses inside scroll view.
	m, h = setup(0, driver.KeyboardTapsAlways)
	h.services = nil
	tapAt(m, 10, 50, 40)
	tapAt(m, 20, 50, 200)
	if got := dismissCount(h); got != 0 {
		t.Fatalf("Always tap dismisses = %d, want 0", got)
	}
}

func TestScreenContentInsetBoundsSnapAndRefresh(t *testing.T) {
	in := driver.Edges{Top: 30, Right: 10, Bottom: 50, Left: 15}
	m, h, si := scrolling(driver.ScrollBehavior{
		ContentInset:   in,
		SnapToInterval: 200,
	})
	v := m.view(1)
	if v.offset != (driver.Point{X: -15, Y: -30}) {
		t.Fatalf("initial offset = %+v, want {-15 -30}", v.offset)
	}
	if got, want := si.start(v), (driver.Point{X: -15, Y: -30}); got != want {
		t.Fatalf("start = %+v, want %+v", got, want)
	}
	// height=2000, frame=600, bottom=50 -> end Y = 1450; width=375, frame=375, right=10 -> end X = 10.
	if got, want := si.limit(v), (driver.Point{X: 10, Y: 1450}); got != want {
		t.Fatalf("limit = %+v, want %+v", got, want)
	}

	// ScrollTo clamps within [-30, 1450].
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: 5000}},
	}})
	si.step(0)
	if v.offset.Y != 1450 {
		t.Fatalf("clamped end offset = %v, want 1450", v.offset.Y)
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: -500}},
	}})
	si.step(16 * time.Millisecond)
	if v.offset.Y != -30 {
		t.Fatalf("clamped start offset = %v, want -30", v.offset.Y)
	}

	// Pull-to-refresh triggers past -in.Top - refreshPull and holds at -in.Top - refreshHold.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
			Refreshable: true,
			Behavior:    driver.ScrollBehavior{ContentInset: in},
		}},
	}})
	h.events = nil
	si.touch(driver.GestureBegan, at(1, 100, 100), at(1, 100, 100), 0)
	si.touch(driver.GestureChanged, at(1, 100, 400), at(1, 100, 400), 500*time.Millisecond)
	si.touch(driver.GestureEnded, at(1, 100, 400), nil, time.Second)
	if !slices.Contains(kinds(h.events), driver.EventRefresh) {
		t.Fatalf("pull with ContentInset sent no EventRefresh: %v", kinds(h.events))
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
			Refreshable: true,
			Refreshing:  true,
			Behavior:    driver.ScrollBehavior{ContentInset: in},
		}},
	}})
	settle(si, time.Second)
	if v.offset.Y != -30-refreshHold {
		t.Fatalf("refreshing offset with ContentInset = %v, want %v", v.offset.Y, -30-refreshHold)
	}
}

func TestScreenKeyboardDismissAndPersistTaps(t *testing.T) {
	setup := func(dismiss driver.KeyboardDismissMode, taps driver.KeyboardTaps) (*mounter, *screenInput, *[]string) {
		var log []string
		h := &fakeHost{}
		m := newMounter(h)
		m.emitOps = false
		m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindScroll},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 3, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 4, View: driver.KindInput},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemInsert, ID: 3, Parent: 2},
			{Kind: driver.ItemInsert, ID: 4, Parent: 2},
			frame(1, 0, 0, 300, 400),
			frame(2, 0, 0, 300, 1200),
			frame(3, 0, 0, 300, 80),
			frame(4, 0, 100, 300, 40),
			{Kind: driver.ItemEvents, ID: 3, Events: 1 << driver.EventPress},
			{Kind: driver.ItemInput, ID: 4, Payload: &driver.InputConfig{}},
			{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
				Behavior: driver.ScrollBehavior{
					KeyboardDismissMode:       dismiss,
					KeyboardShouldPersistTaps: taps,
				},
			}},
			{Kind: driver.ItemScrollContent, ID: 1, Size: driver.Size{Width: 300, Height: 1200}},
			{Kind: driver.ItemFocus, ID: 4},
		}})
		in := newScreenInput(m)
		in.dismissKeyboard = func() { log = append(log, "dismiss") }
		return m, in, &log
	}

	// Drag dismisses for OnDrag and Interactive, not None.
	_, in, log := setup(1, driver.KeyboardTapsAlways)
	in.touch(driver.GestureBegan, at(1, 50, 300), at(1, 50, 300), 0)
	in.touch(driver.GestureChanged, at(1, 50, 200), at(1, 50, 200), 16*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 200), nil, 32*time.Millisecond)
	if !slices.Equal(*log, []string{"dismiss"}) {
		t.Fatalf("OnDrag log = %v, want [dismiss]", *log)
	}

	_, in, log = setup(0, driver.KeyboardTapsAlways)
	in.touch(driver.GestureBegan, at(1, 50, 300), at(1, 50, 300), 0)
	in.touch(driver.GestureChanged, at(1, 50, 200), at(1, 50, 200), 16*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 200), nil, 32*time.Millisecond)
	if len(*log) != 0 {
		t.Fatalf("None drag log = %v, want empty", *log)
	}

	// KeyboardTapsNever: button and empty dismiss, input and long press do not.
	_, in, log = setup(0, driver.KeyboardTapsNever)
	in.touch(driver.GestureBegan, at(1, 50, 40), at(1, 50, 40), 0)
	in.touch(driver.GestureEnded, at(1, 50, 40), nil, 20*time.Millisecond)
	if !slices.Equal(*log, []string{"dismiss"}) {
		t.Fatalf("Never button tap = %v, want [dismiss]", *log)
	}
	*log = nil
	in.touch(driver.GestureBegan, at(1, 50, 250), at(1, 50, 250), 100*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 250), nil, 120*time.Millisecond)
	if !slices.Equal(*log, []string{"dismiss"}) {
		t.Fatalf("Never empty tap = %v, want [dismiss]", *log)
	}
	*log = nil
	in.touch(driver.GestureBegan, at(1, 50, 120), at(1, 50, 120), 200*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 120), nil, 220*time.Millisecond)
	if len(*log) != 0 {
		t.Fatalf("Never input tap = %v, want empty", *log)
	}

	// KeyboardTapsHandled: button keeps keyboard, empty dismisses.
	_, in, log = setup(0, driver.KeyboardTapsHandled)
	in.touch(driver.GestureBegan, at(1, 50, 40), at(1, 50, 40), 0)
	in.touch(driver.GestureEnded, at(1, 50, 40), nil, 20*time.Millisecond)
	if len(*log) != 0 {
		t.Fatalf("Handled button tap = %v, want empty", *log)
	}
	in.touch(driver.GestureBegan, at(1, 50, 250), at(1, 50, 250), 100*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 250), nil, 120*time.Millisecond)
	if !slices.Equal(*log, []string{"dismiss"}) {
		t.Fatalf("Handled empty tap = %v, want [dismiss]", *log)
	}

	// KeyboardTapsAlways: never dismisses.
	_, in, log = setup(0, driver.KeyboardTapsAlways)
	in.touch(driver.GestureBegan, at(1, 50, 40), at(1, 50, 40), 0)
	in.touch(driver.GestureEnded, at(1, 50, 40), nil, 20*time.Millisecond)
	in.touch(driver.GestureBegan, at(1, 50, 250), at(1, 50, 250), 100*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 50, 250), nil, 120*time.Millisecond)
	if len(*log) != 0 {
		t.Fatalf("Always taps = %v, want empty", *log)
	}
}
