//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"path/filepath"
	"testing"
)

func TestLinuxPortalOptionMapping(t *testing.T) {
	if got := linuxPortalSourceTypes(SourceAny); got != (linuxSourceMonitor | linuxSourceWindow) {
		t.Fatalf("SourceAny = %d, want %d", got, linuxSourceMonitor|linuxSourceWindow)
	}
	if got := linuxPortalSourceTypes(SourceDisplay); got != linuxSourceMonitor {
		t.Fatalf("SourceDisplay = %d, want %d", got, linuxSourceMonitor)
	}
	if got := linuxPortalSourceTypes(SourceWindow); got != linuxSourceWindow {
		t.Fatalf("SourceWindow = %d, want %d", got, linuxSourceWindow)
	}

	if mode, ok := linuxPortalCursorMode(true, linuxCursorHidden|linuxCursorEmbedded); !ok || mode != linuxCursorEmbedded {
		t.Fatalf("cursor true = (%d, %t), want (%d, true)", mode, ok, linuxCursorEmbedded)
	}
	if mode, ok := linuxPortalCursorMode(false, linuxCursorHidden|linuxCursorEmbedded); !ok || mode != linuxCursorHidden {
		t.Fatalf("cursor false = (%d, %t), want (%d, true)", mode, ok, linuxCursorHidden)
	}
	if _, ok := linuxPortalCursorMode(true, linuxCursorHidden); ok {
		t.Fatal("cursor true when only hidden available returned ok=true")
	}
}

func TestLinuxVideoSinkCaps(t *testing.T) {
	const base = "video/x-raw,format=BGRA"
	for _, tt := range []struct {
		o           PickOptions
		scale, rate bool
		want        string
	}{
		{PickOptions{Width: 800, Height: 600, FPS: 30}, false, false, base},
		{PickOptions{Width: 800, Height: 600, FPS: 30}, true, true, base + ",width=800,height=600,framerate=[0/1,30/1]"},
		{PickOptions{MaxWidth: 800, MaxHeight: 600}, true, true, base + ",width=[1,800],height=[1,600],pixel-aspect-ratio=1/1"},
		{PickOptions{MaxHeight: 720}, true, false, base + ",height=[1,720],pixel-aspect-ratio=1/1"},
		{PickOptions{MaxWidth: 640, FPS: 15}, false, true, base + ",framerate=[0/1,15/1]"},
	} {
		if got := linuxVideoSinkCaps(tt.o, tt.scale, tt.rate); got != tt.want {
			t.Errorf("caps = %q, want %q", got, tt.want)
		}
	}
}

func TestLinuxCropRect(t *testing.T) {
	for _, tt := range []struct {
		x, y, w, h uint32
		want       image.Rectangle
	}{
		{10, 15, 20, 30, image.Rect(10, 15, 30, 45)},
		{90, 70, 30, 20, image.Rect(90, 70, 100, 80)},
		{10, 0, 0, 20, image.Rectangle{}},
		{100, 0, 20, 20, image.Rectangle{}},
	} {
		if got := linuxCropRect(tt.x, tt.y, tt.w, tt.h, 100, 80); got != tt.want {
			t.Errorf("crop = %v, want %v", got, tt.want)
		}
	}
}

func TestLinuxFallbackSize(t *testing.T) {
	for _, tt := range []struct {
		o      PickOptions
		scaled bool
		w, h   int
	}{
		{PickOptions{Width: 640, Height: 480}, true, 0, 0},
		{PickOptions{Width: 640, Height: 480}, false, 640, 480},
		{PickOptions{MaxWidth: 1280, MaxHeight: 600}, false, 1066, 600},
		{PickOptions{MaxWidth: 1280}, false, 1280, 720},
		{PickOptions{MaxHeight: 540}, false, 960, 540},
		{PickOptions{MaxWidth: 2000}, false, 0, 0},
		{PickOptions{MaxWidth: 1}, false, 1, 1},
	} {
		if w, h := linuxFallbackSize(1920, 1080, tt.o, tt.scaled); w != tt.w || h != tt.h {
			t.Errorf("size = %dx%d, want %dx%d", w, h, tt.w, tt.h)
		}
	}
}

func TestLinuxPickOptionsValidation(t *testing.T) {
	for _, o := range []PickOptions{{MaxWidth: -1}, {MaxHeight: -1}, {Width: 640, Height: 480, MaxHeight: 720}, {Persist: PersistExplicit + 1}} {
		if err := validatePickOptions(o); !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("%+v: got %v, want ErrInvalidOptions", o, err)
		}
	}
	for _, mode := range []PersistMode{PersistNone, PersistApplication, PersistExplicit} {
		if err := validatePickOptions(PickOptions{MaxWidth: 640, Persist: mode}); err != nil {
			t.Error(err)
		}
	}
}

func TestLinuxAudioHelpers(t *testing.T) {
	raw := make([]byte, 16)
	want := []float32{0.25, -0.5, 0.75, -1.0}
	for i, v := range want {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	samples, ok := decodeLinuxPCMF32LE(raw, 2)
	if !ok || len(samples) != len(want) {
		t.Fatalf("decode = (%v, %t)", samples, ok)
	}
	for i := range want {
		if samples[i] != want[i] {
			t.Fatalf("sample[%d] = %v, want %v", i, samples[i], want[i])
		}
	}
}

func TestLinuxEnumeratedAPIsReportErrUnsupported(t *testing.T) {
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Displays on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Windows on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "DP-1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Frames on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Record(nil, filepath.Join(t.TempDir(), "out.mp4"), Options{Display: "DP-1"}, func(_ Recording, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Record on Linux err = %v, want ErrUnsupported", gotErr)
	}
}
