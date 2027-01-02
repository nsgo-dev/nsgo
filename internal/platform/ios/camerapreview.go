//go:build ios

package ios

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

// iosCamera tracks camera availability and discovered video capture devices
// for Env.CameraPreview and Env.Cameras lazily on first read.
var iosCamera = &apple.CameraWatch{}

// cameraPreview is core.CameraPreview's component on iOS: a UIView hosting an
// AVCaptureVideoPreviewLayer sublayer backed by an AVCaptureSession for the
// camera named by its "device" prop once camera permission is granted.
type cameraPreview struct {
	cx          *driver.NativeContext
	view, layer objc.ID
	device      string
	mirrored    bool
	// opened counts open attempts so stale permission callbacks or session
	// failures arriving after a device change or Close are dropped.
	opened  int
	pending bool
	denied  bool
	// session and shown are the active session and its retained AVCaptureDevice.
	session, shown objc.ID
	stop           func()
	unobserve      func()
	closed         bool
}

var (
	cameraPreviewViewOnce  sync.Once
	cameraPreviewViewClass objc.Class
	cameraPreviews         = map[objc.ID]*cameraPreview{}
)

// Overridable hooks for unit testing without hardware or TCC prompts.
var (
	cameraPreviewDeclared = func() bool { return privacy.DeclaresUsage("NSCameraUsageDescription") }
	cameraPreviewRequest  = func(answer func(status int)) { privacy.Request(driver.PermissionCamera, answer) }
	cameraPreviewObserve  = apple.ObserveCameraPreview
	cameraPreviewDevice   = apple.CameraDevice
)

var warnUndeclaredCameraPreviewOnce sync.Once

func warnUndeclaredCameraPreview() {
	warnUndeclaredCameraPreviewOnce.Do(func() {
		logging.Errorf("nsgo: a camera preview needs NSCameraUsageDescription in the app's Info.plist (nsgo.yaml's apple.info)")
	})
}

func registerCameraPreviewView() {
	cameraPreviewViewClass = register("NsgoCameraPreviewView", apple.Class("UIView"), nil, []objc.MethodDef{
		{
			Cmd: sel("layoutSubviews"),
			Fn: func(self objc.ID, cmd objc.SEL) {
				apple.Super(self, cmd)
				if p := cameraPreviews[self]; p != nil && !p.closed {
					bounds := objc.Send[apple.CGRect](self, selBounds)
					apple.WithoutAnimation(func() {
						p.layer.Send(selSetFrame, bounds)
					})
					p.syncConnection()
				}
			},
		},
		{
			Cmd: sel("didMoveToWindow"),
			Fn: func(self objc.ID, cmd objc.SEL) {
				apple.Super(self, cmd)
				if p := cameraPreviews[self]; p != nil && !p.closed {
					p.syncConnection()
				}
			},
		},
	})
}

func newCameraPreview(cx *driver.NativeContext) driver.NativeComponent {
	if onTV() || !apple.CaptureLoaded() {
		return nil
	}
	cameraPreviewViewOnce.Do(registerCameraPreviewView)
	view := objc.ID(cameraPreviewViewClass).Send(selNew)
	view.Send(sel("setUserInteractionEnabled:"), false)
	layer := objc.ID(apple.Class("AVCaptureVideoPreviewLayer")).Send(selNew)
	layer.Send(sel("setVideoGravity:"), apple.NSString(cameraPreviewGravity("cover")))
	view.Send(selLayer).Send(sel("addSublayer:"), layer)

	p := &cameraPreview{cx: cx, view: view, layer: layer}
	cameraPreviews[view] = p
	p.unobserve = cameraPreviewObserve(p.devicesChanged, p.sessionFailed)
	// Defer opening to the next main-queue turn so initial props from the first
	// commit arrive before the session starts.
	p.scheduleOpen()
	return p
}

func (p *cameraPreview) View() any { return p.view }

func (p *cameraPreview) SetProp(name string, value any) {
	switch name {
	case "device":
		device, _ := value.(string)
		if device != p.device {
			p.device = device
			p.scheduleOpen()
		}
	case "mirrored":
		p.mirrored, _ = value.(bool)
		p.syncConnection()
	case "resizeMode":
		p.layer.Send(sel("setVideoGravity:"), apple.NSString(cameraPreviewGravity(value)))
	}
}

func (*cameraPreview) Command(string, any) {}

func (p *cameraPreview) Close() {
	if p.closed {
		return
	}
	p.closed = true
	delete(cameraPreviews, p.view)
	if p.unobserve != nil {
		p.unobserve()
		p.unobserve = nil
	}
	p.stopSession()
	p.layer.Send(sel("removeFromSuperlayer"))
	p.view.Send(selRelease)
	p.layer.Send(selRelease)
	p.view = 0
	p.layer = 0
}

func (p *cameraPreview) scheduleOpen() {
	if p.pending || p.closed {
		return
	}
	p.pending = true
	apple.OnMain(func() {
		p.pending = false
		p.openSession()
	})
}

func (p *cameraPreview) openSession() {
	if p.closed {
		return
	}
	p.stopSession()
	p.opened++
	opened := p.opened
	p.denied = false
	if !cameraPreviewDeclared() {
		warnUndeclaredCameraPreview()
		p.denied = true
		p.reportError("denied", "the app declares no NSCameraUsageDescription")
		return
	}
	cameraPreviewRequest(func(status int) {
		apple.OnMain(func() {
			if p.closed || p.opened != opened {
				return
			}
			if status != driver.PermissionGranted {
				p.denied = true
				p.reportError("denied", "camera access denied")
				return
			}
			p.startCapture()
		})
	})
}

func (p *cameraPreview) devicesChanged() {
	if p.closed || p.pending || p.denied {
		return
	}
	if cameraPreviewDevice(p.device) != p.shown {
		p.scheduleOpen()
	}
}

func (p *cameraPreview) sessionFailed(session objc.ID) {
	if p.closed || session == 0 || session != p.session {
		return
	}
	p.stopSession()
	p.reportError("failed", "the camera stopped")
}

func (p *cameraPreview) startCapture() {
	device := cameraPreviewDevice(p.device)
	if device == 0 {
		why := "no camera is connected"
		if p.device != "" {
			why = fmt.Sprintf("the camera %q is not connected", p.device)
		}
		p.reportError("not-found", why)
		return
	}
	session, why := apple.NewPreviewCapture(device)
	if why != "" {
		p.reportError("failed", why)
		return
	}
	p.layer.Send(sel("setSession:"), session)
	p.session = session
	p.shown = device.Send(sel("retain"))
	p.syncConnection()
	opened := p.opened
	p.stop = apple.StartCapture(session, nil, func() {
		if p.opened == opened && !p.closed {
			p.reportError("failed", "the camera cannot be used")
		}
	})
}

func (p *cameraPreview) syncConnection() {
	if p.layer == 0 {
		return
	}
	conn := p.layer.Send(sel("connection"))
	if conn == 0 {
		return
	}
	if orient := previewInterfaceOrientation(p.view); orient != 0 && objc.Send[bool](conn, sel("isVideoOrientationSupported")) {
		conn.Send(sel("setVideoOrientation:"), orient)
	}
	apple.ApplyPreviewMirroring(p.layer, p.mirrored)
}

func previewInterfaceOrientation(view objc.ID) int {
	if view == 0 {
		return 0
	}
	win := view.Send(sel("window"))
	if win == 0 || !objc.Send[bool](win, sel("respondsToSelector:"), sel("windowScene")) {
		return 0
	}
	scene := win.Send(sel("windowScene"))
	if scene == 0 || !objc.Send[bool](scene, sel("respondsToSelector:"), sel("interfaceOrientation")) {
		return 0
	}
	return cameraPreviewVideoOrientation(objc.Send[int](scene, sel("interfaceOrientation")))
}

func (p *cameraPreview) stopSession() {
	if p.shown != 0 {
		p.shown.Send(selRelease)
		p.shown = 0
	}
	p.session = 0
	if p.stop == nil {
		return
	}
	if p.layer != 0 {
		p.layer.Send(sel("setSession:"), objc.ID(0))
	}
	p.stop()
	p.stop = nil
}

func (p *cameraPreview) reportError(reason, message string) {
	p.cx.Emit("error", driver.CameraPreviewError{Reason: reason, Message: message})
}
