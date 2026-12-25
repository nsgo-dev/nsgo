package svgdecode

import (
	"flag"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var updateCrossArch = flag.Bool("update", false, "rewrite testdata/crossarch.golden; run it on amd64 with GOAMD64=v1, whose compiler fuses no multiply-adds")

// crossArchSide is the width and height of the test set's pictures, in pixels.
const crossArchSide = 160

// crossArchSVGs are documents drawn whole, parser included.
var crossArchSVGs = []struct{ name, doc string }{
	{"svg-gradients", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 97 97"><defs>
<linearGradient id="a" x1="0.1" y1="0.2" x2="0.83" y2="0.91"><stop offset="0" stop-color="#1b7fd3"/><stop offset="0.37" stop-color="#f2a33c" stop-opacity="0.6"/><stop offset="1" stop-color="#c2185b"/></linearGradient>
<linearGradient id="b" x1="3" y1="5" x2="17" y2="11" gradientUnits="userSpaceOnUse" spreadMethod="reflect" gradientTransform="rotate(23) scale(1.3 0.7)"><stop offset="0.1" stop-color="#0a5"/><stop offset="0.9" stop-color="#50a" stop-opacity="0.3"/></linearGradient>
<radialGradient id="c" cx="0.52" cy="0.47" r="0.43" fx="0.31" fy="0.36" spreadMethod="repeat"><stop offset="0" stop-color="#fff"/><stop offset="0.6" stop-color="#e33" stop-opacity="0.8"/><stop offset="1" stop-color="#113"/></radialGradient></defs>
<rect x="2.3" y="3.1" width="51.7" height="43.9" fill="url(#a)"/><circle cx="66.6" cy="33.3" r="27.7" fill="url(#c)"/><path d="M7 91C21 43 57 97 91 51L88 93Z" fill="url(#b)"/></svg>`},
	{"svg-strokes", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 97 97" fill="none" stroke-width="5.3">
<path d="M9 21L31 7L43 29L71 11L89 33" stroke="#1976d2" stroke-linejoin="round" stroke-linecap="round"/><path d="M9 47L31 33L43 55L71 37L89 59" stroke="#d32f2f" stroke-opacity="0.7"/><path d="M11 77A23 13 27 1 1 61 71Q79 43 90 88" stroke="#388e3c" stroke-width="3.7" stroke-linecap="square" stroke-linejoin="bevel"/><ellipse cx="49" cy="49" rx="41.3" ry="22.9" transform="rotate(-31 49 49)" stroke="#333" stroke-width="0.9"/></svg>`},
	{"svg-transforms", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 97 97"><defs><clipPath id="k"><circle cx="50" cy="46" r="39.1"/></clipPath></defs>
<g clip-path="url(#k)" opacity="0.83"><g transform="translate(13 7) rotate(17) scale(1.31 0.77)"><rect width="57" height="61" rx="9.3" fill="#26a69a"/></g><g transform="skewX(19) translate(-3 31)"><rect x="11" y="3" width="43" height="29" fill="#ffb300" fill-opacity="0.55"/></g><path transform="matrix(0.71 0.43 -0.37 0.89 31 -9)" fill-rule="evenodd" fill="#5e35b1" fill-opacity="0.66" d="M41 7L63 71L9 31L73 31L19 71Z"/></g></svg>`},
}

// crossArchKinds are the drawings crossArchDrawing makes.
var crossArchKinds = []string{"edges", "gradients", "strokes", "transforms", "clips"}

// crossArchSeed starts the test set's sequence of shapes.
const crossArchSeed = 2463534242

// crossArchDrawing plays 48 overlapping shapes from the sequence that starts at seed: kind chooses what they stress.
func crossArchDrawing(kind string, seed uint32) *driver.Drawing {
	next := func(lo, hi float32) float32 {
		seed = seed*1664525 + 1013904223
		return lo + float32(float32(seed>>12)/(1<<20)*(hi-lo))
	}
	color := func() driver.Color { return driver.Color(uint32(next(0, 1<<24))<<8 | uint32(next(60, 256))) }
	d := &driver.Drawing{}
	for i := range 48 {
		x, y, w, h := next(-10, 130), next(-10, 130), next(9, 71), next(9, 71)
		d.Save().BeginPath()
		switch kind {
		case "edges":
			// Edges on quarters of a pixel, so whole rows and columns share a coverage that can put a channel on a rounding tie.
			quarter := func(v float32) float32 { return float32(int(v*4)) / 4 }
			d.SetFillColor(color()|driver.Color(i%2*0xff)).Rect(quarter(x), quarter(y), quarter(w), quarter(h)).Fill()
		case "gradients":
			g := driver.CanvasLinear(next(0, 80), next(0, 80), next(80, 160), next(80, 160))
			if i%2 == 1 {
				g = driver.CanvasRadial(x+w/2, y+h/2, next(0, 5), x+w/2+next(-6, 6), y+h/2, next(15, 40))
			}
			g.Spread = driver.GradientSpread(i % 3)
			g.Stops = []driver.GradientStop{{Color: color()}, {Color: color(), Offset: next(0.2, 0.8)}, {Color: color(), Offset: 1}}
			d.SetFillGradient(g).SetAlpha(next(0.4, 1)).Rect(x, y, w, h).Fill()
		case "strokes":
			d.SetStrokeColor(color()).SetLineWidth(next(0.4, 9)).SetLineCap(driver.LineCap(i % 3)).SetLineJoin(driver.LineJoin(i / 3 % 3))
			d.MoveTo(x, y).LineTo(x+w, y+h/3).QuadTo(x+w/2, y+h, x, y+h/2).CubicTo(x-w/2, y, x+w, y-h/2, x+w/2, y+h).Stroke()
		case "transforms":
			d.Translate(x+w/2, y+h/2).Rotate(next(0, 6)).Scale(next(0.5, 1.6), next(0.5, 1.6)).Transform(1, next(-0.4, 0.4), next(-0.4, 0.4), 1, 0, 0)
			d.SetFillColor(color())
			switch i % 3 {
			case 0:
				d.Rect(-w/2, -h/2, w, h)
			case 1:
				d.RoundRect(-w/2, -h/2, w, h, next(1, 12))
			case 2:
				d.Ellipse(0, 0, w/2, h/2)
			}
			d.Fill()
		case "clips":
			d.Ellipse(x+w/2, y+h/2, w/2, h/2).Clip().BeginPath().Arc(x+w/3, y+h/3, w/2, next(0, 3), next(3, 6), i%2 == 0).Clip()
			d.SetFillColor(color()).BeginPath().MoveTo(x, y).LineTo(x+w, y+h/2).LineTo(x, y+h).LineTo(x+w/2, y-h/2).LineTo(x+w/2, y+h).FillEvenOdd()
			if i%4 == 0 {
				d.Clear(x+w/4, y+h/4, w/3, h/3)
			}
		}
		d.Restore()
	}
	return d
}

type crossArchPicture struct {
	name string
	pix  []byte
}

// crossArchPictures draws the test set.
func crossArchPictures(t testing.TB) []crossArchPicture {
	var out []crossArchPicture
	for _, s := range crossArchSVGs {
		pix, err := RasterizeAsset([]byte(s.doc), crossArchSide, crossArchSide)
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		out = append(out, crossArchPicture{s.name, pix})
	}
	for _, kind := range crossArchKinds {
		pix, err := rasterize(crossArchDrawing(kind, crossArchSeed), crossArchSide, crossArchSide)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		out = append(out, crossArchPicture{kind, pix})
	}
	return out
}

// TestRasterMatchesAcrossArchitectures holds the rasterizer's pixels to checksums of every 16 rows computed on amd64, so a multiply-add that arm64 or another target fuses where amd64 does not shows as a changed line (#6163).
func TestRasterMatchesAcrossArchitectures(t *testing.T) {
	var got strings.Builder
	for _, p := range crossArchPictures(t) {
		fmt.Fprintf(&got, "%s", p.name)
		for i := 0; i < len(p.pix); i += 16 * crossArchSide * 4 {
			fmt.Fprintf(&got, " %08x", crc32.ChecksumIEEE(p.pix[i:i+16*crossArchSide*4]))
		}
		got.WriteByte('\n')
	}
	path := filepath.Join("testdata", "crossarch.golden")
	if *updateCrossArch {
		if err := os.WriteFile(path, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
	if len(gotLines) != len(wantLines) {
		t.Fatalf("%d lines, want %d", len(gotLines), len(wantLines))
	}
	for i := range gotLines {
		if gotLines[i] != wantLines[i] {
			t.Errorf("checksums of each 16 rows:\n got %s\nwant %s", gotLines[i], wantLines[i])
		}
	}
}

func BenchmarkRasterize(b *testing.B) {
	for _, kind := range crossArchKinds {
		d := crossArchDrawing(kind, crossArchSeed)
		b.Run(kind, func(b *testing.B) {
			for b.Loop() {
				if _, err := rasterize(d, crossArchSide, crossArchSide); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	// A picture of many covered pixels per edge, where blending dominates.
	d := (&driver.Drawing{}).SetFillGradient(driver.CanvasRadial(300, 300, 0, 512, 512, 700, driver.GradientStop{Color: driver.RGBA(0x3366cc, .8)}, driver.GradientStop{Color: driver.RGBA(0xffcc33, .4), Offset: 1})).
		BeginPath().Ellipse(512, 512, 500, 500).Fill()
	b.Run("large", func(b *testing.B) {
		for b.Loop() {
			if _, err := rasterize(d, 1024, 1024); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkFitPremultiplied(b *testing.B) {
	pix := make([]byte, 512*512*4)
	for i := range pix {
		pix[i] = byte(i * 37)
	}
	for _, side := range []int{200, 1024} {
		b.Run(fmt.Sprint(side), func(b *testing.B) {
			for b.Loop() {
				FitPremultiplied(pix, 512, 512, side, side)
			}
		})
	}
}
