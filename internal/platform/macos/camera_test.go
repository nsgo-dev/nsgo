//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestEnvironmentDoesNotProbeTheCameraPerCall checks that environment reads the camera's availability from what was probed once, not from AVFoundation's device discovery on every refresh (#2813).
func TestEnvironmentDoesNotProbeTheCameraPerCall(t *testing.T) {
	probes := 0
	savedProbe, savedWatch := cameraProbe, camera
	cameraProbe = func() bool { probes++; return true }
	camera = &cameraWatch{observe: func(func()) {}}
	defer func() { cameraProbe, camera = savedProbe, savedWatch }()
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := newSurface(Options{Width: 160, Height: 100}, false)
		defer func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
		}()
		for range 10 {
			s.environment()
		}
	})
	if probes != 1 {
		t.Errorf("10 environments probed the camera %d times, want once", probes)
	}
}

// TestCameraWatchProbesOnceAndFollowsDevices checks that the camera's availability is probed on first use and again only when AVFoundation reports a device connected or disconnected, and that only a change tells the listeners.
func TestCameraWatchProbesOnceAndFollowsDevices(t *testing.T) {
	probes, connected, observed := 0, true, 0
	var update func()
	c := &cameraWatch{
		probe:   func() bool { probes++; return connected },
		observe: func(fn func()) { observed++; update = fn },
	}
	changes := 0
	c.OnChange(func() { changes++ })
	for range 5 {
		if !c.Available() {
			t.Fatal("camera unavailable, want available")
		}
	}
	if probes != 1 || observed != 1 {
		t.Fatalf("5 reads probed %d times and observed %d times, want once each", probes, observed)
	}
	update() // a device connected; the default one is unchanged
	if changes != 0 || probes != 2 {
		t.Fatalf("unchanged device: %d changes, %d probes, want 0 and 2", changes, probes)
	}
	connected = false
	update()
	if c.Available() || changes != 1 {
		t.Fatalf("disconnected: available %v after %d changes, want false after 1", c.Available(), changes)
	}
	if probes != 3 {
		t.Fatalf("probed %d times, want 3", probes)
	}
}
