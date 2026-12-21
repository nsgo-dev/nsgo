//go:build linux && !android

package linux

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestCaptureWithoutShaderOrGPU runs in a fresh process where loadGL has never
// been called and checks that Scope.Capture (whole surface and a child view)
// and effect childrenNode snapshotting succeed without shaders or GPU views (#4156).
func TestCaptureWithoutShaderOrGPU(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_CAPTURE_PLAIN_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_CAPTURE_PLAIN_PROCESS="+t.Name())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		return
	}

	if glOK {
		t.Fatal("GL was already loaded before capture")
	}

	const winW, winH = 240, 180
	const boxX, boxY, boxW, boxH = 20, 20, 80, 60
	title := "nsgo-native-" + t.Name()
	var scope *core.Scope
	var boxRef core.Ref
	app := func(cx *core.Scope) core.Node {
		scope = cx
		cx.SetTitle(title + "|ready")
		return core.View{
			Style: core.Style{
				FlexGrow:   1,
				Padding:    driver.All(boxX),
				Background: driver.RGB(0xe03030),
			},
			Children: []core.Node{
				core.View{
					Ref: &boxRef,
					Style: core.Style{
						Width:      driver.Pt(boxW),
						Height:     driver.Pt(boxH),
						Background: driver.RGB(0x2060e0),
					},
				},
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: title, Width: winW, Height: winH})
	waitForTitle(t, w, title+"|ready")
	waitPixels(t, w, "red background and blue child", func(p pixels) bool {
		bg := p.at(160, 50) // BGRA
		box := p.at(60, 50) // BGRA
		return bg[2] > 200 && bg[1] < 70 && bg[0] < 70 &&
			box[0] > 200 && box[1] > 70 && box[1] < 120 && box[2] < 60
	})

	var surfW, surfH, scale int
	w.onLoop(t, func() {
		surfW = int(gtkWidgetGetWidth(w.surface))
		surfH = int(gtkWidgetGetHeight(w.surface))
		scale = int(max(ffi.GtkWidgetGetScaleFactor(w.surface), 1))
	})
	if surfW < boxX+boxW || surfH < boxY+boxH {
		t.Fatalf("surface size = %dx%d, too small for test box", surfW, surfH)
	}

	capture := func(ref *core.Ref) image.Image {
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
			return img
		case <-time.After(10 * time.Second):
			t.Fatal("Scope.Capture timed out")
			return nil
		}
	}

	at := func(img image.Image, logicalX, logicalY, logicalW, logicalH int) color.RGBA {
		b := img.Bounds()
		x := b.Min.X + logicalX*b.Dx()/logicalW
		y := b.Min.Y + logicalY*b.Dy()/logicalH
		return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
	}

	// Capture the whole surface.
	full := capture(nil)
	wantFull := image.Pt(surfW*scale, surfH*scale)
	if fs := full.Bounds().Size(); fs != wantFull {
		t.Fatalf("full capture size = %v, want %v", fs, wantFull)
	}
	if c := at(full, 160, 50, surfW, surfH); c.R < 200 || c.G > 70 || c.B > 70 || c.A < 240 {
		t.Errorf("full capture background pixel = %v, want red #e03030", c)
	}
	if c := at(full, 60, 50, surfW, surfH); c.R > 60 || c.G < 70 || c.G > 120 || c.B < 200 || c.A < 240 {
		t.Errorf("full capture child pixel = %v, want blue #2060e0", c)
	}

	// Capture the child view by ref.
	sub := capture(&boxRef)
	wantSub := image.Pt(boxW*scale, boxH*scale)
	if ss := sub.Bounds().Size(); ss != wantSub {
		t.Fatalf("subtree capture size = %v, want %v", ss, wantSub)
	}
	if c := at(sub, boxW/2, boxH/2, boxW, boxH); c.R > 60 || c.G < 70 || c.G > 120 || c.B < 200 || c.A < 240 {
		t.Errorf("subtree capture center pixel = %v, want blue #2060e0", c)
	}

	// childrenNode (used by startTransition before loadGL) also must not require GL.
	w.onLoop(t, func() {
		bindEffects()
		root := w.view(w.root)
		node, pw, ph := w.childrenNode(root, 0, 0)
		if node != 0 {
			gskRenderNodeUnref(node)
		}
		if pw != surfW*scale || ph != surfH*scale {
			t.Errorf("childrenNode size = %dx%d, want %dx%d", pw, ph, surfW*scale, surfH*scale)
		}
	})

	if glOK {
		t.Fatal("capture path unexpectedly initialized GL")
	}
}
