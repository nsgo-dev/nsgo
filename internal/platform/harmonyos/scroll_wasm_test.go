//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMounterScrollBehaviorOpsAndRecompute(t *testing.T) {
	var emitted [][]any
	s := &surface{submitFn: func(ops []byte) {
		var batch [][]any
		if err := json.Unmarshal(ops, &batch); err != nil {
			t.Fatal(err)
		}
		emitted = append(emitted, batch...)
	}}
	m := newMounter(s)
	m.mount(&driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindScroll},
			{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 400}}},
			{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{
				Behavior: driver.ScrollBehavior{
					SnapToInterval:   150,
					SnapToAlignment:  driver.SnapStart,
					DecelerationRate: driver.DecelerationFast,
					ContentInset:     driver.Edges{Top: 20, Right: 10, Bottom: 30, Left: 5},
				},
			}},
			{Kind: driver.ItemScrollContent, ID: 1, Size: driver.Size{Width: 300, Height: 1000}},
		},
	})

	// ItemScrollContent recomputes SnapPoints now that content height is known.
	var lastSC []any
	for _, op := range emitted {
		if len(op) > 0 && op[0] == "sc" {
			lastSC = op
		}
	}
	if len(lastSC) != 19 {
		t.Fatalf("last sc op = %v (len %d), want len 19", lastSC, len(lastSC))
	}
	if lastSC[12] != false {
		t.Errorf("paging = %v, want false when SnapToInterval is active", lastSC[12])
	}
	wantFriction := defaultArkUIFriction * math.Log(float64(driver.DecelerationFast)) / math.Log(float64(driver.DecelerationNormal))
	if got := lastSC[13].(float64); math.Abs(got-wantFriction) > 0.02 {
		t.Errorf("friction = %v, want ~%v", got, wantFriction)
	}
	if lastSC[14] != float64(20) || lastSC[15] != float64(10) || lastSC[16] != float64(30) || lastSC[17] != float64(5) {
		t.Errorf("insets = %v, want [20 10 30 5]", lastSC[14:18])
	}
	// Limit = 1000 + 30 - 400 = 630; SnapPoints(400, 1030) = [0, 150, 300, 450, 600, 630]; +20 = [20, 170, 320, 470, 620, 650].
	if got, want := lastSC[18].(string), "[20,170,320,470,620,650]"; got != want {
		t.Errorf("snapPoints = %q, want %q", got, want)
	}
}

func TestMounterKeyboardDismissOnDrag(t *testing.T) {
	var dismissed int
	s := &surface{dispatchFn: func(driver.Event) {}, submitFn: func([]byte) {}}
	m := newMounter(s)
	m.dismissFn = func() { dismissed++ }
	m.mount(&driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
			{Kind: driver.ItemCreate, ID: 3, View: driver.KindInput},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemInsert, ID: 3, Parent: 2},
			{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{
				Behavior: driver.ScrollBehavior{KeyboardDismissMode: 1},
			}},
			{Kind: driver.ItemFocus, ID: 3},
		},
	})
	m.dragStarted(2)
	if dismissed != 1 {
		t.Fatalf("KeyboardDismissOnDrag dismissed %d times, want 1", dismissed)
	}

	// Interactive also dismisses on drag start.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{KeyboardDismissMode: 2},
		}},
	}})
	m.dragStarted(2)
	if dismissed != 2 {
		t.Fatalf("KeyboardDismissInteractive dismissed %d times, want 2", dismissed)
	}

	// None does not dismiss.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{
			Behavior: driver.ScrollBehavior{KeyboardDismissMode: 0},
		}},
	}})
	m.dragStarted(2)
	if dismissed != 2 {
		t.Fatalf("KeyboardDismissNone dismissed %d times, want 2", dismissed)
	}
}
