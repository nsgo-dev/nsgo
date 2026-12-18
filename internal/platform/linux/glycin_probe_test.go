//go:build linux && !android

package linux

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

// TestGlycinListsItsFormatsWhileGTKsLoopRuns lists glycin's formats from
// several goroutines while another thread iterates GLib's default main
// context, as GTK's loop does: listing them on that context aborted the
// process from glib-rs ("Value accessed from different thread").
func TestGlycinListsItsFormatsWhileGTKsLoopRuns(t *testing.T) {
	needGlycin(t)
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		for {
			select {
			case <-stop:
				return
			default:
				glyGMainContextIteration(0, false)
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()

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
