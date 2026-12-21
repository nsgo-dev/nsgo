//go:build ios

package ios

import (
	"strconv"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func (s *surface) displaySnapshot() ([]driver.DisplayInfo, string) {
	class := objc.ID(apple.Class("UIScreen"))
	main := ffi.GetID(class, sel("mainScreen"))
	window := s.uiWindow()
	current := ffi.GetID(ffi.GetID(window, sel("windowScene")), sel("screen"))
	if current == 0 {
		current = ffi.GetID(window, sel("screen"))
	}
	if current == 0 {
		current = main
	}
	screens := ffi.GetID(class, sel("screens"))
	count := ffi.GetUint(screens, sel("count"))
	infos := make([]driver.DisplayInfo, 0, count)
	currentID := ""
	for i := range count {
		screen := ffi.GetIDOfUint(screens, sel("objectAtIndex:"), i)
		id := strconv.FormatUint(uint64(i), 10)
		frame := ffi.GetRect(screen, sel("bounds"))
		bounds := driver.Bounds{Size: driver.Size{Width: driver.Points(frame.Size.Width), Height: driver.Points(frame.Size.Height)}}
		rate := float64(max(0, ffi.GetInt(screen, sel("maximumFramesPerSecond"))))
		hdr, hdrSupported, hdrHeadroom := screenHDR(screen)
		infos = append(infos, driver.DisplayInfo{
			ID: id, Frame: bounds, VisibleFrame: bounds, Main: screen == main,
			Scale: float32(ffi.GetFloat(screen, sel("scale"))), RefreshRate: rate, MaxRefreshRate: rate,
			HDR: hdr, HDRSupported: hdrSupported, HDRHeadroom: hdrHeadroom,
		})
		if screen == current {
			currentID = id
		}
	}
	return infos, currentID
}

func screenHDR(screen objc.ID) (hdr, supported bool, headroom float32) {
	if screen == 0 {
		return false, false, 0
	}
	var cur, pot float64
	if ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), sel("currentEDRHeadroom")) {
		cur = ffi.GetFloat(screen, sel("currentEDRHeadroom"))
	}
	if ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), sel("potentialEDRHeadroom")) {
		pot = ffi.GetFloat(screen, sel("potentialEDRHeadroom"))
	}
	if cur > 0 {
		headroom = float32(cur)
	}
	hdr = cur > 1.0
	supported = pot > 1.0 || hdr
	return hdr, supported, headroom
}
