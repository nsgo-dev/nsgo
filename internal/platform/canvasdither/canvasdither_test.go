package canvasdither

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPatternHasEachRankOnce(t *testing.T) {
	var seen [Side * Side]bool
	for y := range Side {
		for x := range Side {
			seen[rank(x, y)] = true
			if rank(x, y) != rank(x+Side, y+3*Side) {
				t.Errorf("the pattern does not repeat at %d, %d", x, y)
			}
		}
	}
	for r, ok := range seen {
		if !ok {
			t.Errorf("rank %d is missing", r)
		}
	}
}

func TestAlignCoversWholePeriods(t *testing.T) {
	if got, want := Align(image.Rect(-3, 8, 17, 9)), image.Rect(-8, 8, 24, 16); got != want {
		t.Errorf("Align = %v, want %v", got, want)
	}
}

// crop returns the pixels of part, inside r, of pix, r's.
func crop(pix []byte, r, part image.Rectangle) []byte {
	var out []byte
	for y := part.Min.Y; y < part.Max.Y; y++ {
		at := 4 * ((y-r.Min.Y)*r.Dx() + part.Min.X - r.Min.X)
		out = append(out, pix[at:at+4*part.Dx()]...)
	}
	return out
}

func box(bounds, ink image.Rectangle, v byte) *image.Alpha {
	m := image.NewAlpha(bounds)
	for y := ink.Min.Y; y < ink.Max.Y; y++ {
		for x := ink.Min.X; x < ink.Max.X; x++ {
			m.Pix[m.PixOffset(x, y)] = v
		}
	}
	return m
}

// checkCells reports the cells of the pattern in the rows of r from y whose
// channel does not average to want's: undithered steps are half a level off.
func checkCells(t *testing.T, pix []byte, r image.Rectangle, y, channel int, want func(x int) float64) {
	t.Helper()
	for x := (r.Min.X + 7) &^ 7; x+8 <= r.Max.X; x += 8 {
		got, exact := 0.0, 0.0
		for dx := range 8 {
			for dy := range 8 {
				got += float64(pix[4*((y+dy-r.Min.Y)*r.Dx()+x+dx-r.Min.X)+channel]) / 64
			}
			exact += want(x+dx) / 8
		}
		if math.Abs(got-exact) > 0.1 {
			t.Errorf("the cell at %d averages %.2f, want %.2f", x, got, exact)
		}
	}
}

func TestShadowHidesStepsAndKeepsItsMean(t *testing.T) {
	const sigma = 40
	ink := image.Rect(200, 200, 600, 600)
	mask := box(image.Rect(0, 0, 800, 800), ink, 255)
	color := driver.RGBA(0x1e1b4b, 0.1)
	pix, at := Shadow(mask, sigma, color, mask.Rect)
	if want := ink.Inset(-Reach(sigma)); at != want {
		t.Fatalf("the shadow covers %v, want %v", at, want)
	}
	// Across the middle, where the blur down keeps the whole mask.
	row := make([]float64, 800)
	for x := ink.Min.X; x < ink.Max.X; x++ {
		row[x] = 255 * 0.1
	}
	for range 3 {
		out, r := make([]float64, len(row)), radius(sigma)
		for x := range out {
			for i := max(x-r, 0); i <= min(x+r, len(row)-1); i++ {
				out[x] += row[i] / float64(2*r+1)
			}
		}
		row = out
	}
	checkCells(t, pix, at, 400, 3, func(x int) float64 { return row[x] * 26 / 25.5 })
	for i := 0; i < len(pix); i += 4 {
		if pix[i] > pix[i+3] || pix[i+1] > pix[i+3] || pix[i+2] > pix[i+3] {
			t.Fatalf("pixel %v is not premultiplied", pix[i:i+4])
		}
	}
}

func TestShadowKeepsWholeLevels(t *testing.T) {
	mask := box(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100), 255)
	pix, at := Shadow(mask, 4, driver.RGB(0x123456), image.Rect(40, 40, 60, 60))
	if at != image.Rect(40, 40, 60, 60) {
		t.Fatalf("the shadow covers %v", at)
	}
	for i := 0; i < len(pix); i += 4 {
		if !bytes.Equal(pix[i:i+4], []byte{0x56, 0x34, 0x12, 0xff}) {
			t.Fatalf("under the middle of an opaque shadow, %v", pix[i:i+4])
		}
	}
}

func TestShadowIsTheSameWithinAnyClip(t *testing.T) {
	for _, sigma := range []float64{0, 0.7, 3, 17.3} {
		whole := image.Rect(-60, -40, 300, 260)
		mask := box(whole.Inset(-Reach(sigma)), image.Rect(30, 50, 130, 140), 200)
		pix, at := Shadow(mask, sigma, driver.RGBA(0x336699, 0.4), whole)
		for _, clip := range []image.Rectangle{image.Rect(13, 41, 77, 60), image.Rect(-7, 3, 200, 90), image.Rect(120, 130, 133, 139)} {
			part, got := Shadow(mask, sigma, driver.RGBA(0x336699, 0.4), clip)
			if want := clip.Intersect(at); got != want {
				t.Fatalf("deviation %v within %v covers %v, want %v", sigma, clip, got, want)
			}
			if !bytes.Equal(part, crop(pix, at, got)) {
				t.Errorf("deviation %v within %v: the pixels differ", sigma, clip)
			}
		}
	}
	empty := box(image.Rect(0, 0, 50, 50), image.Rectangle{}, 0)
	if _, at := Shadow(empty, 5, driver.RGB(0), empty.Rect); !at.Empty() {
		t.Errorf("an empty mask's shadow covers %v", at)
	}
}

var identity = [6]float64{1, 0, 0, 1, 0, 0}

// at is the gradient's color at offset t, premultiplied levels in BGRA.
func levels(g *driver.CanvasGradient, t, alpha float64) [4]float64 {
	switch g.Spread {
	case driver.SpreadRepeat:
		t -= math.Floor(t)
	case driver.SpreadReflect:
		if t = math.Mod(math.Abs(t), 2); t > 1 {
			t = 2 - t
		}
	}
	s := g.Stops
	i := 0
	for i < len(s)-1 && t >= float64(s[i+1].Offset) {
		i++
	}
	mix := func(j int) [4]float64 {
		r, g, b, a := s[j].Color.Components()
		return [4]float64{b, g, r, a}
	}
	c := mix(i)
	if t < float64(s[0].Offset) {
		c = mix(0)
	} else if i < len(s)-1 {
		n, k := mix(i+1), (t-float64(s[i].Offset))/float64(s[i+1].Offset-s[i].Offset)
		for j := range c {
			c[j] += (n[j] - c[j]) * k
		}
	}
	a := c[3] * alpha * 255
	return [4]float64{c[0] * a, c[1] * a, c[2] * a, a}
}

func draw(g *Gradient, r image.Rectangle) []byte {
	pix := make([]byte, 4*r.Dx()*r.Dy())
	g.Draw(pix, 4*r.Dx(), r)
	return pix
}

func TestGradientIsWithinALevelOfTheExactColor(t *testing.T) {
	stops := []driver.GradientStop{{Offset: 0.1, Color: driver.RGBA(0x3366ff, 0.8)}, {Offset: 0.5, Color: driver.RGB(0x18181b)},
		{Offset: 0.5, Color: driver.RGB(0xffffff)}, {Offset: 0.9, Color: driver.RGBA(0xff0000, 0)}}
	linear := func(x0, y0, x1, y1 float64) func(x, y float64) float64 {
		return func(x, y float64) float64 {
			dx, dy := x1-x0, y1-y0
			return ((x-x0)*dx + (y-y0)*dy) / (dx*dx + dy*dy)
		}
	}
	turned := driver.CanvasLinear(0, 0, 1, 0, stops...)
	turned.Transform = [6]float32{0, 100, -50, 0, 20, 30}
	spread := func(g *driver.CanvasGradient, s driver.GradientSpread) *driver.CanvasGradient {
		g.Spread = s
		return g
	}
	for _, c := range []struct {
		name string
		g    *driver.CanvasGradient
		t    func(x, y float64) float64
	}{
		{"linear", driver.CanvasLinear(20, 10, 180, 60, stops...), linear(20, 10, 180, 60)},
		{"repeat", spread(driver.CanvasLinear(60, 10, 90, 10, stops...), driver.SpreadRepeat), linear(60, 10, 90, 10)},
		{"reflect", spread(driver.CanvasLinear(60, 10, 90, 10, stops...), driver.SpreadReflect), linear(60, 10, 90, 10)},
		{"radial", driver.CanvasRadial(100, 50, 10, 100, 50, 90, stops...),
			func(x, y float64) float64 { return (math.Hypot(x-100, y-50) - 10) / 80 }},
		{"shrinking", driver.CanvasRadial(100, 50, 90, 100, 50, 10, stops...),
			func(x, y float64) float64 { return (90 - math.Hypot(x-100, y-50)) / 80 }},
		{"conic", driver.CanvasConic(1, 90, 50, stops...), func(x, y float64) float64 {
			t := (math.Atan2(y-50, x-90) - 1) / 2 / math.Pi
			return t - math.Floor(t)
		}},
		{"turned", turned, func(x, y float64) float64 { return (y - 30) / 100 }},
	} {
		const alpha = 0.7
		r := image.Rect(-10, -10, 210, 110)
		m := [6]float64{0.5, 0, 0, 0.5, 7, -3}
		d := NewGradient(c.g, m, alpha)
		if d == nil {
			t.Errorf("%s: no gradient", c.name)
			continue
		}
		pix := draw(d, r)
		bad := 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				at := c.t((float64(x)+0.5)*0.5+7, (float64(y)+0.5)*0.5-3)
				if math.Abs(at-0.5) < 1e-6 || math.Abs(at-math.Round(at)) < 1e-6 {
					continue // a hard stop
				}
				want := levels(c.g, at, alpha)
				got := pix[4*((y-r.Min.Y)*r.Dx()+x-r.Min.X):][:4]
				for i := range want {
					if diff := float64(got[i]) - want[i]; math.Abs(diff) >= 1+1e-3 {
						bad++
						if bad < 4 {
							t.Errorf("%s: at %d, %d %v, want %.2f", c.name, x, y, got, want)
						}
					}
				}
			}
		}
		part := image.Rect(37, 13, 111, 62)
		if !bytes.Equal(draw(d, part), crop(pix, r, part)) {
			t.Errorf("%s: a part's pixels differ from the whole's", c.name)
		}
	}
}

func TestGradientHidesSteps(t *testing.T) {
	g := driver.CanvasLinear(0, 0, 1000, 0, driver.GradientStop{Color: driver.RGB(0x18181b)}, driver.GradientStop{Offset: 1, Color: driver.RGB(0x27272a)})
	r := image.Rect(0, 0, 1000, 8)
	pix := draw(NewGradient(g, identity, 1), r)
	checkCells(t, pix, r, 0, 2, func(x int) float64 { return 0x18 + (float64(x)+0.5)/1000*(0x27-0x18) })
	for i := 3; i < len(pix); i += 4 {
		if pix[i] != 255 {
			t.Fatalf("an opaque gradient has alpha %d", pix[i])
		}
	}
}

// TestGradientLeavesOutWhatHasNoSteps has the player draw them as it does
// without dithering.
func TestGradientLeavesOutWhatHasNoSteps(t *testing.T) {
	a, b := driver.GradientStop{Color: driver.RGB(0x18181b)}, driver.GradientStop{Offset: 1, Color: driver.RGB(0x27272a)}
	flat := b
	flat.Color = a.Color
	squashed := driver.CanvasLinear(0, 0, 1, 0, a, b)
	squashed.Transform = [6]float32{1, 1, 1, 1, 0, 0}
	for name, g := range map[string]*driver.CanvasGradient{
		"one color": driver.CanvasLinear(0, 0, 9, 0, a, flat),
		"no length": driver.CanvasLinear(3, 3, 3, 3, a, b),
		"no circle": driver.CanvasRadial(3, 3, 5, 3, 3, 5, a, b),
		"no area":   squashed,
	} {
		if NewGradient(g, identity, 1) != nil {
			t.Errorf("%s: a gradient to draw", name)
		}
	}
	if NewGradient(driver.CanvasLinear(0, 0, 9, 0, a, b), identity, 0) != nil {
		t.Error("no alpha: a gradient to draw")
	}
}

func BenchmarkShadow(b *testing.B) {
	for _, c := range []struct {
		name  string
		w, h  int
		sigma float64
	}{{"card", 640, 400, 12}, {"large", 800, 800, 80}} {
		ink := image.Rect(0, 0, c.w, c.h)
		mask := box(ink.Inset(-Reach(c.sigma)), ink, 255)
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				Shadow(mask, c.sigma, driver.RGBA(0, 0.2), mask.Rect)
			}
		})
	}
}

func BenchmarkGradient(b *testing.B) {
	x, y := driver.GradientStop{Color: driver.RGB(0x18181b)}, driver.GradientStop{Offset: 1, Color: driver.RGB(0x27272a)}
	for _, g := range []*driver.CanvasGradient{driver.CanvasLinear(0, 0, 1920, 1080, x, y),
		driver.CanvasRadial(960, 540, 0, 960, 540, 1100, x, y), driver.CanvasConic(0, 960, 540, x, y)} {
		b.Run(fmt.Sprintf("radial=%v,conic=%v", g.Radial, g.Conic), func(b *testing.B) {
			for b.Loop() {
				draw(NewGradient(g, identity, 1), image.Rect(0, 0, 1920, 1080))
			}
		})
	}
}
