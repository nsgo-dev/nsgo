package windows

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestOuterShadowCompactAndNineSlicePlan(t *testing.T) {
	sh := driver.BoxShadow{
		Offset: driver.Point{X: 0, Y: 4},
		Blur:   16,
		Spread: 0,
		Color:  driver.RGBA(0, 0.25),
	}
	radii := driver.Corners{TopLeft: 12, TopRight: 12, BottomRight: 12, BottomLeft: 12}

	// Large cards of different sizes compact to the same bitmap size at 1x and 2x.
	for _, scale := range []float32{1, 1.5, 2} {
		p1 := planOuterShadow(400, 300, radii, false, sh, scale)
		p2 := planOuterShadow(900, 500, radii, false, sh, scale)
		if !p1.ok || !p2.ok || !p1.nineSliced || !p2.nineSliced {
			t.Fatalf("scale %v: expected compact nine-sliced plans, got %+v and %+v", scale, p1, p2)
		}
		if p1.cw >= 400 || p1.ch >= 300 {
			t.Fatalf("scale %v: compact size %vx%v not smaller than 400x300", scale, p1.cw, p1.ch)
		}
		// Difference between full and compact must be whole pixels at scale.
		for _, diff := range []float32{(400 - p1.cw) * scale, (300 - p1.ch) * scale, (900 - p2.cw) * scale, (500 - p2.ch) * scale} {
			if math.Abs(float64(diff-float32(math.Round(float64(diff))))) > 1e-3 {
				t.Fatalf("scale %v: full-compact diff in pixels %v is not a whole pixel", scale, diff)
			}
		}
		// At integer scales, two large cards with integer sizes compact to the exact same cw/ch,
		// so they share one cached bitmap.
		if scale == 1 || scale == 2 {
			if p1.cw != p2.cw || p1.ch != p2.ch || p1.pxW != p2.pxW || p1.pxH != p2.pxH {
				t.Fatalf("scale %v: large cards did not share compact plan: %+v vs %+v", scale, p1, p2)
			}
		}
		// Verify nine-slice spans cover the full destination box cleanly without gaps or overlaps.
		xs, nx := shadowSliceSpans(p1.rw, p1.cw, 400, p1.bakeScale)
		ys, ny := shadowSliceSpans(p1.rh, p1.ch, 300, p1.bakeScale)
		if nx != 3 || ny != 3 {
			t.Fatalf("scale %v: expected 3x3 spans, got %dx%d", scale, nx, ny)
		}
		if math.Abs(float64(xs[2].dst1-(p1.rw+(400-p1.cw)))) > 1e-3 {
			t.Fatalf("scale %v: X destination span ends at %v, want %v", scale, xs[2].dst1, p1.rw+(400-p1.cw))
		}
		if math.Abs(float64(ys[2].dst1-(p1.rh+(300-p1.ch)))) > 1e-3 {
			t.Fatalf("scale %v: Y destination span ends at %v, want %v", scale, ys[2].dst1, p1.rh+(300-p1.ch))
		}
		for i := range 2 {
			if xs[i].src1 != xs[i+1].src0 || xs[i].dst1 != xs[i+1].dst0 {
				t.Fatalf("scale %v: X span discontinuity between %+v and %+v", scale, xs[i], xs[i+1])
			}
			if ys[i].src1 != ys[i+1].src0 || ys[i].dst1 != ys[i+1].dst0 {
				t.Fatalf("scale %v: Y span discontinuity between %+v and %+v", scale, ys[i], ys[i+1])
			}
		}
	}

	// Small box stays uncompacted (full bitmap, 1x1 span).
	small := planOuterShadow(40, 24, radii, false, sh, 2)
	if !small.ok || small.nineSliced || small.cw != 40 || small.ch != 24 {
		t.Fatalf("small box should stay full-size: %+v", small)
	}
	if _, nx := shadowSliceSpans(small.rw, small.cw, 40, small.bakeScale); nx != 1 {
		t.Fatalf("small box X spans = %d, want 1", nx)
	}

	// Continuous corners account for Figma smoothing factor (1 + Smoothing).
	plainReach := outerShadowReach(radii, false, 16, 0, 0)
	contReach := outerShadowReach(radii, true, 16, 0, 0)
	if contReach <= plainReach {
		t.Fatalf("continuous corner reach %v should exceed circular reach %v", contReach, plainReach)
	}

	// Negative spread collapsing the shadow shape yields ok=false.
	collapsed := planOuterShadow(20, 20, radii, false, driver.BoxShadow{Spread: -15, Color: driver.RGB(0)}, 1)
	if collapsed.ok {
		t.Fatalf("collapsed shadow should return ok=false: %+v", collapsed)
	}

	// Huge blur caps bakeScale so bitmap dimensions stay <= shadowMaxBake.
	huge := planOuterShadow(200, 200, radii, false, driver.BoxShadow{Blur: 2000, Color: driver.RGB(0)}, 2)
	if !huge.ok || huge.pxW > uint32(shadowMaxBake)+2 || huge.pxH > uint32(shadowMaxBake)+2 {
		t.Fatalf("huge blur exceeded shadowMaxBake: %+v", huge)
	}
}
