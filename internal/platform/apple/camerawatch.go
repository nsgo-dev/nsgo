//go:build darwin

package apple

import (
	"slices"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const avFoundationFramework = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"

// CameraWatch tracks camera availability and discovered video capture devices
// on Apple platforms, probing lazily on first read and refreshing only when
// AVFoundation reports a device connected or disconnected.
type CameraWatch struct {
	mu        sync.Mutex
	started   bool
	available bool
	devices   []driver.CameraDevice
	nextID    uint64
	changed   map[uint64]func()

	// Probe, List, and Observe override the default AVFoundation calls in tests.
	Probe   func() bool
	List    func() []driver.CameraDevice
	Observe func(func()) func()
}

// Started reports whether the camera has been probed at least once.
func (c *CameraWatch) Started() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.started
}

// Available reports whether a camera is available, probing once on first call.
func (c *CameraWatch) Available() bool {
	c.mu.Lock()
	if c.started {
		defer c.mu.Unlock()
		return c.available
	}
	c.started = true
	observe := c.Observe
	if observe == nil {
		observe = ObserveCameraDevices
	}
	c.mu.Unlock()
	// Observe before probing so a device connected mid-probe is not missed.
	observe(c.update)
	available, devices := c.probeNow()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.available, c.devices = available, devices
	return available
}

// Devices returns a copy of the discovered cameras, probing if needed.
func (c *CameraWatch) Devices() []driver.CameraDevice {
	c.Available()
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.devices)
}

// OnChange registers fn to run on the main thread when availability or the
// camera list changes, returning a function that removes the listener.
func (c *CameraWatch) OnChange(fn func()) func() {
	c.mu.Lock()
	if c.changed == nil {
		c.changed = map[uint64]func(){}
	}
	c.nextID++
	id := c.nextID
	c.changed[id] = fn
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		delete(c.changed, id)
		c.mu.Unlock()
	}
}

func (c *CameraWatch) update() {
	available, devices := c.probeNow()
	c.mu.Lock()
	changed := available != c.available || !slices.Equal(devices, c.devices)
	c.available, c.devices = available, devices
	var listeners []func()
	if changed {
		listeners = make([]func(), 0, len(c.changed))
		for _, fn := range c.changed {
			listeners = append(listeners, fn)
		}
	}
	c.mu.Unlock()
	for _, fn := range listeners {
		fn()
	}
}

func (c *CameraWatch) probeNow() (bool, []driver.CameraDevice) {
	probe, list := c.Probe, c.List
	if probe == nil {
		probe = func() bool { return ScanCamera() != 0 }
	}
	if list == nil {
		list = Cameras
	}
	var ok bool
	var devs []driver.CameraDevice
	WithPool(func() {
		ok, devs = probe(), list()
	})
	return ok, devs
}

// ObserveCameraDevices calls fn on the main thread when AVFoundation reports
// a capture device connected or disconnected, returning a stop function.
func ObserveCameraDevices(fn func()) func() {
	var stops []func()
	WithPool(func() {
		center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		for _, name := range []string{"AVCaptureDeviceWasConnectedNotification", "AVCaptureDeviceWasDisconnectedNotification"} {
			stops = append(stops, Observe(center, Global(avFoundationFramework, name), func(objc.ID) { fn() }))
		}
	})
	return func() {
		for _, stop := range stops {
			stop()
		}
	}
}

// ObserveCameraPreview observes capture device connect/disconnect and session
// runtime error notifications on the main thread, returning a stop function.
func ObserveCameraPreview(devices func(), failed func(session objc.ID)) func() {
	center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	stops := []func(){
		Observe(center, Global(avFoundationFramework, "AVCaptureSessionRuntimeErrorNotification"), func(note objc.ID) {
			failed(note.Send(sel("object")))
		}),
	}
	for _, name := range []string{"AVCaptureDeviceWasConnectedNotification", "AVCaptureDeviceWasDisconnectedNotification"} {
		stops = append(stops, Observe(center, Global(avFoundationFramework, name), func(objc.ID) { devices() }))
	}
	return func() {
		for _, stop := range stops {
			stop()
		}
	}
}

// ApplyPreviewMirroring configures manual horizontal mirroring on an
// AVCaptureVideoPreviewLayer's connection when supported.
func ApplyPreviewMirroring(layer objc.ID, mirrored bool) {
	if layer == 0 {
		return
	}
	conn := layer.Send(sel("connection"))
	if conn == 0 || !objc.Send[bool](conn, sel("isVideoMirroringSupported")) {
		return
	}
	conn.Send(sel("setAutomaticallyAdjustsVideoMirroring:"), false)
	conn.Send(sel("setVideoMirrored:"), mirrored)
}
