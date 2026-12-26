package geometry

import "testing"

var benchColor Color
var benchBool bool

func BenchmarkMixColorsOklab(b *testing.B) {
	a, c := RGB(0x336699), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceOklab)
	}
}

func BenchmarkMixColorsOklch(b *testing.B) {
	a, c := RGB(0x336699), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceOklch)
	}
}

func BenchmarkMixColorsLinearSRGB(b *testing.B) {
	a, c := RGB(0x336699), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceLinearSRGB)
	}
}

func BenchmarkMixColorsSRGB(b *testing.B) {
	a, c := RGB(0x336699), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceSRGB)
	}
}

func BenchmarkMixColorsTransparentEndpoint(b *testing.B) {
	a, c := Color(0x33669900), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceOklab)
	}
}

func BenchmarkMixColorsEqualRGB(b *testing.B) {
	a, c := Color(0x33669980), Color(0x336699ff)
	for b.Loop() {
		benchColor = MixColors(a, c, 0.37, ColorSpaceOklab)
	}
}

func BenchmarkMixColorsBoundary(b *testing.B) {
	a, c := RGB(0x336699), RGB(0xff8800)
	for b.Loop() {
		benchColor = MixColors(a, c, 0, ColorSpaceOklab)
	}
}

func BenchmarkColorDark(b *testing.B) {
	c := RGB(0x336699)
	for b.Loop() {
		benchBool = c.Dark()
	}
}
