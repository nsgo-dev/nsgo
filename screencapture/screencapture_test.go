package screencapture

import (
	"errors"
	"image"
	"io/fs"
	"path/filepath"
	"runtime"
	"testing"
)

func TestValidateOptions(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		ok   bool
	}{
		{"display only", Options{Display: "1"}, true},
		{"window only", Options{Window: 42}, true},
		{"neither display nor window", Options{}, false},
		{"both display and window", Options{Display: "1", Window: 42}, false},
		{"negative fps", Options{Display: "1", FPS: -1}, false},
		{"width without height", Options{Display: "1", Width: 640}, false},
		{"height without width", Options{Display: "1", Height: 360}, false},
		{"negative width", Options{Display: "1", Width: -640, Height: 360}, false},
		{"valid explicit size", Options{Display: "1", Width: 1280, Height: 720, FPS: 60}, true},
		{"valid region", Options{Display: "1", Region: image.Rect(10, 20, 310, 220)}, true},
		{"negative region origin", Options{Display: "1", Region: image.Rect(-5, 0, 100, 100)}, false},
		{"inverted region", Options{Display: "1", Region: image.Rectangle{Min: image.Pt(100, 100), Max: image.Pt(50, 50)}}, false},
		{"hevc codec", Options{Display: "1", Codec: CodecHEVC}, true},
		{"unknown codec", Options{Display: "1", Codec: Codec(99)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateOptions(tc.opts)
			if tc.ok && err != nil {
				t.Fatalf("validateOptions(%+v) = %v, want nil", tc.opts, err)
			}
			if !tc.ok && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("validateOptions(%+v) = %v, want ErrInvalidOptions", tc.opts, err)
			}
		})
	}
}

func TestValidateRecordName(t *testing.T) {
	absMP4 := filepath.Join(t.TempDir(), "clip.mp4")
	cases := []struct {
		name    string
		input   string
		wantExt string
		wantErr error
	}{
		{"bare mp4", "capture.mp4", ".mp4", nil},
		{"bare mov uppercase", "Capture.MOV", ".mov", nil},
		{"bare m4v", "demo.m4v", ".m4v", nil},
		{"absolute mp4", absMP4, ".mp4", nil},
		{"empty", "", "", fs.ErrInvalid},
		{"hidden bare file", ".hidden.mp4", "", fs.ErrInvalid},
		{"relative subdir", "sub/clip.mp4", "", fs.ErrInvalid},
		{"nul byte", "clip\x00.mp4", "", fs.ErrInvalid},
		{"unsupported extension", "clip.avi", "", ErrInvalidOptions},
		{"no extension", "clip", "", ErrInvalidOptions},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext, err := validateRecordName(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("validateRecordName(%q) err = %v, want %v", tc.input, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateRecordName(%q) unexpected error: %v", tc.input, err)
			}
			if ext != tc.wantExt {
				t.Fatalf("validateRecordName(%q) ext = %q, want %q", tc.input, ext, tc.wantExt)
			}
		})
	}
}

func TestResolveCaptureGeometry(t *testing.T) {
	t.Run("full display retina", func(t *testing.T) {
		crop, hasCrop, w, h, err := resolveCaptureGeometry(1440, 900, 2, Options{Display: "1"}, false)
		if err != nil {
			t.Fatal(err)
		}
		if hasCrop || crop != (image.Rectangle{}) {
			t.Fatalf("expected no crop, got hasCrop=%t crop=%v", hasCrop, crop)
		}
		if w != 2880 || h != 1800 {
			t.Fatalf("got %dx%d, want 2880x1800", w, h)
		}
	})

	t.Run("region cropped and clamped", func(t *testing.T) {
		crop, hasCrop, w, h, err := resolveCaptureGeometry(1000, 600, 2, Options{
			Display: "1",
			Region:  image.Rect(100, 50, 1200, 350),
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCrop || crop != image.Rect(100, 50, 1000, 350) {
			t.Fatalf("crop = %v (hasCrop=%t), want (100,50)-(1000,350)", crop, hasCrop)
		}
		if w != 1800 || h != 600 {
			t.Fatalf("got %dx%d, want 1800x600", w, h)
		}
	})

	t.Run("region outside target rejected", func(t *testing.T) {
		_, _, _, _, err := resolveCaptureGeometry(1000, 600, 1, Options{
			Display: "1",
			Region:  image.Rect(1200, 0, 1400, 200),
		}, false)
		if !errors.Is(err, ErrInvalidOptions) {
			t.Fatalf("err = %v, want ErrInvalidOptions", err)
		}
	})

	t.Run("odd dimensions rounded to even for recording", func(t *testing.T) {
		_, _, w, h, err := resolveCaptureGeometry(641, 361, 1, Options{Display: "1"}, true)
		if err != nil {
			t.Fatal(err)
		}
		if w != 642 || h != 362 {
			t.Fatalf("got %dx%d, want 642x362", w, h)
		}
	})

	t.Run("explicit output size overrides native", func(t *testing.T) {
		_, _, w, h, err := resolveCaptureGeometry(2560, 1440, 2, Options{Display: "1", Width: 1280, Height: 720}, true)
		if err != nil {
			t.Fatal(err)
		}
		if w != 1280 || h != 720 {
			t.Fatalf("got %dx%d, want 1280x720", w, h)
		}
	})
}

func TestCodecString(t *testing.T) {
	if got := CodecH264.String(); got != "h264" {
		t.Fatalf("CodecH264.String() = %q, want h264", got)
	}
	if got := CodecHEVC.String(); got != "hevc" {
		t.Fatalf("CodecHEVC.String() = %q, want hevc", got)
	}
}

func TestSourceKindString(t *testing.T) {
	if got := SourceAny.String(); got != "any" {
		t.Fatalf("SourceAny.String() = %q, want any", got)
	}
	if got := SourceDisplay.String(); got != "display" {
		t.Fatalf("SourceDisplay.String() = %q, want display", got)
	}
	if got := SourceWindow.String(); got != "window" {
		t.Fatalf("SourceWindow.String() = %q, want window", got)
	}
}

func TestValidatePickOptions(t *testing.T) {
	cases := []struct {
		name string
		opts PickOptions
		ok   bool
	}{
		{"zero defaults", PickOptions{}, true},
		{"display only", PickOptions{Sources: SourceDisplay, FPS: 60, Cursor: true}, true},
		{"window only", PickOptions{Sources: SourceWindow, Width: 1280, Height: 720}, true},
		{"unknown source kind", PickOptions{Sources: SourceKind(99)}, false},
		{"negative fps", PickOptions{FPS: -5}, false},
		{"width without height", PickOptions{Width: 640}, false},
		{"height without width", PickOptions{Height: 360}, false},
		{"negative dimensions", PickOptions{Width: -1, Height: 360}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePickOptions(tc.opts)
			if tc.ok && err != nil {
				t.Fatalf("validatePickOptions(%+v) = %v, want nil", tc.opts, err)
			}
			if !tc.ok && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("validatePickOptions(%+v) = %v, want ErrInvalidOptions", tc.opts, err)
			}
		})
	}
}

func TestPickFramesRequiresCallback(t *testing.T) {
	var gotErr error
	PickFrames(nil, PickOptions{}, nil, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrInvalidOptions) {
		t.Fatalf("PickFrames(nil frame) err = %v, want ErrInvalidOptions", gotErr)
	}
}

func TestRGBAToBGRA(t *testing.T) {
	pix := []byte{10, 20, 30, 255, 100, 150, 200, 128}
	rgbaToBGRA(pix)
	want := []byte{30, 20, 10, 255, 200, 150, 100, 128}
	for i := range want {
		if pix[i] != want[i] {
			t.Fatalf("pix[%d] = %d, want %d (full=%v)", i, pix[i], want[i], pix)
		}
	}
}

func TestCopyAndScaleBGRA(t *testing.T) {
	// 2x2 BGRA image with 12-byte stride (4 bytes row padding).
	src := make([]byte, 24)
	// Row 0: pixel (0,0)=(1,2,3,4), pixel (1,0)=(5,6,7,8)
	copy(src[0:8], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	// Row 1: pixel (0,1)=(9,10,11,12), pixel (1,1)=(13,14,15,16)
	copy(src[12:20], []byte{9, 10, 11, 12, 13, 14, 15, 16})

	t.Run("strided full copy", func(t *testing.T) {
		out, stride, w, h := copyAndScaleBGRA(src, 12, 2, 2, image.Rectangle{}, 0, 0)
		if w != 2 || h != 2 || stride != 8 || len(out) != 16 {
			t.Fatalf("got %dx%d stride=%d len=%d", w, h, stride, len(out))
		}
		if out[0] != 1 || out[4] != 5 || out[8] != 9 || out[12] != 13 {
			t.Fatalf("unexpected pixels: %v", out)
		}
	})

	t.Run("crop bottom-right pixel", func(t *testing.T) {
		out, stride, w, h := copyAndScaleBGRA(src, 12, 2, 2, image.Rect(1, 1, 2, 2), 0, 0)
		if w != 1 || h != 1 || stride != 4 || len(out) != 4 {
			t.Fatalf("got %dx%d stride=%d len=%d", w, h, stride, len(out))
		}
		if out[0] != 13 || out[1] != 14 || out[2] != 15 || out[3] != 16 {
			t.Fatalf("cropped pixel = %v, want [13 14 15 16]", out)
		}
	})

	t.Run("scale up 2x2 to 4x4", func(t *testing.T) {
		out, stride, w, h := copyAndScaleBGRA(src, 12, 2, 2, image.Rectangle{}, 4, 4)
		if w != 4 || h != 4 || stride != 16 || len(out) != 64 {
			t.Fatalf("got %dx%d stride=%d len=%d", w, h, stride, len(out))
		}
		if out[0] != 1 || out[12] != 5 || out[48] != 9 || out[60] != 13 {
			t.Fatalf("scaled corners mismatch: %v %v %v %v", out[0:4], out[12:16], out[48:52], out[60:64])
		}
	})

	t.Run("out of bounds crop returns empty", func(t *testing.T) {
		out, _, _, _ := copyAndScaleBGRA(src, 12, 2, 2, image.Rect(5, 5, 6, 6), 0, 0)
		if len(out) != 0 {
			t.Fatalf("expected empty result for out-of-bounds crop, got %d bytes", len(out))
		}
	})
}

func TestPortalPaths(t *testing.T) {
	if got := portalRequestPath(":1.42", "nsgo_1"); got != "/org/freedesktop/portal/desktop/request/1_42/nsgo_1" {
		t.Fatalf("portalRequestPath = %q", got)
	}
	if got := portalSessionPath(":1.42", "sess_1"); got != "/org/freedesktop/portal/desktop/session/1_42/sess_1" {
		t.Fatalf("portalSessionPath = %q", got)
	}
	if got := portalRequestPath("", "tok"); got != "" {
		t.Fatalf("empty sender returned %q", got)
	}
}

func TestMapWebCaptureError(t *testing.T) {
	if err := mapWebCaptureError("AbortError", "user aborted"); !errors.Is(err, ErrCancelled) {
		t.Fatalf("AbortError -> %v, want ErrCancelled", err)
	}
	if err := mapWebCaptureError("NotAllowedError", "Permission denied by system"); !errors.Is(err, ErrDenied) {
		t.Fatalf("NotAllowedError(system) -> %v, want ErrDenied", err)
	}
	if err := mapWebCaptureError("NotAllowedError", "User cancelled selection"); !errors.Is(err, ErrCancelled) {
		t.Fatalf("NotAllowedError(cancelled) -> %v, want ErrCancelled", err)
	}
	if err := mapWebCaptureError("NotFoundError", "no display"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("NotFoundError -> %v, want ErrNotFound", err)
	}
	if err := mapWebCaptureError("OverconstrainedError", "bad fps"); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("OverconstrainedError -> %v, want ErrInvalidOptions", err)
	}
}

func TestUnsupportedPlatformsReportErrUnsupported(t *testing.T) {
	switch runtime.GOOS {
	case "darwin", "windows", "linux", "js":
		t.Skipf("%s has a screencapture backend", runtime.GOOS)
	}
	if Supported(nil) {
		t.Fatal("Supported(nil) = true on unsupported platform")
	}
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Displays err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Windows err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Frames err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	PickFrames(nil, PickOptions{}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("PickFrames err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Record(nil, filepath.Join(t.TempDir(), "out.mp4"), Options{Display: "1"}, func(_ Recording, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Record err = %v, want ErrUnsupported", gotErr)
	}
}
