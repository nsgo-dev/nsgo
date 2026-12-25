package driver

import "sync"

// CameraTest holds per-root hooks for package camera during headless nsgotest
// runs, keeping package camera's public API free of test-only types while
// allowing parallel tests to stay isolated.
type CameraTest[Device, Options, Frame any] struct {
	Supported func() bool
	Devices   func(done func([]Device, error))
	Frames    func(o Options, frame func(Frame), done func(error)) (stop func())
}

var boundCameras sync.Map // map[any]any

// BindCamera binds a per-root synthetic camera host for nsgotest to key
// (a root *core.Scope) and returns a function that removes the binding.
func BindCamera[B any](key any, host B) func() {
	if key == nil {
		return func() {}
	}
	boundCameras.Store(key, host)
	return func() { boundCameras.Delete(key) }
}

// CameraFor returns the camera host bound to key, or the zero value of B when
// none is bound.
func CameraFor[B any](key any) B {
	var zero B
	if key == nil {
		return zero
	}
	v, ok := boundCameras.Load(key)
	if !ok {
		return zero
	}
	b, _ := v.(B)
	return b
}

// cameraStream bridges package camera to the Android Java runtime's Camera2 +
// ImageReader pipeline outside any surface, as a camera stream belongs to the
// process rather than a single view.
var cameraStream serviceBridge

// SendCamera sends package camera's binary command to the Android runtime once
// it has connected.
func SendCamera(msg []byte) {
	cameraStream.commands.push(msg)
}

// ConnectCamera connects the Android backend's command sender for package
// camera, draining any commands that waited. Passing nil disconnects it.
func ConnectCamera(send func([]byte)) {
	cameraStream.commands.set(send)
}

// CameraConnected reports whether an Android camera bridge is connected.
func CameraConnected() bool {
	return cameraStream.commands.connected()
}

// HearCamera registers package camera's handler for binary reports and frames
// coming from the Android runtime. The handler must not block the pipe reader
// goroutine.
func HearCamera(fn func([]byte)) {
	cameraStream.reports.set(fn)
}

// ReportCamera hands package camera a binary report or frame from the Android
// runtime.
func ReportCamera(report []byte) {
	cameraStream.reports.push(report)
}
