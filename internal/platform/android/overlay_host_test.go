//go:build android || nsgoandroidhost

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// TestRefusedOverlayEnds opens overlays Java refuses before their windows report anything, as without the permission: each hears events until it ends, once and with its reason, and the app may open the next.
func TestRefusedOverlayEnds(t *testing.T) {
	rt := newFakeJavaTextRuntime()
	s := newTestAndroidSurface(rt, true)
	defer s.textRPC.close()
	var scope *core.Scope
	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, engine.Options{
		Size:        driver.Size{Width: 360, Height: 640},
		Environment: driver.Environment{OS: driver.OSAndroid, PixelRatio: 2},
	})
	s.engine = eng
	t.Cleanup(eng.Close)
	if err := eng.WaitApplied(t.Context(), 0); err != nil {
		t.Fatal(err)
	}

	ends := make(chan core.OverlayEnd, 4)
	for _, reason := range []core.OverlayEnd{core.OverlayEndDenied, core.OverlayEndFailed} {
		opened := make(chan *core.Window, 1)
		scope.Post(func() {
			opened <- scope.OpenOverlay(core.OverlayOptions{OnEnd: func(e core.OverlayEnd) { ends <- e }},
				func(*core.Scope) core.Node { return core.View{} })
		})
		if <-opened == nil {
			t.Fatalf("the overlay to end with %v does not open", reason)
		}
		var id uint32
		for deadline := time.Now().Add(5 * time.Second); id == 0; time.Sleep(time.Millisecond) {
			s.omu.Lock()
			for k := range s.overlays {
				id = k
			}
			s.omu.Unlock()
			if time.Now().After(deadline) {
				t.Fatal("the overlay never reached the platform")
			}
		}
		var w writer
		w.u32(id)
		w.byte(surfaceEnded)
		w.byte(byte(reason))
		// Its events reach its tree until it ends: its view names no generation, which only an attached view has.
		if !s.fence.permits(id, 7, 0) {
			t.Fatal("the open overlay's events are dropped")
		}
		// Java's second report of an overlay that ended says nothing new.
		for range 2 {
			s.surfaceReport(&reader{buf: w.buf})
		}
		select {
		case got := <-ends:
			if got != reason {
				t.Fatalf("ended with %v, want %v", got, reason)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("OnEnd never heard %v", reason)
		}
		if s.fence.permits(id, 7, 0) {
			t.Fatal("the overlay that ended still hears events")
		}
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			s.omu.Lock()
			left := len(s.overlays)
			s.omu.Unlock()
			if left == 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("Go keeps the overlay that ended")
			}
		}
	}
	if len(ends) != 0 {
		t.Fatalf("OnEnd ran again with %v", <-ends)
	}
}

// TestOverlayPreparesItsOwnText mounts text in an overlay: Java keeps prepared text and layouts by surface, so a layout of the first surface's does not show in the overlay's view.
func TestOverlayPreparesItsOwnText(t *testing.T) {
	s := newTestAndroidSurface(newFakeJavaTextRuntime(), true)
	defer s.textRPC.close()
	var scope *core.Scope
	env := driver.Environment{OS: driver.OSAndroid, PixelRatio: 2}
	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, engine.Options{Size: driver.Size{Width: 360, Height: 640}, Environment: env})
	s.engine = eng
	t.Cleanup(eng.Close)
	if err := eng.WaitApplied(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	scope.Post(func() {
		scope.OpenOverlay(core.OverlayOptions{Width: 200, Height: 100}, func(*core.Scope) core.Node {
			return core.Text{Content: "overlay text"}
		})
	})
	wait := func(what string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !done(); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	var o *overlay
	wait("the overlay never reached the platform", func() bool {
		s.omu.Lock()
		defer s.omu.Unlock()
		for _, v := range s.overlays {
			o = v
		}
		return o != nil
	})
	o.attach().ResizeWithEnvironment(driver.Size{Width: 200, Height: 100}, driver.Geometry{}, env)
	wait("the overlay's surface never prepared its text", func() bool {
		s.textCache.mu.Lock()
		defer s.textCache.mu.Unlock()
		own := s.textCache.surfaces[o.view.id]
		return own != nil && len(own.entries) > 0
	})
}
