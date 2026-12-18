//go:build linux && !android

package linux

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestGlycinListsItsFormatsOnGTKsThread lists glycin's formats once, on
// GTK's thread, however many decodes ask from other threads at once: the
// listing runs a future on GLib's default main context, which only GTK's
// thread may iterate while its loop runs.
func TestGlycinListsItsFormatsOnGTKsThread(t *testing.T) {
	glycinAvailable()
	savedMimes, savedOff, savedList := glycinMimes, glycinOff, glyLoaderGetMimeTypes
	savedProbed, savedPosted, savedDone := glycinProbed.Load(), glycinProbePosted.Load(), glycinProbeDone
	savedGtk := gtkThreadID.Load()
	stop, gtkReady, gtkStopped := make(chan struct{}), make(chan struct{}), make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		<-gtkStopped
		gtkThreadID.Store(savedGtk)
		glycinMimes, glycinOff, glyLoaderGetMimeTypes = savedMimes, savedOff, savedList
		glycinProbed.Store(savedProbed)
		glycinProbePosted.Store(savedPosted)
		glycinProbeDone = savedDone
	})
	glycinMimes, glycinOff = nil, ""
	glycinProbed.Store(false)
	glycinProbePosted.Store(false)
	glycinProbeDone = make(chan struct{})

	// A stand-in for GTK's loop: a locked thread that runs loop calls.
	go func() {
		defer close(gtkStopped)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		markGtkThread()
		close(gtkReady)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
				loopCalls.drain()
			}
		}
	}()
	<-gtkReady

	var calls, offGtk atomic.Int32
	glyLoaderGetMimeTypes = func() uintptr {
		calls.Add(1)
		if !onGtkThread() {
			offGtk.Add(1)
		}
		return 0
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if !probeGlycinMimes() {
				t.Error("probeGlycinMimes() = false, want the formats listed")
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 || offGtk.Load() != 0 {
		t.Fatalf("listed %d times, %d off GTK's thread; want once, on it", calls.Load(), offGtk.Load())
	}
	if glycinMimes != nil || glycinOff != "no glycin loaders found" {
		t.Fatalf("glycinMimes = %v, glycinOff = %q; want none and why", glycinMimes, glycinOff)
	}
}
