//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// cameraProbe asks AVFoundation for the default video device, which runs its device discovery.
var cameraProbe = func() bool { return apple.ScanCamera() != 0 }

// camera is Environment.Camera and ScanCode, which every environment refresh reads.
var camera = &cameraWatch{}

// cameraWatch keeps whether the Mac has a camera: probed once, on first use, and again only when AVFoundation reports a device connected or disconnected, as device discovery is slow and logs on every call, and a refresh can run every frame (#2813).
type cameraWatch struct {
	mu        sync.Mutex
	started   bool
	available bool
	changed   []func()
	// probe and observe are cameraProbe and observeCameraDevices unless a test sets them; observe calls its function on the main thread whenever a device comes or goes.
	probe   func() bool
	observe func(func())
}

// Available reports whether a camera is available.
func (c *cameraWatch) Available() bool {
	c.mu.Lock()
	if c.started {
		defer c.mu.Unlock()
		return c.available
	}
	c.started = true
	observe := c.observe
	if observe == nil {
		observe = observeCameraDevices
	}
	c.mu.Unlock()
	// Observed before the probe, so a device that comes in between is not missed.
	observe(c.update)
	available := c.probeNow()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.available = available
	return available
}

// OnChange calls fn on the main thread whenever the camera's availability changes.
func (c *cameraWatch) OnChange(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed = append(c.changed, fn)
}

// update probes again after a device came or went, and tells the listeners when availability changed.
func (c *cameraWatch) update() {
	available := c.probeNow()
	c.mu.Lock()
	changed := available != c.available
	c.available = available
	listeners := c.changed
	c.mu.Unlock()
	if changed {
		for _, fn := range listeners {
			fn()
		}
	}
}

func (c *cameraWatch) probeNow() bool {
	if c.probe != nil {
		return c.probe()
	}
	return cameraProbe()
}

// observeCameraDevices calls fn on the main thread when AVFoundation reports a capture device connected or disconnected, for the app's life.
func observeCameraDevices(fn func()) {
	const avFoundation = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
	center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	for _, name := range []string{"AVCaptureDeviceWasConnectedNotification", "AVCaptureDeviceWasDisconnectedNotification"} {
		apple.Observe(center, apple.Global(avFoundation, name), func(objc.ID) { fn() })
	}
}
