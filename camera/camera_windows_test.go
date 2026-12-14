//go:build windows && !nsgoandroidhost && !nsgotui

package camera

import (
	"testing"
	"time"
	"unsafe"
)

func TestWindowsCopyPixelsBGRAAndNV12(t *testing.T) {
	// Top-down BGRA (RGB32 with zero alpha should get opaque alpha 0xFF).
	const w, h = 2, 2
	stride := 12 // padded row stride > w*4
	raw := make([]byte, stride*h)
	raw[0], raw[1], raw[2], raw[3] = 10, 20, 30, 0
	raw[stride+0], raw[stride+1], raw[stride+2], raw[stride+3] = 40, 50, 60, 0

	f, ok := copyWindowsPixels(&raw[0], stride, len(raw), FormatBGRA, w, h, 10*time.Millisecond, false)
	if !ok || f.Format != FormatBGRA || f.Width != w || f.Height != h || f.Stride != w*4 {
		t.Fatalf("copyWindowsPixels(BGRA) = (%+v, %v)", f, ok)
	}
	if f.Data[0] != 10 || f.Data[1] != 20 || f.Data[2] != 30 || f.Data[3] != 0xff {
		t.Fatalf("row 0 pixel = %v, want [10 20 30 255]", f.Data[:4])
	}
	if f.Data[8] != 40 || f.Data[9] != 50 || f.Data[10] != 60 || f.Data[11] != 0xff {
		t.Fatalf("row 1 pixel = %v, want [40 50 60 255]", f.Data[8:12])
	}

	// Bottom-up BGRA (negative pitch, base points to last row in memory).
	bottomPtr := (*byte)(unsafe.Add(unsafe.Pointer(&raw[0]), stride))
	fb, ok := copyWindowsPixels(bottomPtr, -stride, 0, FormatBGRA, w, h, 20*time.Millisecond, true)
	if !ok || fb.Data[0] != 40 || fb.Data[8] != 10 || !fb.Mirrored {
		t.Fatalf("copyWindowsPixels(bottom-up BGRA) = (%+v, %v)", fb, ok)
	}

	// NV12 with padded pitch.
	nvPitch := 4
	nvRaw := make([]byte, nvPitch*(h+h/2))
	nvRaw[0], nvRaw[1] = 100, 101
	nvRaw[nvPitch+0], nvRaw[nvPitch+1] = 102, 103
	nvRaw[2*nvPitch+0], nvRaw[2*nvPitch+1] = 128, 129
	fnv, ok := copyWindowsPixels(&nvRaw[0], nvPitch, len(nvRaw), FormatNV12, w, h, 30*time.Millisecond, false)
	if !ok || fnv.Format != FormatNV12 || len(fnv.Planes) != 2 {
		t.Fatalf("copyWindowsPixels(NV12) = (%+v, %v)", fnv, ok)
	}
	if y := fnv.PlaneBytes(0); len(y) != 4 || y[0] != 100 || y[3] != 103 {
		t.Fatalf("NV12 Y plane = %v", y)
	}
	if uv := fnv.PlaneBytes(1); len(uv) != 2 || uv[0] != 128 || uv[1] != 129 {
		t.Fatalf("NV12 UV plane = %v", uv)
	}
}
