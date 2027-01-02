//go:build linux && !android

package linux

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollEdgeFadeMaskFollowsScrollAndOpacity(t *testing.T) {
	v := &view{
		kind:  driver.KindScroll,
		frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 200}},
		size:  driver.Size{Width: 100, Height: 1000},
		scroll: &driver.ScrollConfig{
			Edges: [4]driver.ScrollEdge{
				driver.SideTop: {Effect: driver.EdgeEffectSoft, Extent: 40},
			},
		},
	}

	if mask := fadingEdgeMask(v); mask != nil {
		t.Fatalf("at rest: fadingEdgeMask = %+v, want nil", mask)
	}

	v.offset.Y = driver.SoftEdgeTail / 2
	mask := fadingEdgeMask(v)
	if mask == nil || len(mask.Stops) == 0 {
		t.Fatal("half under: fadingEdgeMask = nil, want non-nil")
	}
	if a := float32(mask.Stops[0].Color&0xff) / 255; math.Abs(float64(a-(1-driver.EdgeTint/2))) > 0.01 {
		t.Errorf("half under top alpha = %v, want %v", a, 1-driver.EdgeTint/2)
	}

	v.offset.Y = 200
	mask = fadingEdgeMask(v)
	if mask == nil || len(mask.Stops) == 0 {
		t.Fatal("well under: fadingEdgeMask = nil, want non-nil")
	}
	if a := float32(mask.Stops[0].Color&0xff) / 255; math.Abs(float64(a-(1-driver.EdgeTint))) > 0.01 {
		t.Errorf("well under top alpha = %v, want %v", a, 1-driver.EdgeTint)
	}

	// Opaque tint uses the tint overlay rather than fading content.
	v.scroll.Edges[driver.SideTop].Tint = driver.RGB(0xf0f0f0)
	if mask := fadingEdgeMask(v); mask != nil {
		t.Fatalf("opaque background: fadingEdgeMask = %+v, want nil", mask)
	}
}
