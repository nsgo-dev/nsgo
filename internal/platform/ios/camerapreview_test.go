//go:build ios && !tvos && nsgotest

package ios

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestCameraPreviewWithoutUsageDescriptionShowsNothing mounts core.CameraPreview's
// component on iOS: its UIView hosts an AVCaptureVideoPreviewLayer sublayer
// whose videoGravity follows "resizeMode" and frame follows layoutSubviews,
// and an app without NSCameraUsageDescription is never prompted (avoiding a
// TCC abort), reporting "denied" with no session and coalescing prop updates.
func TestCameraPreviewWithoutUsageDescriptionShowsNothing(t *testing.T) {
	saved := cameraPreviewDeclared
	cameraPreviewDeclared = func() bool { return false }
	defer func() { cameraPreviewDeclared = saved }()

	errs := make(chan driver.CameraPreviewError, 4)
	cx := driver.NewNativeContext(func(name string, data any) {
		if e, ok := data.(driver.CameraPreviewError); ok && name == "error" {
			errs <- e
		}
	}, func(driver.Size) {})

	var p *cameraPreview
	onMainSync(func() {
		c := newCameraPreview(cx)
		if c == nil {
			t.Skip("AVFoundation's capture classes are missing")
		}
		p = c.(*cameraPreview)
		p.SetProp("device", "")
		p.SetProp("mirrored", true)
		p.SetProp("resizeMode", "contain")

		if objc.Send[bool](p.view, sel("isUserInteractionEnabled")) {
			t.Error("preview UIView should have userInteractionEnabled = false")
		}
		if !objc.Send[bool](p.layer, sel("isKindOfClass:"), objc.ID(apple.Class("AVCaptureVideoPreviewLayer"))) {
			t.Fatal("preview layer is not an AVCaptureVideoPreviewLayer")
		}
		if p.layer.Send(sel("superlayer")) != p.view.Send(selLayer) {
			t.Fatal("preview layer is not a sublayer of the preview view's layer")
		}
		if got := apple.GoString(p.layer.Send(sel("videoGravity"))); got != "AVLayerVideoGravityResizeAspect" {
			t.Errorf("contain: gravity = %q, want AVLayerVideoGravityResizeAspect", got)
		}
		p.SetProp("resizeMode", "stretch")
		if got := apple.GoString(p.layer.Send(sel("videoGravity"))); got != "AVLayerVideoGravityResize" {
			t.Errorf("stretch: gravity = %q, want AVLayerVideoGravityResize", got)
		}
		p.SetProp("resizeMode", "cover")
		if got := apple.GoString(p.layer.Send(sel("videoGravity"))); got != "AVLayerVideoGravityResizeAspectFill" {
			t.Errorf("cover: gravity = %q, want AVLayerVideoGravityResizeAspectFill", got)
		}

		p.view.Send(selSetFrame, apple.Rect(0, 0, 180, 120))
		p.view.Send(sel("layoutSubviews"))
		lf := objc.Send[apple.CGRect](p.layer, sel("frame"))
		if lf.Size.Width != 180 || lf.Size.Height != 120 {
			t.Errorf("layer frame = %+v, want 180x120", lf)
		}
	})
	defer onMainSync(func() {
		if p != nil {
			p.Close()
		}
	})

	waitErr := func() driver.CameraPreviewError {
		t.Helper()
		select {
		case e := <-errs:
			return e
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for CameraPreview error")
			return driver.CameraPreviewError{}
		}
	}

	if e := waitErr(); e.Reason != "denied" {
		t.Fatalf("error = %+v, want denied", e)
	}
	onMainSync(func() {
		if p.opened != 1 || p.stop != nil || p.layer.Send(sel("session")) != 0 {
			t.Errorf("opened=%d session=%v, want 1 and none", p.opened, p.stop != nil)
		}
		p.SetProp("device", "front")
		p.SetProp("device", "back")
	})
	if e := waitErr(); e.Reason != "denied" {
		t.Fatalf("another device: error = %+v, want denied", e)
	}
	onMainSync(func() {
		if p.opened != 2 {
			t.Errorf("opened = %d after coalesced device changes, want 2", p.opened)
		}
	})
}

// TestCameraPreviewRefusedShowsNothingAndFollowsDevices drives the iOS
// permission, device-change, stale-callback, and runtime-error paths with
// stubbed hooks, matching macOS's camerapreview_test.go.
func TestCameraPreviewRefusedShowsNothingAndFollowsDevices(t *testing.T) {
	savedDeclared, savedRequest, savedObserve, savedDevice := cameraPreviewDeclared, cameraPreviewRequest, cameraPreviewObserve, cameraPreviewDevice
	defer func() {
		cameraPreviewDeclared, cameraPreviewRequest, cameraPreviewObserve, cameraPreviewDevice = savedDeclared, savedRequest, savedObserve, savedDevice
	}()

	cameraPreviewDeclared = func() bool { return true }
	cameraPreviewDevice = func(string) objc.ID { return 0 }
	requests := make(chan func(int), 4)
	cameraPreviewRequest = func(answer func(int)) { requests <- answer }

	var devices func()
	var failed func(objc.ID)
	unobserved := false
	cameraPreviewObserve = func(d func(), f func(objc.ID)) func() {
		devices, failed = d, f
		return func() { unobserved = true }
	}

	errs := make(chan driver.CameraPreviewError, 4)
	cx := driver.NewNativeContext(func(name string, data any) {
		if e, ok := data.(driver.CameraPreviewError); ok && name == "error" {
			errs <- e
		}
	}, func(driver.Size) {})

	var p *cameraPreview
	onMainSync(func() {
		c := newCameraPreview(cx)
		if c == nil {
			t.Skip("AVFoundation's capture classes are missing")
		}
		p = c.(*cameraPreview)
		p.SetProp("device", "no such camera")
	})

	waitReq := func() func(int) {
		t.Helper()
		select {
		case fn := <-requests:
			return fn
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for permission request")
			return nil
		}
	}
	waitErr := func() driver.CameraPreviewError {
		t.Helper()
		select {
		case e := <-errs:
			return e
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for CameraPreview error")
			return driver.CameraPreviewError{}
		}
	}

	// Refusal reports "denied" with no session and is not retried on device changes.
	waitReq()(driver.PermissionDenied)
	if e := waitErr(); e.Reason != "denied" {
		t.Fatalf("refused: error = %+v, want denied", e)
	}
	onMainSync(func() {
		if p.stop != nil || p.layer.Send(sel("session")) != 0 {
			t.Error("a refused preview has a session")
		}
		devices()
		if p.pending || p.opened != 1 {
			t.Errorf("device change reopened refused preview: pending=%v opened=%d", p.pending, p.opened)
		}
		p.SetProp("device", "another missing camera")
	})

	// Stale permission callback for a previous device is dropped; current proceeds.
	stale := waitReq()
	onMainSync(func() { p.SetProp("device", "no such camera") })
	current := waitReq()
	stale(driver.PermissionGranted)
	current(driver.PermissionGranted)
	if e := waitErr(); e.Reason != "not-found" {
		t.Fatalf("granted missing camera: error = %+v, want not-found", e)
	}
	onMainSync(func() {
		if p.opened != 3 || p.shown != 0 || p.stop != nil {
			t.Errorf("opened=%d shown=%v stop=%v, want 3, 0, nil", p.opened, p.shown, p.stop != nil)
		}
		// Still missing -> device change does not reopen.
		devices()
		if p.pending {
			t.Error("device change reopened preview whose camera is still missing")
		}
		// Runtime error for an unrelated session is ignored.
		other := objc.ID(apple.Class("NSObject")).Send(selNew)
		failed(other)
		other.Send(selRelease)
		// Previously shown camera unplugged -> device change reopens.
		p.shown = objc.ID(apple.Class("NSObject")).Send(selNew)
		devices()
		if !p.pending {
			t.Error("device change did not reopen preview whose camera went away")
		}
	})

	// Late permission callback after Close is dropped cleanly.
	late := waitReq()
	onMainSync(func() { p.Close() })
	late(driver.PermissionGranted)
	onMainSync(func() {}) // drain main queue
	select {
	case e := <-errs:
		t.Errorf("unexpected error after Close: %+v", e)
	default:
	}
	if !unobserved {
		t.Error("Close did not stop observing devices")
	}
}
