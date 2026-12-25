//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"testing"
	"unsafe"
)

// The app's icon goes to every window of its own, which the taskbar button and Alt+Tab show, but not to a host's view; bytes that are no PNG leave it as it was, and clearing it hands the windows back their class's icon.
func TestAppIconNative(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const wmGetIcon = 0x007f
	instance, _, _ := getModuleHandleW.Call(0)
	open := func(embedded bool) uintptr {
		hwnd, _, err := createWindowExW.Call(0, uintptr(unsafe.Pointer(wide("STATIC"))),
			uintptr(unsafe.Pointer(wide("NSGo app icon 4900"))), 0x00cf0000, 0, 0, 320, 240, 0, 0, instance, 0)
		if hwnd == 0 {
			t.Fatalf("create a window: %v", err)
		}
		windows[hwnd] = &window{hwnd: hwnd, embedded: embedded}
		t.Cleanup(func() { delete(windows, hwnd); destroyWindow.Call(hwnd) })
		return hwnd
	}
	own, hosted := open(false), open(true)
	icon := func(hwnd uintptr, which uintptr) uintptr {
		h, _, _ := sendMessageW.Call(hwnd, wmGetIcon, which, 0)
		return h
	}
	if !setAppIcon(testIconPNG(t, 300, color.NRGBA{R: 255, A: 255})) {
		t.Fatal("a PNG was refused")
	}
	t.Cleanup(func() { setAppIcon(nil) })
	first := runningIcon
	if first.big == 0 || first.small == 0 || icon(own, iconBig) != first.big || icon(own, iconSmall) != first.small {
		t.Fatalf("window icons %#x, %#x, want %#x, %#x", icon(own, iconBig), icon(own, iconSmall), first.big, first.small)
	}
	if icon(hosted, iconBig) != 0 {
		t.Error("a host's view took the app's icon")
	}
	if !setAppIcon(testIconPNG(t, 64, color.NRGBA{B: 255, A: 255})) || runningIcon == first || icon(own, iconBig) != runningIcon.big {
		t.Fatal("the second PNG did not replace the first")
	}
	second := runningIcon
	if setAppIcon([]byte("not an image")) {
		t.Fatal("bytes that are no PNG were taken")
	}
	if runningIcon != second || icon(own, iconBig) != second.big {
		t.Fatal("bytes that are no PNG changed the icon")
	}
	if !setAppIcon(nil) || runningIcon.big != 0 || icon(own, iconBig) != 0 || icon(own, iconSmall) != 0 {
		t.Fatalf("after the reset the window keeps icons %#x, %#x", icon(own, iconBig), icon(own, iconSmall))
	}
}

// Averaging keeps a large icon's colors as it shrinks: a half red, half blue image keeps both halves.
func TestIconPixelsAverage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			c := color.NRGBA{R: 255, A: 255}
			if x >= 32 {
				c = color.NRGBA{B: 255, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	pix := iconPixels(img, 4)
	if left, right := pix[0:4], pix[12:16]; !bytes.Equal(left, []byte{0, 0, 255, 255}) || !bytes.Equal(right, []byte{255, 0, 0, 255}) {
		t.Fatalf("left %v, right %v", left, right)
	}
}

func testIconPNG(t *testing.T, side int, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
