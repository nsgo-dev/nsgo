//go:build (darwin && !ios) || windows || (linux && !android)

package nsgotest

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"path/filepath"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestWindowlessShaderDraw renders drawings that shade with Kage programs the
// process has not compiled yet: Render enables the backend's canvas shading
// itself, as core does before an ItemRenderDrawing, so DrawShader takes the
// program's color rather than drawing transparent black on macOS, Windows and
// Linux (#3376, #3447).
func TestWindowlessShaderDraw(t *testing.T) {
	requireWindowlessHost(t)
	solid, err := core.CompileShader(canvastest.SolidShader)
	if err != nil {
		t.Fatal(err)
	}
	d := &core.Drawing{}
	d.DrawShader(solid.Paint(core.Uniforms{"Color": core.RGB(0x0000ff)}), 2, 2, 8, 8)
	img, err := Render(d, core.Size{Width: 12, Height: 12}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(12, 12); c.B < 200 || c.R > 60 || c.G > 60 || c.A < 200 {
		t.Errorf("shaded rectangle = %v, want blue", c)
	}
	if c := img.RGBAAt(1, 1); c != (color.RGBA{}) {
		t.Errorf("outside the rectangle = %v, want transparent", c)
	}

	// Sequential renders compile a second program and reuse the first one,
	// exercising per-render device lifecycle on Windows and worker reuse on
	// Linux (#3447).
	red, err := core.CompileShader(`//kage:unit pixels
package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(1, 0, 0, 1)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	dRed := &core.Drawing{}
	dRed.DrawShader(red.Paint(nil), 0, 0, 4, 4)
	redImg, err := Render(dRed, core.Size{Width: 4, Height: 4}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c := redImg.RGBAAt(2, 2); c != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("red shader pixel = %v, want {255 0 0 255}", c)
	}

	dGreen := &core.Drawing{}
	dGreen.DrawShader(solid.Paint(core.Uniforms{"Color": core.RGB(0x00ff00)}), 0, 0, 4, 4)
	greenImg, err := Render(dGreen, core.Size{Width: 4, Height: 4}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c := greenImg.RGBAAt(2, 2); c.G < 200 || c.R > 60 || c.B > 60 || c.A < 200 {
		t.Errorf("second solid shader render = %v, want green", c)
	}
}

// TestWindowlessShaderImage renders a shaded image op (SetShader + DrawImageIn)
// through nsgotest.Render, verifying texture upload and sampling without a
// window across macOS, Windows and Linux (#3447).
func TestWindowlessShaderImage(t *testing.T) {
	requireWindowlessHost(t)
	sdf, err := core.CompileShader(canvastest.SDFShader)
	if err != nil {
		t.Fatal(err)
	}
	disc := core.ImageSource{Pixels: canvastest.SDFDisc(), Size: core.Size{Width: 32, Height: 32}}
	d := &core.Drawing{}
	d.SetShader(sdf.Paint(core.Uniforms{"Color": core.RGB(0xff0000), "Outline": float32(0)}))
	d.DrawImageIn(disc, 0, 0, 32, 32)
	img, err := Render(d, core.Size{Width: 32, Height: 32}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(16, 16); c.R < 200 || c.G > 60 || c.B > 60 || c.A < 200 {
		t.Errorf("shaded disc center = %v, want red", c)
	}
	if c := img.RGBAAt(1, 1); c.A != 0 {
		t.Errorf("shaded disc corner = %v, want transparent", c)
	}
}

// TestWindowlessSubImages draws a buffer whose rows are longer than the picture is wide: Render packs it as the core does (#5648).
func TestWindowlessSubImages(t *testing.T) {
	requireWindowlessHost(t)
	whole := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := range 5 {
		for x := range 5 {
			whole.SetRGBA(x, y, color.RGBA{R: uint8(50 * x), G: uint8(50 * y), B: 255, A: 255})
		}
	}
	part := whole.SubImage(image.Rect(1, 1, 4, 5)).(*image.RGBA)
	src := core.ImageSource{Pixels: part}
	copyShader := core.MustCompileShader(`//kage:unit pixels
package main

func Fragment(dst vec4, pos vec2) vec4 { return image0At(pos) }
`)
	for name, draw := range map[string]func(*core.Drawing){
		"image":        func(d *core.Drawing) { d.DrawImage(src, 0, 0) },
		"shader image": func(d *core.Drawing) { d.DrawShader(copyShader.Paint(nil, src), 0, 0, 3, 4) },
	} {
		t.Run(name, func(t *testing.T) {
			d := &core.Drawing{}
			draw(d)
			img, err := Render(d, core.Size{Width: 3, Height: 4}, 1)
			if err != nil {
				t.Fatal(err)
			}
			for y := range 4 {
				for x := range 3 {
					if got, want := img.RGBAAt(x, y), part.RGBAAt(x+1, y+1); got != want {
						t.Errorf("pixel %d,%d = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

func TestWindowlessShaderSparseImages(t *testing.T) {
	requireWindowlessHost(t)
	prog := core.MustCompileShader(canvastest.SparseShader)
	images := canvastest.SparseImages()
	size := core.Size{Width: 4, Height: 4}
	d := &core.Drawing{}
	d.DrawShader(prog.Paint(nil, images...), 0, 0, 4, 4)
	img, err := Render(d, size, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(2, 2); got != (color.RGBA{G: 255, A: 255}) {
		t.Errorf("sparse shader pixel = %v, want green", got)
	}

	// Only the empty slot is optional. A failed load after it must reach Render.
	images[2] = core.ImageSource{URI: filepath.Join(t.TempDir(), "missing.png")}
	d = &core.Drawing{}
	d.DrawShader(prog.Paint(nil, images...), 0, 0, 4, 4)
	if _, err := Render(d, size, 1); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing shader image: got %v, want a file-not-found error", err)
	}
}

// TestWindowlessConcurrentShaderRenders exercises concurrent nsgotest.Render
// calls with DrawShader so per-device Windows state, Linux's headless EGL
// worker and macOS pipeline compilation stay race-free (#3447).
func TestWindowlessConcurrentShaderRenders(t *testing.T) {
	requireWindowlessHost(t)
	solid, err := core.CompileShader(canvastest.SolidShader)
	if err != nil {
		t.Fatal(err)
	}
	colors := []struct {
		hex  uint32
		want color.RGBA
	}{
		{0xff0000, color.RGBA{R: 255, A: 255}},
		{0x00ff00, color.RGBA{G: 255, A: 255}},
		{0x0000ff, color.RGBA{B: 255, A: 255}},
		{0xffff00, color.RGBA{R: 255, G: 255, A: 255}},
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(colors)*3)
	for i, tc := range colors {
		wg.Go(func() {
			d := &core.Drawing{}
			d.DrawShader(solid.Paint(core.Uniforms{"Color": core.RGB(tc.hex)}), 0, 0, 8, 8)
			for round := range 3 {
				img, err := Render(d, core.Size{Width: 8, Height: 8}, 1)
				if err != nil {
					errs <- fmt.Errorf("worker %d round %d: %w", i, round, err)
					return
				}
				if got := img.RGBAAt(4, 4); got != tc.want {
					errs <- fmt.Errorf("worker %d round %d: pixel = %v, want %v", i, round, got, tc.want)
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
