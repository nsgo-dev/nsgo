package driver

import "testing"

func BenchmarkGradientPaint(b *testing.B) {
	blue, yellow, red := RGB(0x0000ff), RGB(0xffff00), RGB(0xff0000)
	for _, c := range []struct {
		name string
		g    Gradient
	}{
		{"TwoStopOklab", Gradient{Angle: 90, Stops: []ColorStop{{Color: blue}, {Color: yellow}}}},
		{"AlphaFade", Gradient{Angle: 90, Stops: []ColorStop{{Color: blue}, {Color: RGBA(0x0000ff, 0)}}}},
		{"MultiStop", Gradient{Angle: 90, Stops: []ColorStop{{Color: blue}, {Color: yellow}, {Color: red}, {Color: blue}, {Color: yellow}}}},
		{"TwoStopOklch", Gradient{Angle: 90, Space: ColorSpaceOklch, Stops: []ColorStop{{Color: blue}, {Color: yellow}}}},
		{"TwoStopSRGB", Gradient{Angle: 90, Space: ColorSpaceSRGB, Stops: []ColorStop{{Color: blue}, {Color: yellow}}}},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c.g.Paint(Size{Width: 200, Height: 100})
			}
		})
	}
}
