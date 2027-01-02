//go:build linux && !android

package linux

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestShaderEffectCaptureWithAnimatedUniforms verifies that both surfacePixels
// (the test screenshot paint path) and Scope.Capture capture non-blank shader
// effect pixels reliably while an effect animates on every display frame (#5747).
func TestShaderEffectCaptureWithAnimatedUniforms(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	prog := core.MustCompileWGSL(`
fn shade(uv: vec2f) -> vec4f {
	let c = sample_content(uv);
	let t = 0.0 * nsh.time;
	return vec4f(c.b + t, c.g, c.r, c.a);
}
`)
	title := "nsgo-native-" + t.Name()
	var scope *core.Scope
	var fxRef core.Ref
	app := func(cx *core.Scope) core.Node {
		scope = cx
		cx.SetTitle(title)
		return core.View{
			Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(100), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.ShaderEffect{
					Ref:     &fxRef,
					Program: prog,
					Style:   core.Style{Width: driver.Pt(100), Height: driver.Pt(100)},
					Children: []core.Node{
						core.View{Style: core.Style{Width: driver.Pt(100), Height: driver.Pt(100), Background: driver.RGB(0xff0000)}},
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 200, Height: 100})
	waitForTitle(t, w, title)

	for i := range 5 {
		p := w.surfacePixels(t)
		if !p.drawn {
			t.Fatalf("surfacePixels[%d]: surface had no rendered frame", i)
		}
		fxPx := p.at(50, 50) // BGRA
		bgPx := p.at(150, 50)
		if fxPx[0] < 240 || fxPx[2] > 20 || fxPx[3] < 240 {
			t.Fatalf("surfacePixels[%d]: effect BGRA = %v, want opaque blue", i, fxPx)
		}
		if bgPx[0] < 240 || bgPx[1] < 240 || bgPx[2] < 240 || bgPx[3] < 240 {
			t.Fatalf("surfacePixels[%d]: background BGRA = %v, want opaque white", i, bgPx)
		}
		time.Sleep(11 * time.Millisecond)
	}

	capture := func(ref *core.Ref) color.RGBA {
		t.Helper()
		type reply struct {
			data []byte
			err  error
		}
		ch := make(chan reply, 1)
		scope.Post(func() {
			scope.Capture(ref, func(data []byte, err error) {
				ch <- reply{data, err}
			})
		})
		select {
		case got := <-ch:
			if got.err != nil {
				t.Fatalf("Scope.Capture: %v", got.err)
			}
			img, err := png.Decode(bytes.NewReader(got.data))
			if err != nil {
				t.Fatalf("png.Decode: %v", err)
			}
			b := img.Bounds()
			x := b.Min.X + b.Dx()/4
			if ref != nil {
				x = b.Min.X + b.Dx()/2
			}
			return color.RGBAModel.Convert(img.At(x, b.Min.Y+b.Dy()/2)).(color.RGBA)
		case <-time.After(10 * time.Second):
			t.Fatal("Scope.Capture timed out")
			return color.RGBA{}
		}
	}

	for i := range 8 {
		c := capture(nil)
		if c.B < 240 || c.R > 20 || c.A < 240 {
			t.Fatalf("Scope.Capture(nil)[%d]: pixel = %v, want opaque blue", i, c)
		}
		sub := capture(&fxRef)
		if sub.B < 240 || sub.R > 20 || sub.A < 240 {
			t.Fatalf("Scope.Capture(&fxRef)[%d]: pixel = %v, want opaque blue", i, sub)
		}
		time.Sleep(11 * time.Millisecond)
	}
}

// TestShaderEffectCaptureWaitsForInitialAndUpdatedPicture verifies that an
// immediate capture after mounting or updating a static ShaderEffect waits for
// the asynchronous picture capture and GL draw, and that the static effect
// does not keep drawing frames once settled.
func TestShaderEffectCaptureWaitsForInitialAndUpdatedPicture(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	prog := core.MustCompileWGSL(`
fn shade(uv: vec2f) -> vec4f {
	let c = sample_content(uv);
	return vec4f(c.bgr, c.a);
}
`)
	title := "nsgo-native-" + t.Name()
	var scope *core.Scope
	var bg *core.Signal[driver.Color]
	app := func(cx *core.Scope) core.Node {
		scope = cx
		bg = core.NewSignal(cx, driver.RGB(0xff0000))
		cx.SetTitle(title)
		return core.View{
			Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(100), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.ShaderEffect{
					Program: prog,
					Style:   core.Style{Width: driver.Pt(100), Height: driver.Pt(100)},
					Children: []core.Node{
						core.View{StyleFunc: func() core.Style {
							return core.Style{Width: driver.Pt(100), Height: driver.Pt(100), Background: bg.Get()}
						}},
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 200, Height: 100})
	waitForTitle(t, w, title)

	// Immediate surfacePixels after initial mount must already show swapped blue.
	p := w.surfacePixels(t)
	if px := p.at(50, 50); !p.drawn || px[0] < 240 || px[2] > 20 || px[3] < 240 {
		t.Fatalf("initial surfacePixels(50,50) BGRA = %v (drawn=%v), want opaque blue", px, p.drawn)
	}

	// Updating the child's background to green must appear in subsequent captures.
	scope.Post(func() { bg.Set(driver.RGB(0x00ff00)) })
	waitPixels(t, w, "updated green effect pixels", func(p pixels) bool {
		px := p.at(50, 50) // BGRA
		return px[1] > 240 && px[0] < 20 && px[2] < 20 && px[3] > 240
	})

	// Once settled, a static ShaderEffect must not keep scheduling GTK frames.
	var frameCounter func(uintptr) int64
	purego.RegisterLibFunc(&frameCounter, gtkLib, "gdk_frame_clock_get_frame_counter")
	frames := func() (n int64) {
		w.onLoop(t, func() { n = frameCounter(gtkWidgetGetFrameClock(w.surface)) })
		return n
	}
	time.Sleep(200 * time.Millisecond)
	before := frames()
	time.Sleep(500 * time.Millisecond)
	if n := frames() - before; n > 2 {
		t.Errorf("static ShaderEffect drew %d frames in 500ms with nothing changing", n)
	}
}

// TestShaderTransitionStartCapturesChildrenWithoutFXArea verifies that
// startTransition captures the pre-transition children into sample_from without
// the unshown GtkGLArea drawing opaque pixels over them.
func TestShaderTransitionStartCapturesChildrenWithoutFXArea(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	prog := core.MustCompileWGSL(`
fn shade(uv: vec2f) -> vec4f {
	let before = sample_from(uv);
	let after = sample_to(uv);
	return vec4f(before.r, after.b, 0.0, 1.0);
}
`)
	title := "nsgo-native-" + t.Name()
	var scope *core.Scope
	var changed *core.Signal[bool]
	app := func(cx *core.Scope) core.Node {
		scope = cx
		changed = core.NewSignal(cx, false)
		cx.SetTitle(title)
		return core.View{
			Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(100), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.ShaderTransition{
					Program:  prog,
					Duration: 5 * time.Second,
					Value:    func() any { return changed.Get() },
					Style:    core.Style{Width: driver.Pt(100), Height: driver.Pt(100)},
					Children: []core.Node{
						core.View{StyleFunc: func() core.Style {
							c := driver.RGB(0xff0000)
							if changed.Get() {
								c = driver.RGB(0x0000ff)
							}
							return core.Style{Width: driver.Pt(100), Height: driver.Pt(100), Background: c}
						}},
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 200, Height: 100})
	waitForTitle(t, w, title)
	waitPixels(t, w, "initial red child", func(p pixels) bool {
		px := p.at(50, 50) // BGRA
		return px[2] > 240 && px[1] < 20 && px[0] < 20
	})

	scope.Post(func() { changed.Set(true) })
	waitPixels(t, w, "yellow transition mixing red before and blue after", func(p pixels) bool {
		px := p.at(50, 50) // BGRA: yellow is B=0, G=255, R=255
		return px[2] > 240 && px[1] > 240 && px[0] < 20 && px[3] > 240
	})
}
