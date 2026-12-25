package canvastest

import (
	"fmt"
	"image"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// RampShader goes from one dark gray to another across the rectangle.
const RampShader = `package main

func Fragment(dst vec4, pos vec2) vec4 {
	v := mix(0.094, 0.153, pos.x/rectSize().x)
	return vec4(v, v, v, 1)
}
`

// Ramp is a drawing with a soft ramp, which shows its steps unless it is
// dithered.
type Ramp struct {
	Name string
	// Across is a strip across the ramp's steps, in points, where they are
	// widest, or empty where that depends on the platform's font.
	Across image.Rectangle
	draw   func(d *driver.Drawing)
}

// The ramps' size in points.
const RampWidth, RampHeight = 360, 200

// rampSolid is where a ramp's drawing has a solid color, in points.
var rampSolid = image.Rect(2, 2, 18, 14)

// ShadowRamps, GradientRamps and ShaderRamps are what a backend dithers, each
// where it can: shader is RampShader's program.
func ShadowRamps() []Ramp {
	shadow := func(d *driver.Drawing, alpha float32) *driver.Drawing {
		return d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, RampWidth, RampHeight).
			SetShadow(driver.RGBA(0x1e1b4b, alpha), 90, 3.5, 70).SetFillColor(driver.RGB(0x3366cc))
	}
	return []Ramp{
		{"shadow", image.Rect(196, 90, 300, 94), func(d *driver.Drawing) { shadow(d, 0.06).FillRect(20, 20, 120, 160) }},
		{"shadow of a stroke", image.Rect(216, 90, 300, 94), func(d *driver.Drawing) {
			shadow(d, 0.12).SetStrokeColor(driver.RGB(0x3366cc)).SetLineWidth(60).
				BeginPath().MoveTo(100, 20).LineTo(100, 180).Stroke()
		}},
		{"shadow under a transform", image.Rect(196, 90, 300, 94), func(d *driver.Drawing) {
			shadow(d, 0.06).Translate(80, 100).Rotate(0.02).Scale(2, 0.5).FillRect(-30, -160, 60, 320)
		}},
	}
}

func GradientRamps() []Ramp {
	stops := []driver.GradientStop{{Color: driver.RGB(0x18181b)}, {Offset: 1, Color: driver.RGB(0x27272a)}}
	linear := driver.CanvasLinear(0, 0, RampWidth, 10, stops...)
	across := image.Rect(40, 98, 320, 102)
	return []Ramp{
		{"linear gradient", across, func(d *driver.Drawing) {
			d.SetFillGradient(linear).FillRect(0, 0, RampWidth, RampHeight)
		}},
		{"translucent gradient", across, func(d *driver.Drawing) {
			d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, RampWidth, RampHeight)
			d.SetAlpha(0.5).SetFillGradient(driver.CanvasLinear(0, 0, RampWidth, 0, driver.GradientStop{Color: driver.RGBA(0x000000, 0.08)},
				driver.GradientStop{Offset: 1, Color: driver.RGBA(0x000000, 0.01)})).FillRect(0, 0, RampWidth, RampHeight)
		}},
		{"radial gradient", image.Rect(190, 98, 350, 102), func(d *driver.Drawing) {
			d.SetFillGradient(driver.CanvasRadial(150, 90, 5, 180, 100, 220, stops...)).FillRect(0, 0, RampWidth, RampHeight)
		}},
		{"conic gradient", image.Rect(40, 20, 320, 24), func(d *driver.Drawing) {
			d.SetFillGradient(driver.CanvasConic(1, 180, 100, stops...)).FillRect(0, 0, RampWidth, RampHeight)
		}},
		{"gradient of a stroke", across, func(d *driver.Drawing) {
			d.SetStrokeGradient(linear).SetLineWidth(60).BeginPath().MoveTo(20, 100).LineTo(340, 100).Stroke()
		}},
		{"gradient of a text", image.Rectangle{}, func(d *driver.Drawing) {
			d.SetFillGradient(linear).FillText("\u2014\u2014\u2014", 0, 180, driver.Font{Size: 200, Weight: 700})
		}},
	}
}

func ShaderRamps(shader *driver.ShaderProgram) []Ramp {
	paint := driver.NewShaderPaint(&driver.Shader{Program: shader})
	across := image.Rect(40, 98, 320, 102)
	return []Ramp{
		{"shader", across, func(d *driver.Drawing) { d.DrawShader(paint, 3, 5, 353, 191) }},
		{"translucent shader", across, func(d *driver.Drawing) {
			d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, RampWidth, RampHeight)
			d.SetAlpha(0.5).DrawShader(paint, 3, 5, 353, 191)
		}},
	}
}

// Drawing records the ramp, dithered or not, with a rectangle over it whose
// left edge node 1 moves when moving is set.
func (r Ramp) Drawing(text driver.TextEngine, dither, moving bool) *driver.Drawing {
	d := driver.NewDrawing(text).SetDither(dither)
	r.draw(d.Save())
	d.Restore()
	s := rampSolid
	d.SetFillColor(driver.RGB(0x7f8081)).FillRect(float32(s.Min.X), float32(s.Min.Y), float32(s.Dx()), float32(s.Dy()))
	if moving {
		d.SetFillColor(driver.RGBA(0x00aa00, 0.3)).BeginPath().Rect(61, 33, 107, 119).Bind(driver.ArgX, node(1)).Fill()
	}
	return d
}

// Check returns what is wrong with captures of the ramp at scale pixels a
// point, not dithered and dithered: the first has steps, the second has none
// and stays close to it, and solid colors are the same.
func (r Ramp) Check(off, on *image.RGBA, scale int) []string {
	var failed []string
	fail := func(format string, args ...any) { failed = append(failed, fmt.Sprintf(format, args...)) }
	across := image.Rectangle{Min: r.Across.Min.Mul(scale), Max: r.Across.Max.Mul(scale)}
	if across.Empty() {
		if n, _ := DifferBy(off, on, 0); n < 1000 {
			fail("dithering changed %d pixels", n)
		}
	} else {
		if n := flat(off, across); n < 20 {
			fail("not dithered, the widest step is %d pixels: the ramp tests nothing", n)
		}
		if n := flat(on, across); n > 12 {
			fail("dithered, %d pixels across are one color", n)
		}
	}
	// A conic gradient's seam may fall to the other side of a pixel.
	if n, at := DifferBy(off, on, 3); n > RampWidth*scale {
		fail("dithering moved %d pixels by more than 3 levels, the first at %v from %v to %v", n, at, off.RGBAAt(at.X, at.Y), on.RGBAAt(at.X, at.Y))
	}
	solid := image.Rectangle{Min: rampSolid.Min.Mul(scale), Max: rampSolid.Max.Mul(scale)}
	if n, at := DifferBy(off.SubImage(solid).(*image.RGBA), on.SubImage(solid).(*image.RGBA), 0); n > 0 {
		fail("dithering changed a solid color at %v to %v", at, on.RGBAAt(at.X, at.Y))
	}
	return failed
}

// flat returns how many columns of the strip in a row are one color, the
// widest such place.
func flat(img *image.RGBA, strip image.Rectangle) int {
	run, most := 0, 0
	for x := strip.Min.X; x < strip.Max.X; x++ {
		same := true
		first := img.RGBAAt(max(x-1, strip.Min.X), strip.Min.Y)
		for y := strip.Min.Y; y < strip.Max.Y; y++ {
			same = same && img.RGBAAt(x, y) == first
		}
		if same {
			run++
		} else {
			run = 0
		}
		most = max(most, run)
	}
	return most
}
