//go:build linux && !android

package linux

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego"
)

// TestGlycinListsItsFormatsWhileGTKsLoopRuns lists glycin's formats from
// several goroutines while another thread iterates GLib's default main
// context, as GTK's loop does: listing them on that context aborted the
// process from glib-rs ("Value accessed from different thread").
func TestGlycinListsItsFormatsWhileGTKsLoopRuns(t *testing.T) {
	needGlycin(t)
	var wakeup func(ctx uintptr)
	purego.RegisterLibFunc(&wakeup, glibLib, "g_main_context_wakeup")
	var stop atomic.Bool
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		// It blocks in poll owning the context, as GTK's loop does.
		for !stop.Load() {
			glyGMainContextIteration(0, true)
		}
	}()
	defer func() {
		stop.Store(true)
		wakeup(0)
		<-stopped
	}()

	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			// One listing at a time, as glycinOnce makes them.
			mu.Lock()
			defer mu.Unlock()
			for range 5 {
				if got := listGlycinMimes(); len(got) != len(glycinMimes) {
					t.Errorf("listed %d formats, want glycin's %d", len(got), len(glycinMimes))
					return
				}
			}
		})
	}
	wg.Wait()
}
