package geometry_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/geometry"
)

// The types are core's own, so values pass between the packages without conversion; this does not compile otherwise.
var (
	_ core.Color  = geometry.Color(0)
	_ core.Point  = geometry.Point{}
	_ core.Size   = geometry.Size{}
	_ core.Bounds = geometry.Bounds{}
	_ core.Points = geometry.Points(0)

	_ geometry.Color = core.RGB(0)
)

func TestValuesAreCores(t *testing.T) {
	if geometry.RGB(0x336699) != core.RGB(0x336699) || geometry.RGBA(0x336699, 0.55) != core.RGBA(0x336699, 0.55) {
		t.Error("geometry's colors differ from core's")
	}
	if geometry.Transparent != core.Transparent {
		t.Errorf("geometry.Transparent = %#x, core.Transparent = %#x", geometry.Transparent, core.Transparent)
	}
	if !geometry.Auto.IsAuto() || !core.Auto.IsAuto() {
		t.Error("Auto is not auto")
	}
	b := geometry.Bounds{Origin: core.Point{X: 1, Y: 2}, Size: core.Size{Width: 3, Height: 4}}
	if !b.Contains(geometry.Point{X: 2, Y: 3}) || b.Contains(core.Point{X: 4, Y: 2}) {
		t.Errorf("%v.Contains is wrong", b)
	}
}
