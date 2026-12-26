//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The app's double-click interval is the desktop's, also once the user changes it.
func TestDoubleClickIntervalFollowsTheDesktop(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-double-click", Width: 240, Height: 160})
	const setting = "gtk-double-click-time"
	t.Cleanup(func() {
		w.onLoop(t, func() { gtkSettingsResetProperty(gtkSettingsGetDefault(), cstr(setting)) })
	})
	w.onLoop(t, func() { gObjectSetBool(gtkSettingsGetDefault(), cstr(setting), 730, 0) })
	deadline := time.Now().Add(5 * time.Second)
	for {
		var env driver.Environment
		w.onLoop(t, func() { env = w.env })
		if env.DoubleClickInterval == 730*time.Millisecond {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("DoubleClickInterval = %v after the desktop's became 730ms", env.DoubleClickInterval)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
