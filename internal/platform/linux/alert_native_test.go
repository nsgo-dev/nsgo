//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAlertsCloseWithoutAChoiceOnlyWhenTheyMay closes alerts as Escape and the window manager do.
func TestAlertsCloseWithoutAChoiceOnlyWhenTheyMay(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	choices := []driver.AlertAction{{Label: "Mine", Role: driver.AlertDefault}, {Label: "Theirs"}}
	for _, tc := range []struct {
		name  string
		alert driver.AlertConfig
		stays bool
	}{
		{"two choices", driver.AlertConfig{Actions: choices}, true},
		{"cancelable", driver.AlertConfig{Actions: choices, Cancelable: true}, false},
		{"cancel action", driver.AlertConfig{Actions: append(choices[:1:1], driver.AlertAction{Label: "Cancel", Role: driver.AlertCancel})}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-alert", Width: 300, Height: 200})
			tc.alert.ID, tc.alert.Title = 1, "Keep which copy?"
			var shown []uintptr
			w.onLoop(t, func() {
				w.showAlert(&tc.alert)
				shown = w.dialogs()
			})
			if len(shown) != 1 {
				t.Fatalf("%d dialogs over the window, want the alert's", len(shown))
			}
			open := func() (open bool) {
				w.onLoop(t, func() { open = w.alerting })
				return
			}
			waitFrameCondition(t, "the alert did not show", func() (ok bool) {
				w.onLoop(t, func() { ok = gtkWidgetGetMapped(shown[0]) != 0 })
				return
			})
			w.onLoop(t, func() { gtkWindowClose(shown[0]) })
			if !tc.stays {
				waitFrameCondition(t, "the alert stayed open", func() bool { return !open() })
				return
			}
			time.Sleep(300 * time.Millisecond)
			if !open() {
				t.Fatal("the alert closed without a choice")
			}
			w.onLoop(t, func() { gSignalEmitByName(shown[0], cstr("activate-default")) })
			waitFrameCondition(t, "a choice did not close the alert", func() bool { return !open() })
		})
	}
}
