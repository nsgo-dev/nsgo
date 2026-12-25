package nsgotest_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/camera"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCameraDevicesPermissionsAndUnsupported(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	if !camera.Supported(scope) {
		t.Fatal("camera.Supported = false, want true by default in nsgotest")
	}

	wantDevs := []camera.Device{
		{ID: "front-cam", Name: "FaceTime HD", Facing: camera.FacingFront},
		{ID: "back-cam", Name: "Back Wide", Facing: camera.FacingBack, Default: true},
	}
	app.SetCameraDevices(wantDevs...)

	var gotDevs []camera.Device
	var gotErr error
	camera.Devices(scope, func(list []camera.Device, err error) {
		gotDevs, gotErr = list, err
	})
	app.Settle()
	if gotErr != nil || len(gotDevs) != 2 || gotDevs[0].ID != "front-cam" || !gotDevs[1].Default {
		t.Fatalf("Devices = (%+v, %v), want %+v", gotDevs, gotErr, wantDevs)
	}

	// Explicit SetCameraDenied refuses both Devices and Frames.
	app.SetCameraDenied(true)
	camera.Devices(scope, func(list []camera.Device, err error) {
		gotDevs, gotErr = list, err
	})
	app.Settle()
	if !errors.Is(gotErr, camera.ErrDenied) {
		t.Fatalf("Devices when denied = %v, want ErrDenied", gotErr)
	}
	var frameErr error
	stop := camera.Frames(scope, camera.Options{}, func(camera.Frame) {}, func(err error) { frameErr = err })
	stop()
	app.Settle()
	if !errors.Is(frameErr, camera.ErrDenied) {
		t.Fatalf("Frames when denied = %v, want ErrDenied", frameErr)
	}

	// core.PermissionCamera denial in app.Permissions also causes ErrDenied.
	app.SetCameraDenied(false)
	app.Permissions[core.PermissionCamera] = core.PermissionDenied
	frameErr = nil
	camera.Frames(scope, camera.Options{}, func(camera.Frame) {}, func(err error) { frameErr = err })
	app.Settle()
	if !errors.Is(frameErr, camera.ErrDenied) {
		t.Fatalf("Frames with PermissionCamera denied = %v, want ErrDenied", frameErr)
	}
	app.Permissions[core.PermissionCamera] = core.PermissionGranted

	// Unsupported mode reports Supported == false and ErrUnsupported.
	app.SetCameraSupported(false)
	if camera.Supported(scope) {
		t.Fatal("camera.Supported = true after SetCameraSupported(false)")
	}
	camera.Devices(scope, func(_ []camera.Device, err error) { gotErr = err })
	app.Settle()
	if !errors.Is(gotErr, camera.ErrUnsupported) {
		t.Fatalf("Devices when unsupported = %v, want ErrUnsupported", gotErr)
	}
}

func TestCameraDeviceSelectionFormatFPSAndFrames(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	app.SetCameraDevices(
		camera.Device{ID: "front-0", Name: "Front", Facing: camera.FacingFront},
		camera.Device{ID: "back-0", Name: "Back", Facing: camera.FacingBack, Default: true},
	)

	// Missing explicit device ID returns ErrNotFound.
	var notFoundErr error
	camera.Frames(scope, camera.Options{Device: "no-such-cam"}, func(camera.Frame) {}, func(err error) {
		notFoundErr = err
	})
	app.Settle()
	if !errors.Is(notFoundErr, camera.ErrNotFound) {
		t.Fatalf("missing device error = %v, want ErrNotFound", notFoundErr)
	}

	// Select front camera by Facing with NV12 format, 640x480, 60 FPS hints.
	var mu sync.Mutex
	var received []camera.Frame
	var doneCalls int
	var doneErr error
	stop := camera.Frames(scope, camera.Options{
		Facing: camera.FacingFront,
		Width:  640,
		Height: 480,
		FPS:    60,
		Format: camera.FormatNV12,
	}, func(f camera.Frame) {
		mu.Lock()
		received = append(received, f)
		mu.Unlock()
	}, func(err error) {
		doneCalls++
		doneErr = err
	})
	app.Settle()

	if !app.CameraStreaming() {
		t.Fatal("CameraStreaming() = false after starting stream")
	}
	selDev, ok := app.CameraSelectedDevice()
	if !ok || selDev.ID != "front-0" {
		t.Fatalf("CameraSelectedDevice = (%+v, %v), want front-0", selDev, ok)
	}
	opts, ok := app.CameraOptions()
	if !ok || opts.Width != 640 || opts.Height != 480 || opts.FPS != 60 || opts.Format != camera.FormatNV12 {
		t.Fatalf("CameraOptions = (%+v, %v)", opts, ok)
	}

	app.EmitCameraFrame(camera.Frame{Rotation: 90})
	app.EmitCameraFrame(camera.Frame{Rotation: 90})

	mu.Lock()
	if len(received) != 2 {
		mu.Unlock()
		t.Fatalf("received %d frames, want 2", len(received))
	}
	f0, f1 := received[0], received[1]
	mu.Unlock()

	if f0.Format != camera.FormatNV12 || f0.Width != 640 || f0.Height != 480 || !f0.Mirrored || f0.Rotation != 90 {
		t.Fatalf("frame 0 = %+v", f0)
	}
	if len(f0.PlaneBytes(0)) != 640*480 || len(f0.PlaneBytes(1)) != 640*240 {
		t.Fatalf("NV12 planes unexpected: Y=%d UV=%d", len(f0.PlaneBytes(0)), len(f0.PlaneBytes(1)))
	}
	if f1.Timestamp <= f0.Timestamp {
		t.Fatalf("timestamps did not advance: f0=%v f1=%v", f0.Timestamp, f1.Timestamp)
	}

	// Idempotent stop finishes once with nil error.
	stop()
	stop()
	app.Settle()
	if app.CameraStreaming() {
		t.Fatal("CameraStreaming() = true after stop()")
	}
	if doneCalls != 1 || doneErr != nil {
		t.Fatalf("doneCalls=%d doneErr=%v, want 1 and nil", doneCalls, doneErr)
	}
}

func TestCameraInterruptionAndScopeCleanup(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.SetCameraDevices(camera.Device{ID: "cam0", Name: "Cam", Facing: camera.FacingBack, Default: true})

	// 1. System interruption delivers ErrInterrupted and ends streaming.
	var intErr error
	camera.Frames(scope, camera.Options{Format: camera.FormatI420}, func(camera.Frame) {}, func(err error) {
		intErr = err
	})
	app.Settle()
	app.EmitCameraFrame(camera.Frame{})
	app.InterruptCamera(nil)
	if !errors.Is(intErr, camera.ErrInterrupted) {
		t.Fatalf("InterruptCamera(nil) error = %v, want ErrInterrupted", intErr)
	}
	if app.CameraStreaming() {
		t.Fatal("CameraStreaming() = true after InterruptCamera")
	}

	// 2. Disposing a child scope automatically stops its camera stream.
	var childStopErr error
	var childDone int
	child := scope.Child()
	camera.Frames(child, camera.Options{}, func(camera.Frame) {}, func(err error) {
		childDone++
		childStopErr = err
	})
	app.Settle()
	if !app.CameraStreaming() {
		t.Fatal("CameraStreaming() = false on child scope")
	}
	child.Dispose()
	app.Settle()
	if app.CameraStreaming() {
		t.Fatal("CameraStreaming() = true after child scope disposal")
	}
	if childDone != 0 && childStopErr != nil {
		t.Fatalf("unexpected child stop error: %v", childStopErr)
	}
}
