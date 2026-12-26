//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/ebitengine/purego"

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

// TestAlertsKeepTheirWindowUntilTheChoiceIsRead closes an alert as it shows, so that GTK reports the choice only after its window is destroyed, and reads the choice while the window is still in memory.
func TestAlertsKeepTheirWindowUntilTheChoiceIsRead(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-alert-kept", Width: 300, Height: 200})
	var weakRef func(object, notify, data uintptr)
	purego.RegisterLibFunc(&weakRef, gobjectLib, "g_object_weak_ref")
	var shown []uintptr
	freed, waiting := false, false
	notify := newCallback(func(data, object uintptr) { freed = true })
	w.onLoop(t, func() {
		w.showAlert(&driver.AlertConfig{ID: 1, Title: "Keep which copy?", Actions: []driver.AlertAction{{Label: "Mine", Role: driver.AlertDefault}}, Cancelable: true})
		if shown = w.dialogs(); len(shown) != 1 {
			return
		}
		weakRef(shown[0], notify, 0)
		gtkWindowClose(shown[0])
		waiting = w.alerting && !freed
	})
	if len(shown) != 1 {
		t.Fatalf("%d dialogs over the window, want the alert's", len(shown))
	}
	if !waiting {
		t.Error("the alert's window was freed before its choice was read")
	}
	waitFrameCondition(t, "the closed alert kept its window", func() (done bool) {
		w.onLoop(t, func() { done = freed && !w.alerting })
		return
	})
}
