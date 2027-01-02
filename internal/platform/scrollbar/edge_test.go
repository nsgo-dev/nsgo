package scrollbar

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestEdgeStrengthsFollowScrollAndContentSize(t *testing.T) {
	var c driver.ScrollConfig
	c.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40}
	c.Edges[driver.SideBottom] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40}
	c.Edges[driver.SideLeft] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 20}
	frame := driver.Size{Width: 100, Height: 200}

	// Content fits: primary axis edges are 0, cross-axis edge stays at 1.
	k := EdgeStrengths(&c, frame, driver.Size{Width: 100, Height: 150}, driver.Point{}, 1)
	if k[driver.SideTop] != 0 || k[driver.SideBottom] != 0 || k[driver.SideLeft] != 1 {
		t.Fatalf("fitting content strengths = %v, want [0 0 0 1]", k)
	}

	// Content overflows by half a SoftEdgeTail: bottom ramps to 0.5 at rest.
	k = EdgeStrengths(&c, frame, driver.Size{Width: 100, Height: 200 + driver.SoftEdgeTail/2}, driver.Point{}, 1)
	if k[driver.SideTop] != 0 || k[driver.SideBottom] != 0.5 {
		t.Fatalf("half-tail overflow strengths = %v, want top=0 bottom=0.5", k)
	}

	// Tall content with top inset: at rest (-inset) top=0, scrolling half a tail ramps top to 0.5.
	c.Behavior.ContentInset = driver.Edges{Top: 40, Bottom: 20}
	content := driver.Size{Width: 100, Height: 1000}
	k = EdgeStrengths(&c, frame, content, driver.Point{Y: -40}, 1)
	if k[driver.SideTop] != 0 || k[driver.SideBottom] != 1 {
		t.Fatalf("at inset start strengths = %v, want top=0 bottom=1", k)
	}
	k = EdgeStrengths(&c, frame, content, driver.Point{Y: -40 + driver.SoftEdgeTail/2}, 1)
	if k[driver.SideTop] != 0.5 || k[driver.SideBottom] != 1 {
		t.Fatalf("half tail past inset strengths = %v, want top=0.5 bottom=1", k)
	}
	// Scrolled to end (1000 + 20 - 200 = 820): top=1, bottom=0.
	k = EdgeStrengths(&c, frame, content, driver.Point{Y: 820}, 1)
	if k[driver.SideTop] != 1 || k[driver.SideBottom] != 0 {
		t.Fatalf("at bottom strengths = %v, want top=1 bottom=0", k)
	}
}

func TestContentFadeMaskCombinesEdgesAndFadingEdge(t *testing.T) {
	var c driver.ScrollConfig
	c.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40} // non-opaque tint=0
	frame := driver.Size{Width: 100, Height: 200}
	content := driver.Size{Width: 100, Height: 1000}

	// At rest: no top fade.
	if mask := ContentFadeMask(&c, frame, content, driver.Point{}, 1); mask != nil {
		t.Fatalf("at rest mask = %+v, want nil", mask)
	}
	// Scrolled under: fades content to 1-EdgeTint at top.
	mask := ContentFadeMask(&c, frame, content, driver.Point{Y: 100}, 1)
	if mask == nil || len(mask.Stops) == 0 {
		t.Fatal("scrolled under: want non-nil fade mask")
	}
	if a := float32(mask.Stops[0].Color&0xff) / 255; math.Abs(float64(a-(1-driver.EdgeTint))) > 0.01 {
		t.Fatalf("top stop alpha = %v, want %v", a, 1-driver.EdgeTint)
	}
	// Opaque tint disables content fade.
	c.Edges[driver.SideTop].Tint = driver.RGB(0xffffff)
	if mask := ContentFadeMask(&c, frame, content, driver.Point{Y: 100}, 1); mask != nil {
		t.Fatalf("opaque background mask = %+v, want nil", mask)
	}
	// Non-opaque tint combined with FadingEdge multiplies alphas.
	c.Edges[driver.SideTop].Tint = 0
	c.Behavior.FadingEdge = driver.FadingEdge{Start: 20}
	// At offset 10: FadingEdge start strength=0.5 (alpha 0.5), EdgeStrength(10)=10/24 (alpha 1-0.8*10/24=2/3).
	combined := ContentFadeMask(&c, frame, content, driver.Point{Y: 10}, 1)
	if combined == nil {
		t.Fatal("combined mask = nil")
	}
	wantAlpha := float32(0.5 * (1 - driver.EdgeTint*(10.0/24.0)))
	if a := float32(combined.Stops[0].Color&0xff) / 255; math.Abs(float64(a-wantAlpha)) > 0.02 {
		t.Fatalf("combined top alpha = %v, want %v", a, wantAlpha)
	}
}
