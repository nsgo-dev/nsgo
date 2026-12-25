package canvasmesh

import (
	"flag"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var updateCrossArch = flag.Bool("update", false, "rewrite testdata/crossarch.golden; run it on amd64 with GOAMD64=v1, whose compiler fuses no multiply-adds")

// crossArchCase is a mesh of the test set.
type crossArchCase struct {
	name     string
	smooth   bool
	scale    float64
	device   bool // whether the target is aligned to a flipped, offset device
	bgra     bool
	vertices []driver.CanvasVertex
}

// crossArchSeed starts the test set's sequence of triangles.
const crossArchSeed = 2463534242

// crossArchMesh returns 90 overlapping triangles from the sequence that starts at seed, at any angle, with vertex colors when tinted.
func crossArchMesh(seed uint32, tinted bool, uv float32) []driver.CanvasVertex {
	next := func(lo, hi float32) driver.Points {
		seed = seed*1664525 + 1013904223
		return driver.Points(lo + float32(float32(seed>>12)/(1<<20)*(hi-lo)))
	}
	out := make([]driver.CanvasVertex, 0, 270)
	for range 90 {
		x, y := next(-5, 115), next(-5, 115)
		for range 3 {
			var c driver.Color
			if tinted {
				c = driver.Color(uint32(next(0, 1<<24))<<8 | uint32(next(80, 256)))
			}
			out = append(out, vertexAt(x+next(-40, 40), y+next(-40, 40), next(-2, 18)*driver.Points(uv), next(-2, 18)*driver.Points(uv), c))
		}
	}
	return out
}

func crossArchCases(seed uint32) []crossArchCase {
	return []crossArchCase{
		{name: "smooth", smooth: true, scale: 1, vertices: crossArchMesh(seed, false, 1)},
		{name: "nearest", scale: 1.5, vertices: crossArchMesh(seed, false, 1)},
		{name: "tinted", smooth: true, scale: 1, vertices: crossArchMesh(seed, true, 1)},
		{name: "tinted-scaled", smooth: true, scale: 1.37, bgra: true, vertices: crossArchMesh(seed, true, 1)},
		{name: "device", smooth: true, scale: 1.25, device: true, vertices: crossArchMesh(seed, true, 1)},
		{name: "wide", smooth: true, scale: 1, vertices: crossArchMesh(seed, true, 1e9)},
	}
}

func crossArchTexture() (*image.RGBA, Texture) {
	pixels := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			a := uint8(255 - x*y/2)
			pixels.Set(x, y, color.NRGBA{R: uint8(x * 17), G: uint8(y * 17), B: uint8((x*7 + y*11) * 3), A: a})
		}
	}
	return pixels, RGBA(pixels, driver.Size{})
}

// crossArchTarget draws c.
func crossArchTarget(t testing.TB, c crossArchCase) Target {
	pixels, tex := crossArchTexture()
	d := driver.NewDrawing(nil).SetImageSmoothing(c.smooth).DrawVertices(driver.ImageSource{Pixels: pixels}, c.vertices)
	op := &d.Ops[len(d.Ops)-1]
	dst := Bounds(d, op, tex, c.scale)
	if c.device {
		var aligned bool
		if dst, aligned = Device(d, op, tex, -c.scale, c.scale, 201.3, 7.7); !aligned {
			t.Fatalf("%s: Device fell back to Bounds", c.name)
		}
	}
	dst.BGRA, dst.Stride = c.bgra, dst.Width*4
	dst.Pix = make([]byte, dst.Stride*dst.Height)
	Draw(dst, d, op, tex)
	return dst
}

// TestMeshMatchesAcrossArchitectures holds the meshes' pixels to checksums of every 16 rows computed on amd64, so a multiply-add that arm64 or another target fuses where amd64 does not shows as a changed line (#6163).
func TestMeshMatchesAcrossArchitectures(t *testing.T) {
	var got strings.Builder
	for _, c := range crossArchCases(crossArchSeed) {
		dst := crossArchTarget(t, c)
		fmt.Fprintf(&got, "%s %dx%d", c.name, dst.Width, dst.Height)
		for y := 0; y < dst.Height; y += 16 {
			fmt.Fprintf(&got, " %08x", crc32.ChecksumIEEE(dst.Pix[y*dst.Stride:min(y+16, dst.Height)*dst.Stride]))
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

func BenchmarkDraw(b *testing.B) {
	pixels, tex := crossArchTexture()
	for _, c := range crossArchCases(crossArchSeed) {
		d := driver.NewDrawing(nil).SetImageSmoothing(c.smooth).DrawVertices(driver.ImageSource{Pixels: pixels}, c.vertices)
		op := &d.Ops[len(d.Ops)-1]
		dst := Bounds(d, op, tex, 4)
		dst.Stride = dst.Width * 4
		dst.Pix = make([]byte, dst.Stride*dst.Height)
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				Draw(dst, d, op, tex)
			}
		})
	}
}
