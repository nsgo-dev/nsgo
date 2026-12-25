//go:build linux && !android

package linux

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
)

// TestLaunchesFromAWindowNotRealizedYet opens a file from a window GTK has not realized, which has no surface to give the app it starts as a parent. The file does not exist, so no app opens and no dialog asks for one on the machine that runs it.
func TestLaunchesFromAWindowNotRealizedYet(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	var realize, unrealize func(widget uintptr)
	purego.RegisterLibFunc(&realize, gtkLib, "gtk_widget_realize")
	purego.RegisterLibFunc(&unrealize, gtkLib, "gtk_widget_unrealize")
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-launch", Width: 200, Height: 100})
	missing := filepath.Join(t.TempDir(), "missing.txt")
	answered := make(chan bool, 1)
	w.onLoop(t, func() {
		unrealize(w.win)
		if p := w.launchParent(); p != 0 {
			t.Errorf("an unrealized window is the parent of what it launches")
		}
		w.launchURI("file://"+missing, func(ok bool) { answered <- ok })
	})
	select {
	case ok := <-answered:
		if ok {
			t.Error("a file that does not exist opened")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the launch was never answered")
	}
	w.onLoop(t, func() {
		realize(w.win)
		if p := w.launchParent(); p != w.win {
			t.Errorf("the parent of what a realized window launches is %#x, want the window %#x", p, w.win)
		}
	})
}
