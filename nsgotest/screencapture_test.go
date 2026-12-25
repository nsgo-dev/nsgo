package nsgotest_test

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/screencapture"
)

func TestScreenCaptureDisplaysWindowsAndPermissions(t *testing.T) {
	t.Parallel()
	var (
		gotDisplays []screencapture.Display
		gotWindows  []screencapture.Window
		gotErr      error
		appScope    *core.Scope
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appScope = cx
		return core.View{Children: []core.Node{
			core.View{TestID: "list-displays", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				screencapture.Displays(cx, func(list []screencapture.Display, err error) {
					gotDisplays, gotErr = list, err
				})
			}},
			core.View{TestID: "list-windows", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				screencapture.Windows(cx, func(list []screencapture.Window, err error) {
					gotWindows, gotErr = list, err
				})
			}},
		}}
	})

	if !screencapture.Supported(appScope) {
		t.Fatal("Supported = false in headless nsgotest app, want true")
	}

	app.SetScreenDisplays(screencapture.Display{
		ID:    "69733248",
		Name:  "Built-in Display",
		Frame: core.Bounds{Size: core.Size{Width: 1440, Height: 900}},
		Scale: 2,
		Main:  true,
	})
	app.SetScreenWindows(screencapture.Window{
		ID:       101,
		Title:    "Terminal",
		AppName:  "Terminal",
		BundleID: "com.apple.Terminal",
		PID:      999,
		Frame:    core.Bounds{Origin: core.Point{X: 100, Y: 100}, Size: core.Size{Width: 800, Height: 600}},
		OnScreen: true,
	})

	app.Press("id:list-displays")
	if gotErr != nil || len(gotDisplays) != 1 || gotDisplays[0].ID != "69733248" {
		t.Fatalf("Displays = (%+v, %v), want 1 display with ID 69733248", gotDisplays, gotErr)
	}

	app.Press("id:list-windows")
	if gotErr != nil || len(gotWindows) != 1 || gotWindows[0].ID != 101 || gotWindows[0].AppName != "Terminal" {
		t.Fatalf("Windows = (%+v, %v), want 1 window with ID 101", gotWindows, gotErr)
	}

	// Denied reports ErrDenied, not empty success.
	app.SetScreenCaptureDenied(true)
	app.Press("id:list-displays")
	if !errors.Is(gotErr, screencapture.ErrDenied) || len(gotDisplays) != 0 {
		t.Fatalf("denied Displays = (%+v, %v), want ErrDenied", gotDisplays, gotErr)
	}
	app.Press("id:list-windows")
	if !errors.Is(gotErr, screencapture.ErrDenied) || len(gotWindows) != 0 {
		t.Fatalf("denied Windows = (%+v, %v), want ErrDenied", gotWindows, gotErr)
	}

	// Unsupported reports ErrUnsupported.
	app.SetScreenCaptureDenied(false)
	app.SetScreenCaptureSupported(false)
	if screencapture.Supported(appScope) {
		t.Fatal("Supported = true after SetScreenCaptureSupported(false)")
	}
	app.Press("id:list-displays")
	if !errors.Is(gotErr, screencapture.ErrUnsupported) {
		t.Fatalf("unsupported Displays err = %v, want ErrUnsupported", gotErr)
	}
}

func TestScreenCaptureFramesStreamAndStop(t *testing.T) {
	t.Parallel()
	var (
		received  atomic.Int32
		lastW     atomic.Int32
		lastH     atomic.Int32
		doneCount atomic.Int32
		doneErr   error
		stopFn    func()
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "start", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				stopFn = screencapture.Frames(cx, screencapture.Options{
					Display:     "1",
					Region:      image.Rect(0, 0, 320, 180),
					FPS:         30,
					Cursor:      true,
					ExcludeSelf: true,
				}, func(f screencapture.Frame) {
					received.Add(1)
					lastW.Store(int32(f.Width))
					lastH.Store(int32(f.Height))
				}, func(err error) {
					doneErr = err
					doneCount.Add(1)
				})
			}},
			core.View{TestID: "stop", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				if stopFn != nil {
					stopFn()
				}
			}},
		}}
	})
	app.SetScreenDisplays(screencapture.Display{
		ID:    "1",
		Frame: core.Bounds{Size: core.Size{Width: 1440, Height: 900}},
		Scale: 2,
		Main:  true,
	})

	app.Press("id:start")
	if !app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == true")
	}
	opts, ok := app.ScreenCaptureOptions()
	if !ok || !opts.Cursor || !opts.ExcludeSelf || opts.FPS != 30 {
		t.Fatalf("ScreenCaptureOptions() = (%+v, %t)", opts, ok)
	}

	app.EmitScreenFrame(screencapture.Frame{})
	app.EmitScreenFrame(screencapture.Frame{})
	if received.Load() != 2 || lastW.Load() != 640 || lastH.Load() != 360 {
		t.Fatalf("received=%d size=%dx%d, want 2 frames of 640x360", received.Load(), lastW.Load(), lastH.Load())
	}

	app.Press("id:stop")
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after stop")
	}
	if doneCount.Load() != 1 || doneErr != nil {
		t.Fatalf("doneCount=%d doneErr=%v, want 1 and nil", doneCount.Load(), doneErr)
	}
}

func TestScreenCaptureRecordStopAndSystemInterrupt(t *testing.T) {
	t.Parallel()
	var (
		gotRec  screencapture.Recording
		gotErr  error
		stopFn  func()
		recName = "demo.mp4"
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		status := core.NewSignal(cx, "idle")
		return core.View{Children: []core.Node{
			core.Text{TestID: "status", ContentFunc: status.Get},
			core.View{TestID: "record", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				status.Set("recording")
				stopFn = screencapture.Record(cx, recName, screencapture.Options{
					Window: 77,
					FPS:    30,
					Cursor: true,
					Codec:  screencapture.CodecHEVC,
				}, func(rec screencapture.Recording, err error) {
					gotRec, gotErr = rec, err
					if err != nil {
						status.Set("error")
					} else {
						status.Set(fmt.Sprintf("saved:%d", rec.Frames))
					}
				})
			}},
			core.View{TestID: "stop", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				if stopFn != nil {
					stopFn()
				}
			}},
		}}
	})
	app.SetScreenWindows(screencapture.Window{
		ID:    77,
		Title: "Browser",
		Frame: core.Bounds{Size: core.Size{Width: 800, Height: 600}},
	})

	// Normal recording flow with stop.
	app.Press("id:record")
	for range 10 {
		app.EmitScreenFrame(screencapture.Frame{})
	}
	app.Press("id:stop")
	if gotErr != nil {
		t.Fatalf("Record err = %v, want nil", gotErr)
	}
	if gotRec.Width != 800 || gotRec.Height != 600 || gotRec.Frames != 10 {
		t.Fatalf("gotRec = %+v, want 800x600 10 frames", gotRec)
	}
	if gotRec.Duration < 300*time.Millisecond || gotRec.Duration > 400*time.Millisecond {
		t.Fatalf("gotRec.Duration = %v, want ~333ms", gotRec.Duration)
	}
	if got := app.Find("id:status").Text; got != "saved:10" {
		t.Fatalf("status text = %q, want saved:10", got)
	}
	if runtime.GOOS != "js" {
		if info, err := os.Stat(gotRec.Path); err != nil || info.Size() == 0 {
			t.Fatalf("recording file missing: info=%v err=%v", info, err)
		}
	}

	// Duplicate filename fails with fs.ErrExist.
	if runtime.GOOS != "js" {
		app.Press("id:record")
		if !errors.Is(gotErr, fs.ErrExist) {
			t.Fatalf("duplicate Record err = %v, want fs.ErrExist", gotErr)
		}
	}

	// System interruption (display unplugged / permission revoked) reports error AND still finalizes file.
	recName = "interrupted.mov"
	app.Press("id:record")
	for range 5 {
		app.EmitScreenFrame(screencapture.Frame{})
	}
	app.InterruptScreenCapture(screencapture.ErrInterrupted)
	if !errors.Is(gotErr, screencapture.ErrInterrupted) {
		t.Fatalf("interrupted err = %v, want ErrInterrupted", gotErr)
	}
	if gotRec.Frames != 5 || gotRec.Path == "" {
		t.Fatalf("interrupted rec = %+v, want non-empty Path and 5 frames", gotRec)
	}
	if runtime.GOOS != "js" {
		if info, err := os.Stat(gotRec.Path); err != nil || info.Size() == 0 {
			t.Fatalf("interrupted recording file missing: info=%v err=%v", info, err)
		}
	}
	if recs := app.ScreenRecordings(); len(recs) != 2 {
		t.Fatalf("ScreenRecordings() len = %d, want 2", len(recs))
	}
}

func TestScreenCaptureTargetNotFound(t *testing.T) {
	t.Parallel()
	var gotErr error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{TestID: "start", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
			screencapture.Record(cx, "missing.mp4", screencapture.Options{Display: "missing"}, func(_ screencapture.Recording, err error) {
				gotErr = err
			})
		}}
	})
	app.Press("id:start")
	if !errors.Is(gotErr, screencapture.ErrNotFound) {
		t.Fatalf("Record missing display err = %v, want ErrNotFound", gotErr)
	}
}

func TestScreenCaptureScopeDisposalStopsStream(t *testing.T) {
	t.Parallel()
	var (
		frames    atomic.Int32
		doneCount atomic.Int32
		show      *core.Signal[bool]
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, true)
		return core.Show{
			When: show.Get,
			Then: func(child *core.Scope) core.Node {
				return core.View{TestID: "start", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
					child.Run(func() {
						screencapture.Frames(child, screencapture.Options{Display: "1"}, func(screencapture.Frame) {
							frames.Add(1)
						}, func(error) {
							doneCount.Add(1)
						})
					})
				}}
			},
		}
	})
	app.SetScreenDisplays(screencapture.Display{ID: "1", Frame: core.Bounds{Size: core.Size{Width: 1280, Height: 720}}, Scale: 1})
	app.Press("id:start")
	if !app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == true")
	}
	app.Post(func() { show.Set(false) })
	app.Settle()
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after owning scope disposed")
	}
	// Further emitted frames must not be delivered, and done is skipped on the disposed scope.
	app.EmitScreenFrame(screencapture.Frame{})
	if frames.Load() != 0 {
		t.Fatalf("frames = %d after disposal, want 0", frames.Load())
	}
	if doneCount.Load() != 0 {
		t.Fatalf("doneCount = %d on disposed scope, want 0", doneCount.Load())
	}
}

func TestScreenCapturePickFramesLifecycleAndErrors(t *testing.T) {
	t.Parallel()
	var (
		received  atomic.Int32
		lastW     atomic.Int32
		lastH     atomic.Int32
		doneCount atomic.Int32
		doneErr   error
		stopFn    func()
		pickOpts  = screencapture.PickOptions{
			Sources:     screencapture.SourceWindow,
			FPS:         24,
			Cursor:      true,
			ExcludeSelf: true,
		}
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "pick", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				stopFn = screencapture.PickFrames(cx, pickOpts, func(f screencapture.Frame) {
					received.Add(1)
					lastW.Store(int32(f.Width))
					lastH.Store(int32(f.Height))
				}, func(err error) {
					doneErr = err
					doneCount.Add(1)
				})
			}},
			core.View{TestID: "stop", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
				if stopFn != nil {
					stopFn()
				}
			}},
		}}
	})
	app.SetScreenWindows(screencapture.Window{
		ID:    42,
		Title: "Editor",
		Frame: core.Bounds{Size: core.Size{Width: 1024, Height: 768}},
	})

	// User cancellation in the interactive picker reports ErrCancelled.
	app.SetScreenCapturePickError(screencapture.ErrCancelled)
	app.Press("id:pick")
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after cancelled pick")
	}
	if !errors.Is(doneErr, screencapture.ErrCancelled) {
		t.Fatalf("cancelled PickFrames err = %v, want ErrCancelled", doneErr)
	}
	gotOpts, ok := app.ScreenCapturePickOptions()
	if !ok || gotOpts.Sources != screencapture.SourceWindow || gotOpts.FPS != 24 || !gotOpts.Cursor || !gotOpts.ExcludeSelf {
		t.Fatalf("ScreenCapturePickOptions() = (%+v, %t)", gotOpts, ok)
	}

	// Permission denial reports ErrDenied.
	app.SetScreenCapturePickError(nil)
	app.SetScreenCaptureDenied(true)
	app.Press("id:pick")
	if !errors.Is(doneErr, screencapture.ErrDenied) {
		t.Fatalf("denied PickFrames err = %v, want ErrDenied", doneErr)
	}

	// Unsupported target reports ErrUnsupported.
	app.SetScreenCaptureDenied(false)
	app.SetScreenCaptureSupported(false)
	app.Press("id:pick")
	if !errors.Is(doneErr, screencapture.ErrUnsupported) {
		t.Fatalf("unsupported PickFrames err = %v, want ErrUnsupported", doneErr)
	}

	// Successful pick streams frames with window size and stops cleanly.
	app.SetScreenCaptureSupported(true)
	doneCount.Store(0)
	doneErr = errors.New("sentinel")
	app.Press("id:pick")
	if !app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == true after PickFrames")
	}
	app.EmitScreenFrame(screencapture.Frame{})
	app.EmitScreenFrame(screencapture.Frame{})
	if received.Load() != 2 || lastW.Load() != 1024 || lastH.Load() != 768 {
		t.Fatalf("received=%d size=%dx%d, want 2 frames of 1024x768", received.Load(), lastW.Load(), lastH.Load())
	}
	app.Press("id:stop")
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after stop")
	}
	if doneCount.Load() != 1 || doneErr != nil {
		t.Fatalf("doneCount=%d doneErr=%v, want 1 and nil", doneCount.Load(), doneErr)
	}

	// Aspect-preserving MaxWidth / MaxHeight bounds clamp without upscaling.
	pickOpts = screencapture.PickOptions{Sources: screencapture.SourceWindow, MaxWidth: 512}
	app.Press("id:pick")
	app.EmitScreenFrame(screencapture.Frame{})
	if lastW.Load() != 512 || lastH.Load() != 384 {
		t.Fatalf("MaxWidth clamped size = %dx%d, want 512x384", lastW.Load(), lastH.Load())
	}
	app.Press("id:stop")

	// System interruption during picked capture reports ErrInterrupted.
	pickOpts = screencapture.PickOptions{Sources: screencapture.SourceDisplay, Width: 640, Height: 360}
	app.Press("id:pick")
	app.EmitScreenFrame(screencapture.Frame{})
	if lastW.Load() != 640 || lastH.Load() != 360 {
		t.Fatalf("explicit size = %dx%d, want 640x360", lastW.Load(), lastH.Load())
	}
	app.InterruptScreenCapture(screencapture.ErrInterrupted)
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after interrupt")
	}
	if !errors.Is(doneErr, screencapture.ErrInterrupted) {
		t.Fatalf("interrupted PickFrames err = %v, want ErrInterrupted", doneErr)
	}
}

func TestScreenCapturePickStreamAudio(t *testing.T) {
	t.Parallel()
	var (
		scope        *core.Scope
		stop         func()
		audioCount   atomic.Int32
		lastRate     atomic.Int32
		lastChannels atomic.Int32
		wantAudio    = true
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{Children: []core.Node{
			core.View{TestID: "start", Style: core.Style{Width: core.Pt(80), Height: core.Pt(40)}, OnPress: func(core.PressEvent) {
				stop = screencapture.PickStream(cx, screencapture.PickOptions{
					Sources: screencapture.SourceDisplay,
					Audio:   wantAudio,
				}, func(screencapture.Frame) {}, func(af screencapture.AudioFrame) {
					audioCount.Add(1)
					lastRate.Store(int32(af.SampleRate))
					lastChannels.Store(int32(af.Channels))
				}, func(error) {})
			}},
			core.View{TestID: "stop", Style: core.Style{Width: core.Pt(80), Height: core.Pt(40)}, OnPress: func(core.PressEvent) {
				if stop != nil {
					stop()
				}
			}},
		}}
	})
	if !screencapture.AudioSupported(scope) {
		t.Fatal("expected AudioSupported == true by default in nsgotest")
	}
	app.SetScreenCaptureAudioSupported(false)
	if screencapture.AudioSupported(scope) {
		t.Fatal("expected AudioSupported == false after disabling")
	}
	app.SetScreenCaptureAudioSupported(true)

	app.Press("id:start")
	if got, ok := app.ScreenCapturePickOptions(); !ok || !got.Audio {
		t.Fatalf("ScreenCapturePickOptions() = (%+v, %t), want Audio=true", got, ok)
	}
	app.EmitScreenAudio(screencapture.AudioFrame{Samples: make([]float32, 960)})
	if audioCount.Load() != 1 || lastRate.Load() != 48000 || lastChannels.Load() != 2 {
		t.Fatalf("audioCount=%d rate=%d ch=%d, want 1, 48000, 2", audioCount.Load(), lastRate.Load(), lastChannels.Load())
	}
	app.Press("id:stop")

	wantAudio = false
	app.Press("id:start")
	app.EmitScreenAudio(screencapture.AudioFrame{Samples: make([]float32, 960)})
	if audioCount.Load() != 1 {
		t.Fatalf("audioCount=%d with Audio=false, want 1", audioCount.Load())
	}
	app.Press("id:stop")
}

func TestScreenCapturePickFramesScopeDisposalStopsStream(t *testing.T) {
	t.Parallel()
	var (
		frames    atomic.Int32
		doneCount atomic.Int32
		show      *core.Signal[bool]
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, true)
		return core.Show{
			When: show.Get,
			Then: func(child *core.Scope) core.Node {
				return core.View{TestID: "pick", Style: core.Style{Height: core.Pt(32)}, OnPress: func(core.PressEvent) {
					child.Run(func() {
						screencapture.PickFrames(child, screencapture.PickOptions{}, func(screencapture.Frame) {
							frames.Add(1)
						}, func(error) {
							doneCount.Add(1)
						})
					})
				}}
			},
		}
	})
	app.Press("id:pick")
	if !app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == true")
	}
	app.Post(func() { show.Set(false) })
	app.Settle()
	if app.ScreenCapturing() {
		t.Fatal("expected ScreenCapturing() == false after owning scope disposed")
	}
	app.EmitScreenFrame(screencapture.Frame{})
	if frames.Load() != 0 {
		t.Fatalf("frames = %d after disposal, want 0", frames.Load())
	}
	if doneCount.Load() != 0 {
		t.Fatalf("doneCount = %d on disposed scope, want 0", doneCount.Load())
	}
}
