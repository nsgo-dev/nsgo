//go:build android && nsgotest

package android

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// A local file's image view and canvas image reach Java as the file's path, which it decodes itself: the view reports the file's pixels, the canvas draws them, and their bytes never enter imageload's cache.
func TestImageFileDecodesInJava(t *testing.T) {
	const w, h = 37, 23
	blue := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			blue.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, blue); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "blue.png")
	if err := os.WriteFile(path, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	src := core.ImageSource{URI: "file://" + path}
	imageload.Trim()
	var loaded atomic.Pointer[core.Size]
	var failed atomic.Pointer[string]
	window, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.Image{Source: src, Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)},
				OnLoad:  func(px core.Size) { loaded.Store(&px) },
				OnError: func(err error) { message := err.Error(); failed.Store(&message) }},
			core.Canvas{Style: core.Style{FlexGrow: 1}, Draw: func(d *core.Drawing, size core.Size) {
				d.DrawImageIn(src, 0, 0, float32(size.Width), float32(size.Height))
			}},
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := window.(*testSurface)
	s.Sync()
	if !s.s.imageFileCap.Load() {
		t.Fatal("the runtime does not advertise capImageFile")
	}
	for deadline := time.Now().Add(5 * time.Second); loaded.Load() == nil; time.Sleep(10 * time.Millisecond) {
		if m := failed.Load(); m != nil {
			t.Fatalf("OnError: %s", *m)
		}
		if time.Now().After(deadline) {
			t.Fatal("the image view did not load")
		}
	}
	if got := *loaded.Load(); got.Width != w || got.Height != h {
		t.Fatalf("OnLoad = %v, want %dx%d", got, w, h)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		data, err := s.Screenshot()
		if err != nil {
			t.Fatal(err)
		}
		shot, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		b := shot.Bounds()
		c := color.NRGBAModel.Convert(shot.At(b.Dx()/2, b.Dy()*3/4)).(color.NRGBA)
		if c.R == 0 && c.G == 0 && c.B == 255 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("canvas pixel %v, want the file's blue", c)
		}
	}
	if n := imageload.CacheSize(); n != 0 {
		t.Fatalf("imageload cached %d bytes of a file Java decodes", n)
	}
}
