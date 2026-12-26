//go:build linux && !android

package linux

import (
	"math"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// snapRunToDevicePixels rounds the run's x origin and each glyph's x pen
// position to whole device pixels at display scale, copying the snapped glyphs
// into dst and returning the snapped run origin in points. Rounding the
// accumulated pen preserves the run's laid-out width while avoiding sub-pixel
// glyph atlas phases in GSK.
func snapRunToDevicePixels(x float32, src, dst []pangoGlyphInfo, scale float32) float32 {
	if scale <= 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		scale = 1
	}
	s := float64(scale)
	roundDev := func(v float64) float64 {
		return math.Round(v*s) / s
	}
	origin := roundDev(float64(x))
	pen := float64(x) - origin
	snapped := 0.0
	for i, g := range src {
		pen += float64(fromPango(g.geometry.width))
		next := roundDev(pen)
		wUnits := toPango(driver.Points(next - snapped))
		g.geometry.width = wUnits
		snapped += float64(fromPango(wUnits))
		dst[i] = g
	}
	return float32(origin)
}

// fillScratchGlyphStringSnapped fills mainFonts.glyphStr with src snapped to
// whole device pixels at display scale and returns the PangoGlyphString handle
// and the snapped run x origin in points.
func fillScratchGlyphStringSnapped(x float32, glyphs []pangoGlyphInfo, scale float32) (uintptr, float32) {
	if mainFonts.glyphStr == 0 {
		mainFonts.glyphStr = pangoGlyphStringNew()
	}
	pangoGlyphStringSetSize(mainFonts.glyphStr, int32(len(glyphs)))
	gs := (*pangoGlyphString)(cPointer(mainFonts.glyphStr))
	dst := unsafe.Slice(gs.glyphs, len(glyphs))
	origin := snapRunToDevicePixels(x, glyphs, dst, scale)
	return mainFonts.glyphStr, origin
}
