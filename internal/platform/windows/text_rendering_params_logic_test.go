package windows

import (
	"math"
	"testing"
)

func TestResolveRenderingParamsScaleModesAndFloors(t *testing.T) {
	if useSymmetricTextRendering(1.0) {
		t.Error("1.0x should use DWRITE_RENDERING_MODE_DEFAULT, not symmetric")
	}
	if useSymmetricTextRendering(1.01) {
		t.Error("1.01x should stay in the 100% DPI tier")
	}
	for _, s := range []float32{1.25, 1.5, 2.0} {
		if !useSymmetricTextRendering(s) {
			t.Errorf("HiDPI scale %v should use symmetric rendering", s)
		}
	}

	// 100% DPI: DEFAULT mode, grayscale (clearTypeLevel 0, flat geometry), floors enforced.
	p1x := resolveRenderingParams(1.8, 0.5, 0.4, dwRenderingModeDefault, 2, true, false)
	if p1x.renderingMode != dwRenderingModeDefault {
		t.Errorf("1x mode = %d, want DEFAULT (%d)", p1x.renderingMode, dwRenderingModeDefault)
	}
	if p1x.gamma != minTextGamma || p1x.enhancedContrast != minTextContrast || p1x.grayscaleEnhancedContrast != minTextContrast {
		t.Errorf("1x floors = (%v, %v, %v), want (%v, %v, %v)", p1x.gamma, p1x.enhancedContrast, p1x.grayscaleEnhancedContrast, minTextGamma, minTextContrast, minTextContrast)
	}
	if p1x.clearTypeLevel != 0 || p1x.pixelGeometry != dwPixelGeometryFlat {
		t.Errorf("1x grayscale = (ct=%v, geom=%d), want (0, FLAT)", p1x.clearTypeLevel, p1x.pixelGeometry)
	}
	if p1x.gridFitMode != 2 {
		t.Errorf("1x gridFitMode = %d, want 2", p1x.gridFitMode)
	}

	// HiDPI: NATURAL_SYMMETRIC mode, preserves higher monitor gamma/contrast.
	pHi := resolveRenderingParams(2.2, 1.4, 1.3, dwRenderingModeDefault, 1, true, true)
	if pHi.renderingMode != dwRenderingModeNaturalSymmetric {
		t.Errorf("HiDPI mode = %d, want NATURAL_SYMMETRIC (%d)", pHi.renderingMode, dwRenderingModeNaturalSymmetric)
	}
	if pHi.gamma != 2.2 || pHi.enhancedContrast != 1.4 || pHi.grayscaleEnhancedContrast != 1.3 {
		t.Errorf("HiDPI values = (%v, %v, %v), want (2.2, 1.4, 1.3)", pHi.gamma, pHi.enhancedContrast, pHi.grayscaleEnhancedContrast)
	}

	// Aliased mode or disabled font smoothing stays ALIASED at every scale.
	for _, symmetric := range []bool{false, true} {
		if got := resolveRenderingParams(2.0, 1.0, 1.0, dwRenderingModeAliased, 0, true, symmetric).renderingMode; got != dwRenderingModeAliased {
			t.Errorf("base aliased (symmetric=%v) mode = %d, want ALIASED", symmetric, got)
		}
		if got := resolveRenderingParams(2.0, 1.0, 1.0, dwRenderingModeDefault, 0, false, symmetric).renderingMode; got != dwRenderingModeAliased {
			t.Errorf("smoothing off (symmetric=%v) mode = %d, want ALIASED", symmetric, got)
		}
	}
}

func TestSnapAxisAlignedCoord(t *testing.T) {
	for _, tc := range []struct {
		scale float32
		tx    float64
		coord float32
	}{
		{1.0, 0.3, 16.5},
		{1.0, 16.5, 0.0},
		{1.25, 4.2, 11.7},
		{1.5, 8.33, 12.1},
		{2.0, 0.125, 3.25},
	} {
		snapped := snapAxisAlignedCoord(1, 0, 0, tc.tx, tc.scale, tc.coord)
		dev := (float64(snapped) + tc.tx) * float64(tc.scale)
		if math.Abs(dev-math.Round(dev)) > 1e-4 {
			t.Errorf("scale=%v tx=%v coord=%v: snapped=%v -> dev=%v (not whole pixel)", tc.scale, tc.tx, tc.coord, snapped, dev)
		}
	}

	// Rotated or sheared transforms must not be snapped.
	if got := snapAxisAlignedCoord(0.866, 0.5, -0.5, 0.3, 1.5, 12.345); got != 12.345 {
		t.Errorf("rotated coord snapped to %v, want 12.345", got)
	}
	// Non-positive scale must not divide by zero.
	if got := snapAxisAlignedCoord(1, 0, 0, 0.3, 0, 12.345); got != 12.345 {
		t.Errorf("zero-scale coord snapped to %v, want 12.345", got)
	}

	// Matrix translation snapping produces identical values across ±0.2px perturbations at 1.5x.
	const scale = float32(1.5)
	const refX, refY = float32(0), float32(14.985)
	exactX := 8.0/float64(scale) - float64(refX)
	exactY := 20.0/float64(scale) - float64(refY)
	delta := 0.2 / float64(scale)
	sx0, sy0, ok0 := snapAxisAlignedTranslation(1, 0, 0, 1, exactX, exactY, scale, refX, refY)
	sx1, sy1, ok1 := snapAxisAlignedTranslation(1, 0, 0, 1, exactX+delta, exactY+delta, scale, refX, refY)
	sx2, sy2, ok2 := snapAxisAlignedTranslation(1, 0, 0, 1, exactX-delta, exactY-delta, scale, refX, refY)
	if !ok0 || !ok1 || !ok2 || sx0 != sx1 || sx0 != sx2 || sy0 != sy1 || sy0 != sy2 {
		t.Errorf("snapped translations diverged: (%v,%v) vs (%v,%v) vs (%v,%v)", sx0, sy0, sx1, sy1, sx2, sy2)
	}
	if _, _, ok := snapAxisAlignedTranslation(0.866, 0.5, -0.5, 0.866, 0.3, 0.3, scale, refX, refY); ok {
		t.Error("rotated transform must not snap")
	}
}
