package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestContextMenuLongPressSuppressesTriggerPress exercises real native touch
// dispatch on touch targets (Android, iOS) and headless mode: long-pressing a
// pressable ContextMenu trigger opens the menu without firing the trigger's
// OnPress on finger release, while short taps still press it (#5144).
func TestContextMenuLongPressSuppressesTriggerPress(t *testing.T) {
	switch nsgotest.Target() {
	case "", "android", "ios", "ios_simulator":
	default:
		t.Skipf("context menu touch-hold runs on touch targets, skipping %s", nsgotest.Target())
	}

	var presses, pressUps, selects int
	opts := []nsgotest.Option{nsgotest.Size(320, 480)}
	if nsgotest.Target() == "" {
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Padding: core.All(32), FlexGrow: 1},
			Children: []core.Node{
				base.ContextMenu{
					TestID: "ctx",
					Style:  core.Style{Width: core.Pt(200), Height: core.Pt(80)},
					Trigger: core.View{
						TestID:    "trigger",
						Style:     core.Style{Width: core.Pt(200), Height: core.Pt(80)},
						OnPressUp: func(core.PressEvent) { pressUps++ },
						OnPress:   func(core.PressEvent) { presses++ },
						Children:  []core.Node{core.Text{Content: "Hold me"}},
					},
					PopupStyle: core.Style{Width: core.Pt(140)},
					Children: []core.Node{
						base.MenuItem{
							Label:    "Inspect",
							TestID:   "inspect",
							Style:    core.Style{Height: core.Pt(44)},
							OnSelect: func() { selects++ },
							Children: []core.Node{core.Text{Content: "Inspect"}},
						},
					},
				},
			},
		}
	}, opts...)

	app.WaitFor("id:trigger", 5*time.Second)

	// 1. Short tap presses the trigger and does not open the menu.
	app.Press("id:trigger")
	if presses != 1 || pressUps != 1 {
		t.Fatalf("short tap: presses=%d pressUps=%d, want 1/1", presses, pressUps)
	}
	if app.Exists("id:inspect") {
		t.Fatal("short tap opened ContextMenu")
	}

	// 2. Long-press opens the menu and suppresses the trigger's OnPress and OnPressUp on release.
	if nsgotest.Target() == "" {
		f := app.Touch("id:trigger", core.Point{X: 100, Y: 40})
		f.Hold(400 * time.Millisecond)
		f.Lift()
	} else {
		app.LongPress("id:trigger")
	}
	app.WaitFor("id:inspect", 3*time.Second)
	if presses != 1 || pressUps != 1 {
		t.Fatalf("long-press fired trigger release: presses=%d pressUps=%d, want 1/1", presses, pressUps)
	}

	// 3. Pressing the menu item runs OnSelect and closes the menu.
	app.Press("id:inspect")
	app.WaitForGone("id:inspect", 3*time.Second)
	if selects != 1 {
		t.Fatalf("menu item selects = %d, want 1", selects)
	}

	// 4. Subsequent short tap still presses the trigger.
	app.Press("id:trigger")
	if presses != 2 || pressUps != 2 {
		t.Fatalf("tap after menu close: presses=%d pressUps=%d, want 2/2", presses, pressUps)
	}
}
