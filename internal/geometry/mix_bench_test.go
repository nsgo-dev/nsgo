package geometry

import "testing"

var (
	benchColorSink Color
	benchBoolSink  bool
)

func BenchmarkMixColors(b *testing.B) {
	a := RGB(0x2563eb)
	c := RGB(0xf97316)
	semiA := RGBA(0x2563eb, 0.25)
	semiSame := RGBA(0x2563eb, 0.85)
	cases := []struct {
		name  string
		a, b  Color
		t     float32
		space ColorSpace
	}{
		{"Oklab", a, c, 0.37, ColorSpaceOklab},
		{"Oklch", a, c, 0.37, ColorSpaceOklch},
		{"LinearSRGB", a, c, 0.37, ColorSpaceLinearSRGB},
		{"SRGB", a, c, 0.37, ColorSpaceSRGB},
		{"BlendChannels", a, c, 0.37, BlendChannels},
		{"TransparentStart", Transparent, c, 0.37, ColorSpaceOklab},
		{"TransparentEnd", a, Transparent, 0.37, ColorSpaceOklab},
		{"SameRGB", semiA, semiSame, 0.37, ColorSpaceOklab},
		{"BoundaryT0", a, c, 0, ColorSpaceOklab},
		{"BoundaryT1", a, c, 1, ColorSpaceOklab},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			var sink Color
			for b.Loop() {
				sink = MixColors(tc.a, tc.b, tc.t, tc.space)
			}
			benchColorSink = sink
		})
	}
}

func BenchmarkColorDark(b *testing.B) {
	colors := [8]Color{
		RGB(0x000000),
		RGB(0x1e293b),
		RGB(0x2563eb),
		RGB(0x64748b),
		RGB(0x94a3b8),
		RGB(0xe2e8f0),
		RGB(0xf97316),
		RGB(0xffffff),
	}
	var sink bool
	for i := 0; b.Loop(); i++ {
		sink = colors[i&7].Dark()
	}
	benchBoolSink = sink
}
