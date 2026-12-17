//go:build js && wasm

package web

import (
	"bytes"
	goimage "image"
	"image/color"
	"image/draw"
	"image/gif"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebPixelImageUpdatesInPlace(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	s := &surface{doc: doc, animator: driver.NewAnimator(nil)}
	v := s.create(1, driver.KindImage)
	v.size = driver.Size{Width: 960, Height: 540}
	doc.Get("body").Call("appendChild", v.el)
	t.Cleanup(func() {
		v.image.release()
		v.listeners.release()
		v.el.Call("remove")
	})
	source := &v.image.source
	c := driver.ImageConfig{ResizeMode: driver.Contain}

	tick := make(chan struct{}, 1)
	onFrame := js.FuncOf(func(js.Value, []js.Value) any {
		tick <- struct{}{}
		return nil
	})
	defer onFrame.Release()
	var canvas js.Value
	for version := range 120 {
		js.Global().Call("requestAnimationFrame", onFrame)
		<-tick
		rgba := color.RGBA{R: 255, A: 255}
		if version%2 != 0 {
			rgba = color.RGBA{G: 255, A: 255}
		}
		frame := goimage.NewRGBA(goimage.Rect(0, 0, 960, 540))
		draw.Draw(frame, frame.Bounds(), goimage.NewUniform(rgba), goimage.Point{}, draw.Src)
		c.Source = driver.ImageSource{Pixels: frame, Version: uint64(version)}
		s.setImage(v, &c)
		el := source.layer.Call("querySelector", "canvas")
		if !el.Truthy() {
			t.Fatalf("version %d has no canvas", version)
		}
		if version == 0 {
			canvas = el
		}
		if !el.Equal(canvas) || source.img.Call("hasAttribute", "src").Bool() {
			t.Fatalf("version %d replaced its canvas or started an image load", version)
		}
		if got := rgbaAt(canvas, 480, 270); got != rgba {
			t.Fatalf("version %d painted %v, want %v", version, got, rgba)
		}
	}

	p := goimage.NewRGBA(goimage.Rect(0, 0, 20, 10))
	p.SetRGBA(4, 3, color.RGBA{R: 128, A: 128})
	c.Source = driver.ImageSource{Pixels: p}
	c.ResizeMode = driver.Center
	c.BlurRadius = 2
	s.setImage(v, &c)
	if source.bitmap.el.Get("width").Int() != 20 || source.bitmap.el.Get("height").Int() != 10 ||
		canvas.Get("style").Get("left").String() != "470px" || canvas.Get("style").Get("top").String() != "265px" ||
		source.layer.Get("style").Get("filter").String() != "blur(2px)" {
		t.Fatal("resized canvas did not keep the image's fit or blur")
	}
	if got, want := rgbaAt(canvas, 4, 3), (color.RGBA{R: 255, A: 128}); got != want {
		t.Fatalf("translucent pixel = %v, want %v", got, want)
	}
	v.image.tint = driver.RGBA(0x0000ff, .5)
	v.image.draw(v.size)
	if got, want := rgbaAt(canvas, 4, 3), (color.RGBA{B: 255, A: 64}); got != want {
		t.Fatalf("tinted pixel = %v, want %v", got, want)
	}
	drawing := s.canvasFrame(c.Source)
	if got, want := rgbaAt(drawing.img, 4, 3), (color.RGBA{R: 255, A: 128}); got != want {
		t.Fatalf("canvas drawing pixel = %v, want %v", got, want)
	}
	if s.canvasFrame(c.Source) != drawing {
		t.Fatal("redrawing a canvas at the same version created a second bitmap")
	}
	p2 := goimage.NewRGBA(goimage.Rect(0, 0, 4, 4))
	drawing2 := s.canvasFrame(driver.ImageSource{Pixels: p2})
	if allocs := testing.AllocsPerRun(100, func() {
		if s.canvasFrame(c.Source) != drawing || s.canvasFrame(driver.ImageSource{Pixels: p2}) != drawing2 {
			t.Fatal("canvasFrame hit returned unexpected bitmap")
		}
	}); allocs != 0 {
		t.Fatalf("canvasFrame cache hits allocated %.2f times per run, want 0", allocs)
	}
	if len(s.canvasFrames) != 2 || s.canvasFrames[0].pixels != p || s.canvasFrames[1].pixels != p2 {
		t.Fatal("canvasFrame cache hit changed least-recently-drawn order")
	}

	c.Source = driver.ImageSource{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"/>`)}
	s.setImage(v, &c)
	if source.bitmap != nil || canvas.Get("isConnected").Bool() || !source.img.Call("hasAttribute", "src").Bool() {
		t.Fatal("an encoded source did not replace the canvas with an image load")
	}
	c.Source = driver.ImageSource{Pixels: p}
	s.setImage(v, &c)
	if source.bitmap == nil || !source.loaded || source.img.Call("hasAttribute", "src").Bool() {
		t.Fatal("switching back to pixels did not cancel the image load")
	}
}

func rgbaAt(canvas js.Value, x, y int) color.RGBA {
	data := canvas.Call("getContext", "2d").Call("getImageData", x, y, 1, 1).Get("data")
	return color.RGBA{R: byte(data.Index(0).Int()), G: byte(data.Index(1).Int()), B: byte(data.Index(2).Int()), A: byte(data.Index(3).Int())}
}

func TestWebImageStillFreezesAnimatedGIF(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	pal := color.Palette{color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}}
	g := &gif.GIF{}
	for i := range 2 {
		m := goimage.NewPaletted(goimage.Rect(0, 0, 8, 8), pal)
		for j := range m.Pix {
			m.Pix[j] = byte(i)
		}
		g.Image = append(g.Image, m)
		g.Delay = append(g.Delay, 2)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}

	s := &surface{doc: doc, animator: driver.NewAnimator(nil)}
	v := s.create(1, driver.KindImage)
	v.size = driver.Size{Width: 32, Height: 32}
	doc.Get("body").Call("appendChild", v.el)
	t.Cleanup(func() {
		v.image.release()
		v.listeners.release()
		v.el.Call("remove")
	})

	loaded := make(chan struct{}, 2)
	v.listeners.on(v.image.source.img, "load", func(js.Value) {
		select {
		case loaded <- struct{}{}:
		default:
		}
	})

	src := driver.ImageSource{Data: buf.Bytes()}
	s.setImage(v, &driver.ImageConfig{Source: src, ResizeMode: driver.Contain, Still: true})
	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for still GIF load")
	}
	source := &v.image.source
	if !source.stillFrame.Truthy() || !source.stillCanvas.Truthy() {
		t.Fatal("Still: true did not freeze animated GIF into a still canvas")
	}
	if source.img.Call("hasAttribute", "src").Bool() {
		t.Fatal("Still: true left hidden <img> src active after capturing frame 0")
	}
	if bg := source.layer.Get("style").Get("backgroundImage").String(); bg != "none" {
		t.Fatalf("Still: true background-image = %q, want none", bg)
	}
	if got, want := rgbaAt(source.stillCanvas, 4, 4), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("still canvas pixel = %v, want frame 0 red %v", got, want)
	}

	// Toggling Still to false drops the still canvas and restores live CSS background rendering.
	s.setImage(v, &driver.ImageConfig{Source: src, ResizeMode: driver.Contain, Still: false})
	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for animated GIF reload")
	}
	if source.stillFrame.Truthy() || source.stillCanvas.Truthy() {
		t.Fatal("Still: false kept still canvas after toggling")
	}
	if bg := source.layer.Get("style").Get("backgroundImage").String(); bg == "" || bg == "none" {
		t.Fatalf("Still: false background-image = %q, want url(...)", bg)
	}
}

// Passes that draw more copies of pixels than the bounds hold keep them all, making none anew, as Apple's canvases do (#2743); older copies go down to the bounds.
func TestWebCanvasFramesKeepTwoPasses(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	s := &surface{doc: doc, animator: driver.NewAnimator(nil)}
	// endPass returns to the browser, which ends the pass in the microtask queued before this one.
	returned := make(chan struct{}, 1)
	onReturn := js.FuncOf(func(js.Value, []js.Value) any {
		returned <- struct{}{}
		return nil
	})
	defer onReturn.Release()
	endPass := func() {
		t.Helper()
		js.Global().Call("queueMicrotask", onReturn)
		<-returned
		if s.canvasFramePassPosted {
			t.Fatal("the pass did not end on returning to the browser")
		}
	}
	draw := func(p *goimage.RGBA) *canvasImage {
		return s.canvasFrame(driver.ImageSource{Pixels: p})
	}
	// A stream, a new copy each pass, keeps a few.
	for range maxCanvasFrames + 2 {
		draw(goimage.NewRGBA(goimage.Rect(0, 0, 1, 1)))
		endPass()
	}
	if len(s.canvasFrames) != maxCanvasFrames {
		t.Fatalf("kept %d frames, want %d", len(s.canvasFrames), maxCanvasFrames)
	}
	frames := make([]*goimage.RGBA, 3*maxCanvasFrames)
	images := make([]*canvasImage, len(frames))
	for i := range frames {
		frames[i] = goimage.NewRGBA(goimage.Rect(0, 0, 2, 2))
	}
	for pass := range 3 {
		for i, p := range frames {
			im := draw(p)
			if pass == 0 {
				images[i] = im
			} else if im != images[i] {
				t.Fatalf("pass %d made copy %d anew", pass, i)
			}
		}
		endPass()
	}
	// A pass that draws them no more lets them go, down to the bounds.
	draw(goimage.NewRGBA(goimage.Rect(0, 0, 1, 1)))
	endPass()
	if len(s.canvasFrames) != maxCanvasFrames {
		t.Fatalf("kept %d frames after they were drawn no more, want %d", len(s.canvasFrames), maxCanvasFrames)
	}
	// Frames over half the pixel budget each keep the last pass's while a pass draws, and only the latest once it ends.
	for range 3 {
		draw(goimage.NewRGBA(goimage.Rect(0, 0, 2048, 2049)))
		endPass()
	}
	draw(goimage.NewRGBA(goimage.Rect(0, 0, 2048, 2049)))
	if len(s.canvasFrames) != 2 || s.canvasFramePixels != 2*2048*2049 {
		t.Fatalf("kept %d frames of %d pixels, want those of the last two passes", len(s.canvasFrames), s.canvasFramePixels)
	}
	endPass()
	if len(s.canvasFrames) != 1 || s.canvasFramePixels != 2048*2049 {
		t.Fatalf("kept %d frames of %d pixels, want the latest alone", len(s.canvasFrames), s.canvasFramePixels)
	}
}
