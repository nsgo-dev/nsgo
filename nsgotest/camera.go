package nsgotest

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/camera"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeCameraSession struct {
	device    camera.Device
	opts      camera.Options
	width     int
	height    int
	format    camera.PixelFormat
	frameStep time.Duration
	frames    int
	lastTS    time.Duration
	onFrame   func(camera.Frame)
	done      func(error)
	closed    bool
}

type fakeCamera struct {
	t   testing.TB
	app *App

	mu             sync.Mutex
	supported      bool
	denied         bool
	devices        []camera.Device
	active         *fakeCameraSession
	hasOpts        bool
	lastOpts       camera.Options
	hasSelected    bool
	selectedDevice camera.Device
}

func newFakeCamera(t testing.TB, app *App) *fakeCamera {
	return &fakeCamera{
		t:         t,
		app:       app,
		supported: true,
	}
}

func (f *fakeCamera) host() *driver.CameraTest[camera.Device, camera.Options, camera.Frame] {
	return &driver.CameraTest[camera.Device, camera.Options, camera.Frame]{
		Supported: f.isSupported,
		Devices:   f.listDevices,
		Frames:    f.startFrames,
	}
}

func (f *fakeCamera) isSupported() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.supported
}

func (f *fakeCamera) isDeniedLocked() bool {
	if f.denied {
		return true
	}
	if f.app != nil {
		if st, ok := f.app.Permissions[core.PermissionCamera]; ok && st == core.PermissionDenied {
			return true
		}
	}
	return false
}

func (f *fakeCamera) listDevices(done func([]camera.Device, error)) {
	f.mu.Lock()
	supported := f.supported
	denied := f.isDeniedLocked()
	devices := slices.Clone(f.devices)
	f.mu.Unlock()
	if !supported {
		done(nil, camera.ErrUnsupported)
		return
	}
	if denied {
		done(nil, camera.ErrDenied)
		return
	}
	done(devices, nil)
}

func (f *fakeCamera) resolveDeviceLocked(o camera.Options) (camera.Device, error) {
	if len(f.devices) == 0 {
		return camera.Device{}, fmt.Errorf("%w: no camera is available", camera.ErrNotFound)
	}
	if o.Device != "" {
		for _, d := range f.devices {
			if d.ID == o.Device {
				return d, nil
			}
		}
		return camera.Device{}, fmt.Errorf("%w: device %q", camera.ErrNotFound, o.Device)
	}
	if o.Facing != camera.FacingUnknown {
		var first camera.Device
		var found bool
		for _, d := range f.devices {
			if d.Facing == o.Facing {
				if d.Default {
					return d, nil
				}
				if !found {
					first = d
					found = true
				}
			}
		}
		if found {
			return first, nil
		}
		return camera.Device{}, fmt.Errorf("%w: no %s camera", camera.ErrNotFound, o.Facing)
	}
	for _, d := range f.devices {
		if d.Default {
			return d, nil
		}
	}
	return f.devices[0], nil
}

func (f *fakeCamera) startFrames(o camera.Options, frame func(camera.Frame), done func(error)) (stop func()) {
	f.mu.Lock()
	if !f.supported {
		f.mu.Unlock()
		done(camera.ErrUnsupported)
		return func() {}
	}
	if f.isDeniedLocked() {
		f.mu.Unlock()
		done(camera.ErrDenied)
		return func() {}
	}
	dev, err := f.resolveDeviceLocked(o)
	if err != nil {
		f.mu.Unlock()
		done(err)
		return func() {}
	}
	w, h := o.Width, o.Height
	if w == 0 || h == 0 {
		w, h = 1280, 720
	}
	fps := o.FPS
	if fps <= 0 {
		fps = 30
	}
	fmtOut := o.Format
	if fmtOut == camera.FormatAny {
		fmtOut = camera.FormatBGRA
	}
	s := &fakeCameraSession{
		device:    dev,
		opts:      o,
		width:     w,
		height:    h,
		format:    fmtOut,
		frameStep: time.Second / time.Duration(fps),
		onFrame:   frame,
		done:      done,
	}
	f.active = s
	f.lastOpts = o
	f.hasOpts = true
	f.selectedDevice = dev
	f.hasSelected = true
	f.mu.Unlock()

	return func() {
		f.finishSession(s, nil)
	}
}

func (f *fakeCamera) finishSession(s *fakeCameraSession, cause error) {
	f.mu.Lock()
	if s == nil || s.closed {
		f.mu.Unlock()
		return
	}
	s.closed = true
	if f.active == s {
		f.active = nil
	}
	done := s.done
	f.mu.Unlock()
	if done != nil {
		done(cause)
	}
}

func (f *fakeCamera) emitFrame(frame camera.Frame) {
	f.mu.Lock()
	s := f.active
	if s == nil || s.closed {
		f.mu.Unlock()
		return
	}
	if frame.Width <= 0 {
		frame.Width = s.width
	}
	if frame.Height <= 0 {
		frame.Height = s.height
	}
	if frame.Format == camera.FormatAny {
		frame.Format = s.format
	}
	frame = fillFakeCameraFrame(frame)
	if frame.Timestamp == 0 && s.frames > 0 {
		frame.Timestamp = s.lastTS + s.frameStep
	}
	if !frame.Mirrored && s.device.Facing == camera.FacingFront {
		frame.Mirrored = true
	}
	s.frames++
	s.lastTS = frame.Timestamp
	s.width = frame.Width
	s.height = frame.Height
	onFrame := s.onFrame
	f.mu.Unlock()

	if onFrame != nil {
		onFrame(frame)
	}
}

func fillFakeCameraFrame(frame camera.Frame) camera.Frame {
	switch frame.Format {
	case camera.FormatNV12:
		ySize := frame.Width * frame.Height
		uvRows := (frame.Height + 1) / 2
		uvStride := ((frame.Width + 1) / 2) * 2
		if frame.Stride <= 0 {
			frame.Stride = frame.Width
		}
		if len(frame.Planes) == 0 {
			frame.Planes = []camera.Plane{
				{Offset: 0, Stride: frame.Width, Rows: frame.Height},
				{Offset: ySize, Stride: uvStride, Rows: uvRows},
			}
		}
		if len(frame.Data) == 0 {
			frame.Data = make([]byte, ySize+uvStride*uvRows)
		}
	case camera.FormatI420:
		ySize := frame.Width * frame.Height
		cW := (frame.Width + 1) / 2
		cH := (frame.Height + 1) / 2
		cSize := cW * cH
		if frame.Stride <= 0 {
			frame.Stride = frame.Width
		}
		if len(frame.Planes) == 0 {
			frame.Planes = []camera.Plane{
				{Offset: 0, Stride: frame.Width, Rows: frame.Height},
				{Offset: ySize, Stride: cW, Rows: cH},
				{Offset: ySize + cSize, Stride: cW, Rows: cH},
			}
		}
		if len(frame.Data) == 0 {
			frame.Data = make([]byte, ySize+2*cSize)
		}
	default:
		if frame.Format == camera.FormatAny {
			frame.Format = camera.FormatBGRA
		}
		if frame.Stride <= 0 {
			frame.Stride = frame.Width * 4
		}
		if len(frame.Planes) == 0 {
			frame.Planes = []camera.Plane{{Offset: 0, Stride: frame.Stride, Rows: frame.Height}}
		}
		if len(frame.Data) == 0 {
			frame.Data = make([]byte, frame.Stride*frame.Height)
		}
	}
	return frame
}

func (f *fakeCamera) interrupt(err error) {
	if err == nil {
		err = camera.ErrInterrupted
	}
	f.mu.Lock()
	s := f.active
	f.mu.Unlock()
	if s != nil {
		f.finishSession(s, err)
	}
}

func (a *App) cameraRoot() *App {
	if a.owner != nil {
		return a.owner
	}
	return a
}

// SetCameraSupported controls whether this app's fake camera backend reports
// support (true by default in headless tests). When false, camera.Devices and
// camera.Frames answer camera.ErrUnsupported.
func (a *App) SetCameraSupported(supported bool) {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	r.camera.supported = supported
	r.camera.mu.Unlock()
}

// SetCameraDenied controls whether this app's fake camera backend refuses
// access with camera.ErrDenied (false by default). Setting Permissions[core.PermissionCamera]
// to core.PermissionDenied also causes ErrDenied.
func (a *App) SetCameraDenied(denied bool) {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	r.camera.denied = denied
	r.camera.mu.Unlock()
}

// SetCameraDevices sets the video capture devices returned by camera.Devices
// for this app.
func (a *App) SetCameraDevices(devices ...camera.Device) {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	r.camera.devices = slices.Clone(devices)
	r.camera.mu.Unlock()
}

// EmitCameraFrame delivers frame to this app's active camera.Frames session
// and settles any posted UI updates. Zero dimensions, format, stride, planes,
// data or timestamp are filled from the active session's configuration.
func (a *App) EmitCameraFrame(frame camera.Frame) {
	a.t.Helper()
	r := a.cameraRoot()
	r.camera.emitFrame(frame)
	a.Settle()
}

// InterruptCamera simulates the system ending this app's active camera.Frames
// session (for example, camera unplugged or preempted) and settles. Passing
// nil defaults to camera.ErrInterrupted.
func (a *App) InterruptCamera(err error) {
	a.t.Helper()
	r := a.cameraRoot()
	r.camera.interrupt(err)
	a.Settle()
}

// CameraStreaming reports whether a camera.Frames session is currently active
// on this app.
func (a *App) CameraStreaming() bool {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	defer r.camera.mu.Unlock()
	return r.camera.active != nil && !r.camera.active.closed
}

// CameraOptions returns the normalized options of the active or most recently
// started camera.Frames session on this app.
func (a *App) CameraOptions() (camera.Options, bool) {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	defer r.camera.mu.Unlock()
	return r.camera.lastOpts, r.camera.hasOpts
}

// CameraSelectedDevice returns the device resolved for the active or most
// recently started camera.Frames session on this app.
func (a *App) CameraSelectedDevice() (camera.Device, bool) {
	r := a.cameraRoot()
	r.camera.mu.Lock()
	defer r.camera.mu.Unlock()
	return r.camera.selectedDevice, r.camera.hasSelected
}
