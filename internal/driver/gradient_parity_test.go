package driver

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"testing"
)

// gradientCorpus calls paint with every geometry, color space and repetition over fixed and seeded random stops.
func gradientCorpus(paint func(g *Gradient, size Size)) {
	blue, yellow := RGB(0x0000ff), RGB(0xffff00)
	sets := [][]ColorStop{
		{{Color: blue}},
		{{Color: blue}, {Color: yellow}},
		{{Color: blue}, {Color: blue}},
		{{Color: blue}, {Color: RGBA(0x0000ff, 0)}},
		{{Color: RGBA(0x0000ff, 0)}, {Color: yellow}},
		{{Color: Transparent}, {Color: yellow}},
		{{Color: RGB(0)}, {Color: Transparent}},
		{{Color: RGBA(0xff0000, 0.2)}, {Color: RGBA(0xff0000, 0.9)}},
		{{Color: RGBA(0xff0000, 0.5)}, {Color: RGBA(0x00ff00, 0.5)}},
		{{Color: RGBA(0xff0000, 0)}, {Color: RGBA(0x00ff00, 0)}},
		{{Color: blue, At: Pct(-50)}, {Color: yellow, At: Pct(150)}},
		{{Color: blue, At: Pct(0)}, {Color: yellow, At: Pct(200)}},
		{{Color: blue, At: Pct(-20)}, {Color: yellow, At: Pct(-10)}},
		{{Color: blue, At: Pct(110)}, {Color: yellow, At: Pct(120)}},
		{{Color: blue, At: Pct(20)}, {Color: yellow, At: Pct(80)}},
		{{Color: blue, At: Pct(0)}, {Color: blue, At: Pct(10)}, {Color: yellow, At: Pct(10)}, {Color: yellow, At: Pct(20)}},
		{{Color: blue, At: Pt(10)}, {Color: yellow}, {Color: RGB(0xff0000), At: Pt(70)}},
	}
	r := rand.New(rand.NewPCG(6437, 6153))
	for range 300 {
		stops := make([]ColorStop, 2+r.IntN(4))
		for i := range stops {
			alpha := []float32{0, 1, 1, r.Float32()}[r.IntN(4)]
			stops[i] = ColorStop{Color: RGBA(r.Uint32()&0xffffff, alpha)}
			if i > 0 && r.IntN(5) == 0 {
				stops[i].Color = stops[i-1].Color
			}
			if r.IntN(2) == 0 {
				stops[i].At = Pct(float32(r.IntN(160) - 30))
			}
		}
		sets = append(sets, stops)
	}
	for _, stops := range sets {
		for _, kind := range []GradientKind{GradientLinear, GradientRadial, GradientConic} {
			for _, space := range []ColorSpace{ColorSpaceOklab, ColorSpaceOklch, ColorSpaceLinearSRGB, ColorSpaceSRGB} {
				for _, repeating := range []bool{false, true} {
					paint(&Gradient{Kind: kind, Angle: 90, Space: space, Repeating: repeating, Stops: stops}, Size{Width: 200, Height: 100})
				}
			}
		}
	}
}

// gradientGolden is the hash of the corpus's stops as painted before the allocation and conversion shortcuts of #6437.
const gradientGolden uint64 = 0x4d69ab90940604cc

func TestGradientPaintStopsMatchGolden(t *testing.T) {
	h := fnv.New64a()
	var buf []byte
	gradientCorpus(func(g *Gradient, size Size) {
		p, ok := g.Paint(size)
		if !ok {
			t.Fatal("no paint")
		}
		buf = binary.LittleEndian.AppendUint32(buf[:0], uint32(len(p.Stops)))
		for _, s := range p.Stops {
			buf = binary.LittleEndian.AppendUint64(buf, uint64(s.Color))
			buf = binary.LittleEndian.AppendUint32(buf, math.Float32bits(s.Offset))
		}
		h.Write(buf)
	})
	if got := h.Sum64(); got != gradientGolden {
		t.Errorf("stops hash = %#x, want %#x", got, gradientGolden)
	}
}
