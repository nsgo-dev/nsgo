//go:build windows

package windows

import (
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// A window's material is a DWM system backdrop, drawn behind the window's
// content where the content is transparent. Windows 11 22H2 (build 22621)
// and later draw Mica, Acrylic and Mica Alt; earlier Windows keeps the
// window opaque. The window draws through DirectComposition when it starts
// with a material, since only a surface with alpha shows what DWM draws
// behind it, and WS_EX_NOREDIRECTIONBITMAP, which that needs, holds only
// from the window's creation: such a window changes its backdrop any
// time, and one started without stays opaque.

const (
	dwmwaSystemBackdropType = 38

	backdropNone    = 1 // DWMSBT_NONE
	backdropMica    = 2 // DWMSBT_MAINWINDOW
	backdropAcrylic = 3 // DWMSBT_TRANSIENTWINDOW
	backdropMicaAlt = 4 // DWMSBT_TABBEDWINDOW

	backdropBuild = 22621
)

// margins is MARGINS: how far the DWM frame extends into the client area.
type margins struct{ Left, Right, Top, Bottom int32 }

// osVersionInfo is RTL_OSVERSIONINFOW.
type osVersionInfo struct {
	Size, Major, Minor, Build, PlatformID uint32
	CSDVersion                            [128]uint16
}

// windowsBuild returns the build of Windows 10 or 11, the maximum on a
// later major version. RtlGetVersion tells the version whatever the
// executable's manifest declares.
var (
	windowsBuildOnce sync.Once
	windowsBuildVal  uint32
)

func windowsBuild() uint32 {
	windowsBuildOnce.Do(func() {
		windowsBuildVal = func() uint32 {
			var v osVersionInfo
			v.Size = uint32(unsafe.Sizeof(v))
			ffi.RtlGetVersion(unsafe.Pointer(&v))
			switch {
			case v.Major > 10:
				return ^uint32(0)
			case v.Major < 10:
				return 0
			}
			return v.Build
		}()
	})
	return windowsBuildVal
}

// systemBackdrops reports Windows 11 22H2 or later, where DWM draws the
// materials of DWMWA_SYSTEMBACKDROP_TYPE.
func systemBackdrops() bool { return windowsBuild() >= backdropBuild }

// compositionAvailable reports whether DirectComposition can start. A
// material window or transparent window/panel shows its content through it.
// Cached once per process so environment refreshes do not allocate a COM device.
var compositionAvailable = sync.OnceValue(func() bool {
	if ffi.ProcDCompositionCreateDevice2.Find() != nil {
		return false
	}
	var device *comObject
	hr := ffi.DCompositionCreateDevice2(0, unsafe.Pointer(&iidDCompDesktopDevice), unsafe.Pointer(&device))
	if failed(hr) || device == nil {
		return false
	}
	device.release()
	return true
})

// backdropFor returns the system backdrop closest to m: Mica and its Alt
// for window materials, Acrylic for transient surfaces.
func backdropFor(m driver.WindowMaterial) int32 {
	switch m {
	case driver.WindowMaterialNone:
		return backdropNone
	case driver.WindowMaterialMica:
		return backdropMica
	case driver.WindowMaterialTabbed:
		return backdropMicaAlt
	case driver.WindowMaterialAcrylic, driver.WindowMaterialMenu, driver.WindowMaterialPopover,
		driver.WindowMaterialHUD, driver.WindowMaterialSheet, driver.WindowMaterialTooltip,
		driver.WindowMaterialSelection, driver.WindowMaterialFullScreenUI:
		return backdropAcrylic
	}
	return backdropMica
}

// applyMaterial makes DWM draw the window's backdrop. It reports whether
// it did; the caller keeps the window opaque when it did not.
func (w *window) applyMaterial() bool {
	if w.backdrop == 0 || w.backdrop == backdropNone {
		return false
	}
	m := margins{-1, -1, -1, -1}
	if hr := ffi.DwmExtendFrameIntoClientArea(w.hwnd, unsafe.Pointer(&m)); failed(hr) {
		return false
	}
	backdrop := w.backdrop
	if hr := ffi.DwmSetWindowAttribute(w.hwnd, dwmwaSystemBackdropType, unsafe.Pointer(&backdrop), 4); failed(hr) {
		return false
	}
	return true
}

// refreshMaterial tells DWM to repaint an active system backdrop after
// DWMWA_USE_IMMERSIVE_DARK_MODE changes at runtime, since DWM does not
// re-tint Mica or Acrylic for the dark-mode attribute alone.
func (w *window) refreshMaterial() {
	if w.hwnd == 0 || w.material == driver.WindowMaterialNone || w.backdrop == 0 || w.backdrop == backdropNone {
		return
	}
	backdrop := w.backdrop
	ffi.DwmSetWindowAttribute(w.hwnd, dwmwaSystemBackdropType, unsafe.Pointer(&backdrop), 4)
	ffi.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoOwnerZOrder|swpNoActivate|swpFrameChanged)
}

// setMaterial changes the backdrop of a window started with a material,
// WindowMaterialNone making it opaque; other windows stay opaque.
func (w *window) setMaterial(m driver.WindowMaterial) {
	if !w.baseComposed || m == w.material {
		return
	}
	w.backdrop, w.material = backdropFor(m), driver.WindowMaterialNone
	switch {
	case m == driver.WindowMaterialNone:
		backdrop := w.backdrop
		ffi.DwmSetWindowAttribute(w.hwnd, dwmwaSystemBackdropType, unsafe.Pointer(&backdrop), 4)
	case w.applyMaterial():
		w.material = m
	default:
		w.backdrop = backdropNone
	}
	w.applyCaption()
	w.updateEnvironment()
	w.redrawAll()
}
