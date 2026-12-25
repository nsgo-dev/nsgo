package windows

import "math"

// DirectWrite rendering parameter constants and Chromium/Skia-matched
// grayscale readability floors.
const (
	minTextGamma                 float32 = 2.0
	minTextContrast              float32 = 1.0
	hidpiSymmetricScaleThreshold float32 = 1.01

	spiGetFontSmoothing uintptr = 0x004A

	dwPixelGeometryFlat             uint32 = 0
	dwRenderingModeDefault          uint32 = 0
	dwRenderingModeAliased          uint32 = 1
	dwRenderingModeNaturalSymmetric uint32 = 5
	dwGridFitModeDefault            uint32 = 0
)

// renderingParamsSpec holds the resolved DirectWrite rendering parameters for
// one (monitor, scale-tier) entry.
type renderingParamsSpec struct {
	gamma                     float32
	enhancedContrast          float32
	grayscaleEnhancedContrast float32
	clearTypeLevel            float32
	pixelGeometry             uint32
	renderingMode             uint32
	gridFitMode               uint32
}

// useSymmetricTextRendering reports whether scale is in the HiDPI tier
// (> 100% scaling) that uses DWRITE_RENDERING_MODE_NATURAL_SYMMETRIC.
// At 100% DPI (<= 1.01), DWRITE_RENDERING_MODE_DEFAULT lets DirectWrite follow
// each font's gasp table so small CJK and Latin horizontal strokes stay crisp
// on 1 px rows.
func useSymmetricTextRendering(scale float32) bool {
	return scale > hidpiSymmetricScaleThreshold
}

// resolveRenderingParams derives NSGo's grayscale DirectWrite rendering
// parameters from a monitor's base ClearType Tuner settings, preserving
// aliased mode when font smoothing is disabled and enforcing minimum gamma and
// contrast floors.
func resolveRenderingParams(baseGamma, baseContrast, baseGrayscaleContrast float32, baseMode, baseGridFit uint32, fontSmoothing, symmetric bool) renderingParamsSpec {
	mode := dwRenderingModeDefault
	if baseMode == dwRenderingModeAliased || !fontSmoothing {
		mode = dwRenderingModeAliased
	} else if symmetric {
		mode = dwRenderingModeNaturalSymmetric
	}
	return renderingParamsSpec{
		gamma:                     max(baseGamma, minTextGamma),
		enhancedContrast:          max(baseContrast, minTextContrast),
		grayscaleEnhancedContrast: max(baseGrayscaleContrast, minTextContrast),
		clearTypeLevel:            0,
		pixelGeometry:             dwPixelGeometryFlat,
		renderingMode:             mode,
		gridFitMode:               baseGridFit,
	}
}

// snapAxisAlignedCoord snaps a local X or Y coordinate to the nearest whole
// device pixel when the world transform (a, b, c, d, tx, ty) is axis-aligned
// (no rotation or shear) and scale > 0. Under grayscale antialiasing without
// ClearType subpixel precision, a fractional line origin shifts 1 px vertical
// stems onto half-pixel boundaries and splits them across two gray columns.
func snapAxisAlignedCoord(axisScale, cross1, cross2, translate float64, scale, coord float32) float32 {
	if scale <= 0 || math.Abs(cross1) >= 1e-5 || math.Abs(cross2) >= 1e-5 || math.Abs(axisScale) <= 1e-5 {
		return coord
	}
	dev := (axisScale*float64(coord) + translate) * float64(scale)
	return float32((math.Round(dev)/float64(scale) - translate) / axisScale)
}

// snapAxisAlignedTranslation returns adjusted (tx, ty) matrix translation
// components so the local reference point (refX, refY) lands on an exact whole
// device pixel under an axis-aligned transform. Computing the snapped
// translation directly from the rounded device pixel avoids float32
// cancellation jitter at fractional DPIs such as 1.5x.
func snapAxisAlignedTranslation(a, b, c, d, tx, ty float64, scale, refX, refY float32) (snappedX, snappedY float64, snapped bool) {
	if scale <= 0 || math.Abs(b) >= 1e-5 || math.Abs(c) >= 1e-5 || math.Abs(a) <= 1e-5 || math.Abs(d) <= 1e-5 {
		return tx, ty, false
	}
	s := float64(scale)
	devX := math.Round((a*float64(refX) + tx) * s)
	devY := math.Round((d*float64(refY) + ty) * s)
	return devX/s - a*float64(refX), devY/s - d*float64(refY), true
}
