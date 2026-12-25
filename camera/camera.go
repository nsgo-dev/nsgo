// Package camera lists video capture devices and streams real-time raw camera
// frames across Tier 1 platforms (macOS, iOS, Windows, Linux, Android and the
// web) without hand-written C or cgo.
//
// Device IDs match core.Env.Cameras and core.CameraPreview on platforms that
// support both (AVCaptureDevice.uniqueID on Apple platforms). Apps check and
// request Camera permission with core.Scope.PermissionStatus and
// core.Scope.RequestPermission of core.PermissionCamera; on Apple platforms
// the app's Info.plist must declare NSCameraUsageDescription (nsgo.yaml's
// apple.info), and on Android the manifest must declare android.permission.CAMERA
// (nsgo.yaml's android.permissions). Without permission, Devices and Frames
// answer ErrDenied.
//
// Non-Tier-1 targets (tvOS, watchOS, terminal, mini programs, mini games and
// HarmonyOS) report Supported() == false and ErrUnsupported. Headless tests
// drive the package through nsgotest's fake camera backend.
//
// Experimental: this package's API may change without a deprecation window
// while cross-platform camera streaming settles (see api-stability.yaml).
package camera

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	// ErrUnsupported says this target does not support camera frame streaming.
	ErrUnsupported = errors.New("camera: not supported on this platform")
	// ErrDenied says the app does not have Camera permission (or lacks the
	// required platform usage declaration).
	ErrDenied = errors.New("camera: camera access denied")
	// ErrNotFound says the requested camera device is not available.
	ErrNotFound = errors.New("camera: device not found")
	// ErrInvalidOptions says the capture options are invalid.
	ErrInvalidOptions = errors.New("camera: invalid capture options")
	// ErrInterrupted says the system ended the capture stream (for example,
	// the camera was disconnected, preempted by another app, or permission
	// was revoked).
	ErrInterrupted = errors.New("camera: stream ended by the system")
)

// DeviceID identifies a video capture device. Its value matches
// core.CameraDevice.ID on the same platform (AVCaptureDevice's uniqueID on
// macOS and iOS, Media Foundation's symbolic link on Windows, the V4L2/PipeWire
// device path or portal ID on Linux, Camera2's camera ID on Android, and
// MediaDeviceInfo.deviceId on the web).
type DeviceID string

// Facing reports which way a camera faces relative to the user.
type Facing uint8

const (
	// FacingUnknown reports that the camera's physical direction is unspecified.
	FacingUnknown Facing = iota
	// FacingFront is a user-facing camera (front phone camera or laptop webcam).
	FacingFront
	// FacingBack is a world-facing rear camera.
	FacingBack
	// FacingExternal is a USB, continuity, or other external camera.
	FacingExternal
)

// String returns "unknown", "front", "back" or "external".
func (f Facing) String() string {
	switch f {
	case FacingFront:
		return "front"
	case FacingBack:
		return "back"
	case FacingExternal:
		return "external"
	default:
		return "unknown"
	}
}

// Device describes a video capture device available for frame streaming.
type Device struct {
	ID      DeviceID
	Name    string
	Facing  Facing
	Default bool
}

// PixelFormat selects or reports the pixel layout of a captured Frame.
// The zero value (FormatAny) lets the platform deliver its preferred native
// format; delivered frames always report a concrete format.
type PixelFormat uint8

const (
	// FormatAny lets the platform choose its preferred native format when used
	// in Options.Format.
	FormatAny PixelFormat = iota
	// FormatBGRA is 32-bit packed BGRA (B, G, R, A per pixel), 1 plane.
	FormatBGRA
	// FormatRGBA is 32-bit packed RGBA (R, G, B, A per pixel), 1 plane.
	FormatRGBA
	// FormatNV12 is bi-planar YUV 4:2:0: plane 0 is 8-bit luma (Y), plane 1
	// is interleaved 8-bit Cb/Cr (UV) at half width and half height.
	FormatNV12
	// FormatI420 is tri-planar YUV 4:2:0: plane 0 is Y, plane 1 is U (Cb),
	// plane 2 is V (Cr), with chroma planes at half width and half height.
	FormatI420
)

// String returns "any", "bgra", "rgba", "nv12" or "i420".
func (f PixelFormat) String() string {
	switch f {
	case FormatBGRA:
		return "bgra"
	case FormatRGBA:
		return "rgba"
	case FormatNV12:
		return "nv12"
	case FormatI420:
		return "i420"
	default:
		return "any"
	}
}

// Plane describes one contiguous pixel plane within Frame.Data.
type Plane struct {
	// Offset is the byte offset into Frame.Data where this plane starts.
	Offset int
	// Stride is the number of bytes between consecutive rows of this plane.
	Stride int
	// Rows is the number of pixel rows in this plane.
	Rows int
}

// Frame is one captured camera video frame delivered by Frames.
//
// Data holds the raw bytes for all planes and is owned by the caller once
// delivered. For packed formats (FormatBGRA, FormatRGBA), Planes has 1 entry
// matching Stride and Height. For FormatNV12, Planes has 2 entries (Y, UV).
// For FormatI420, Planes has 3 entries (Y, U, V).
//
// Rotation is the clockwise rotation in degrees (0, 90, 180 or 270) needed to
// display the frame upright relative to the sensor or display orientation.
// Mirrored reports whether the frame is horizontally mirrored.
type Frame struct {
	Data      []byte
	Format    PixelFormat
	Width     int
	Height    int
	Stride    int
	Planes    []Plane
	Timestamp time.Duration
	Rotation  int
	Mirrored  bool
}

// PlaneBytes returns the slice of f.Data backing plane index, or nil if index
// is out of range or the plane extends past f.Data.
func (f Frame) PlaneBytes(index int) []byte {
	if index < 0 || index >= len(f.Planes) {
		return nil
	}
	p := f.Planes[index]
	if p.Offset < 0 || p.Stride < 0 || p.Rows < 0 || p.Offset > len(f.Data) {
		return nil
	}
	if p.Rows > 0 && p.Stride > (len(f.Data)-p.Offset)/p.Rows {
		return nil
	}
	end := p.Offset + p.Stride*p.Rows
	return f.Data[p.Offset:end]
}

// Options configures Frames.
//
// Device selects the camera by DeviceID. When Device is empty, Facing (if
// non-zero) picks the first camera matching that facing direction, otherwise the
// platform's default camera is opened. Width and Height optionally hint the
// desired pixel dimensions (both zero uses the platform's default). FPS hints
// the desired frame rate and defaults to 30 when zero. Format requests a
// PixelFormat (FormatAny delivers the platform's native format with zero
// conversion; a concrete format is delivered directly or converted when the
// device outputs another layout).
type Options struct {
	Device DeviceID
	Facing Facing
	Width  int
	Height int
	FPS    int
	Format PixelFormat
}

type testHost = driver.CameraTest[Device, Options, Frame]

const defaultFPS = 30

// Supported reports whether camera frame streaming is supported on this
// platform (or in the headless nsgotest environment bound to cx).
func Supported(cx *core.Scope) bool {
	if h := boundHost(cx); h != nil {
		if h.Supported != nil {
			return h.Supported()
		}
		return true
	}
	return platformSupported()
}

// Devices lists the video capture devices available for frame streaming and
// calls done on cx's engine goroutine.
func Devices(cx *core.Scope, done func([]Device, error)) {
	if done == nil {
		return
	}
	if cx != nil && cx.Disposed() {
		return
	}
	reply := func(list []Device, err error) {
		deliver(cx, func() { done(list, err) })
	}
	if h := boundHost(cx); h != nil {
		if h.Devices != nil {
			h.Devices(reply)
			return
		}
		reply(nil, ErrUnsupported)
		return
	}
	if !platformSupported() {
		reply(nil, ErrUnsupported)
		return
	}
	platformDevices(reply)
}

// Frames starts streaming raw video frames from the camera configured in o.
// frame runs on a capture goroutine (not the engine goroutine) for each
// delivered frame; hop with cx.Post before touching reactive signals.
//
// Calling the returned stop function ends the stream and triggers done(nil) on
// cx's engine goroutine. If startup fails or the system ends the stream
// (camera unplugged, preempted, or permission revoked), done receives the
// error. Disposing cx also stops an active stream.
func Frames(cx *core.Scope, o Options, frame func(Frame), done func(error)) (stop func()) {
	if cx != nil && cx.Disposed() {
		return func() {}
	}
	var doneOnce sync.Once
	var lc *captureLifecycle
	finish := func(err error) {
		doneOnce.Do(func() {
			if lc != nil {
				lc.detach()
			}
			if done != nil {
				deliver(cx, func() { done(err) })
			}
		})
	}
	if frame == nil {
		finish(fmt.Errorf("%w: frame callback is required", ErrInvalidOptions))
		return func() {}
	}
	if err := validateOptions(o); err != nil {
		finish(err)
		return func() {}
	}
	o = normalizeOptions(o)

	if h := boundHost(cx); h != nil {
		if h.Frames == nil {
			finish(ErrUnsupported)
			return func() {}
		}
		lc = newCaptureLifecycle(cx)
		lc.bind(h.Frames(o, frame, finish))
		return lc.stop
	}
	if !platformSupported() {
		finish(ErrUnsupported)
		return func() {}
	}
	lc = newCaptureLifecycle(cx)
	lc.bind(platformFrames(o, frame, finish))
	return lc.stop
}

type captureLifecycle struct {
	mu         sync.Mutex
	stopped    bool
	inner      func()
	cx         *core.Scope
	remove     func()
	detachOnce sync.Once
}

func newCaptureLifecycle(cx *core.Scope) *captureLifecycle {
	lc := &captureLifecycle{cx: cx}
	lc.remove = attachCleanup(cx, lc.stop)
	return lc
}

func (lc *captureLifecycle) bind(inner func()) {
	if inner == nil {
		return
	}
	lc.mu.Lock()
	if lc.stopped {
		lc.mu.Unlock()
		inner()
		return
	}
	lc.inner = inner
	lc.mu.Unlock()
}

func (lc *captureLifecycle) detach() {
	lc.detachOnce.Do(func() {
		if lc.remove != nil {
			deliver(lc.cx, lc.remove)
		}
	})
}

func (lc *captureLifecycle) stop() {
	lc.mu.Lock()
	if lc.stopped {
		lc.mu.Unlock()
		return
	}
	lc.stopped = true
	inner := lc.inner
	lc.inner = nil
	lc.mu.Unlock()
	lc.detach()
	if inner != nil {
		inner()
	}
}

func boundHost(cx *core.Scope) *testHost {
	if cx == nil {
		return nil
	}
	root, _, _ := core.FrameState(cx)
	if root == nil {
		return nil
	}
	return driver.CameraFor[*testHost](root)
}

func deliver(cx *core.Scope, fn func()) {
	if fn == nil {
		return
	}
	if cx == nil {
		fn()
		return
	}
	cx.Post(fn)
}

func attachCleanup(cx *core.Scope, fn func()) func() {
	if cx == nil || fn == nil {
		return nil
	}
	if driver.ScopeCleanup != nil {
		return driver.ScopeCleanup(cx, fn)
	}
	cx.Cleanup(fn)
	return nil
}

func validateOptions(o Options) error {
	if o.Width < 0 || o.Height < 0 || (o.Width == 0) != (o.Height == 0) {
		return fmt.Errorf("%w: Width and Height must both be zero or both positive", ErrInvalidOptions)
	}
	if o.FPS < 0 {
		return fmt.Errorf("%w: FPS must be non-negative", ErrInvalidOptions)
	}
	if o.Facing > FacingExternal {
		return fmt.Errorf("%w: unsupported facing %d", ErrInvalidOptions, o.Facing)
	}
	if o.Format > FormatI420 {
		return fmt.Errorf("%w: unsupported pixel format %d", ErrInvalidOptions, o.Format)
	}
	return nil
}

func normalizeOptions(o Options) Options {
	if o.FPS <= 0 {
		o.FPS = defaultFPS
	}
	return o
}

// selectDevice resolves a device from list according to id and facing:
// an explicit id must match exactly; otherwise a non-zero facing picks a
// matching device (preferring Default); otherwise the Default device (or the
// first device if none is marked Default) is returned.
func selectDevice(devices []Device, id DeviceID, facing Facing) (Device, bool) {
	if len(devices) == 0 {
		return Device{}, false
	}
	if id != "" {
		for _, d := range devices {
			if d.ID == id {
				return d, true
			}
		}
		return Device{}, false
	}
	if facing != FacingUnknown {
		var first Device
		var found bool
		for _, d := range devices {
			if d.Facing == facing {
				if d.Default {
					return d, true
				}
				if !found {
					first = d
					found = true
				}
			}
		}
		return first, found
	}
	for _, d := range devices {
		if d.Default {
			return d, true
		}
	}
	return devices[0], true
}
