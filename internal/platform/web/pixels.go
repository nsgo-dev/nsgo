//go:build js && wasm

package web

import (
	goimage "image"
	"slices"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// pixelCanvas keeps the backing canvas and upload buffers across versions of
// an image. A canvas drawing uses the same upload path for its cached frames.
type pixelCanvas struct {
	el, ctx, data js.Value
	straight      []byte
	frame         *goimage.RGBA
	tint          driver.Color
	colorSpace    driver.ImageColorSpace
}

func newPixelCanvas(el js.Value) *pixelCanvas {
	return newPixelCanvasInSpace(el, driver.ImageColorSpaceSRGB)
}

func newPixelCanvasInSpace(el js.Value, cs driver.ImageColorSpace) *pixelCanvas {
	return &pixelCanvas{el: el, ctx: pixelContext2D(el, cs), colorSpace: cs}
}

// pixelContext2D avoids importing internal/platform/canvas2d from pixels.go so
// apps without Canvas do not link canvas2d into their WebAssembly bundle.
func pixelContext2D(el js.Value, cs driver.ImageColorSpace) (ctx js.Value) {
	if cs == driver.ImageColorSpaceDisplayP3 {
		func() {
			defer func() {
				if recover() != nil {
					ctx = js.Undefined()
				}
			}()
			ctx = el.Call("getContext", "2d", map[string]any{"colorSpace": "display-p3"})
		}()
		if ctx.Truthy() {
			return ctx
		}
	}
	return el.Call("getContext", "2d")
}

// put writes the core's dense, premultiplied copy as straight ImageData.
func (c *pixelCanvas) put(p *goimage.RGBA, tint driver.Color) {
	if c.frame == p && c.tint == tint {
		return
	}
	w, h := p.Rect.Dx(), p.Rect.Dy()
	if c.frame == nil || c.frame.Rect.Size() != p.Rect.Size() {
		c.el.Set("width", w)
		c.el.Set("height", h)
		if w > 0 && h > 0 {
			if c.colorSpace == driver.ImageColorSpaceDisplayP3 {
				func() {
					defer func() { _ = recover() }()
					c.data = c.ctx.Call("createImageData", w, h, map[string]any{"colorSpace": "display-p3"})
				}()
			}
			if !c.data.Truthy() || c.data.Get("width").Int() != w || c.data.Get("height").Int() != h {
				c.data = c.ctx.Call("createImageData", w, h)
			}
			c.straight = make([]byte, w*h*4)
		}
	}
	c.frame, c.tint = p, tint
	if w <= 0 || h <= 0 {
		return
	}
	straight := c.straight
	if tint == 0 {
		copy(straight, p.Pix)
		for i := 0; i < len(straight); i += 4 {
			a := uint32(straight[i+3])
			if a == 0 || a == 255 {
				continue
			}
			for channel := range 3 {
				straight[i+channel] = byte(min(uint32(straight[i+channel])*255/a, 255))
			}
		}
	} else {
		r, g, b, a := byte(tint>>24), byte(tint>>16), byte(tint>>8), uint16(byte(tint))
		for i := 0; i < len(straight); i += 4 {
			straight[i], straight[i+1], straight[i+2] = r, g, b
			straight[i+3] = byte((uint16(p.Pix[i+3])*a + 127) / 255)
		}
	}
	js.CopyBytesToJS(c.data.Get("data"), straight)
	c.ctx.Call("putImageData", c.data, 0, 0)
}

// maxCanvasFrames and maxCanvasFramePixels bound the canvases a surface keeps of the pixels its canvases draw, but for those the last two passes of drawing drew, by count and by their pixels together (8 Mi, four 1920x1080 frames): a stream's older versions are never drawn again. The bounds do not cap what the last two passes drew, so a surface whose canvases draw more than they hold in a pass keeps two passes of its copies.
const (
	maxCanvasFrames      = 8
	maxCanvasFramePixels = 1 << 23
)

func pixelCount(p *goimage.RGBA) int { return p.Rect.Dx() * p.Rect.Dy() }

type canvasFrame struct {
	pixels     *goimage.RGBA
	colorSpace driver.ImageColorSpace
	image      *canvasImage
	// used is canvasFrameUse as it was last drawn.
	used uint64
}

// canvasFrame returns src's pixels in a canvas of their own, made at once. The surface keeps those the last two passes drew, and of older ones the latest few, by the core's copy, the most recently drawn last: a canvas that draws again at the same versions makes none anew however many it draws, and the rest go, as each version is a copy of its own.
func (s *surface) canvasFrame(src driver.ImageSource) *canvasImage {
	s.useCanvasFrame()
	for i, f := range s.canvasFrames {
		if f.pixels == src.Pixels && f.colorSpace == src.ColorSpace {
			f.used = s.canvasFrameUse
			copy(s.canvasFrames[i:], s.canvasFrames[i+1:])
			s.canvasFrames[len(s.canvasFrames)-1] = f
			return f.image
		}
	}
	el := s.doc.Call("createElement", "canvas")
	newPixelCanvasInSpace(el, src.ColorSpace).put(src.Pixels, 0)
	im := &canvasImage{img: el, density: 1, loaded: true}
	s.trimCanvasFrames(1, pixelCount(src.Pixels))
	s.canvasFramePixels += pixelCount(src.Pixels)
	s.canvasFrames = append(s.canvasFrames, canvasFrame{src.Pixels, src.ColorSpace, im, s.canvasFrameUse})
	return im
}

// useCanvasFrame counts a draw of a canvas frame and, the first time in a pass, has the pass end once the work under way returns to the browser, which draws everything the pass drew.
func (s *surface) useCanvasFrame() {
	s.canvasFrameUse++
	if s.canvasFramePassPosted {
		return
	}
	s.canvasFramePassPosted = true
	var end js.Func
	end = js.FuncOf(func(js.Value, []js.Value) any {
		end.Release()
		s.endCanvasFramePass()
		return nil
	})
	js.Global().Call("queueMicrotask", end)
}

// endCanvasFramePass ends the pass of drawing that drew the frames so far: those the pass before it drew may be released from now on.
func (s *surface) endCanvasFramePass() {
	s.canvasFramePassPosted = false
	s.canvasFrameLastPass, s.canvasFramePass = s.canvasFramePass, s.canvasFrameUse
	s.trimCanvasFrames(0, 0)
}

// trimCanvasFrames releases the least recently drawn frames until frames more of pixels more fit the bounds, keeping those the last two passes drew: releasing one would make it again at the next pass, every pass, for canvases that draw more than the bounds hold (#2743).
func (s *surface) trimCanvasFrames(frames, pixels int) {
	for len(s.canvasFrames) > 0 && s.canvasFrames[0].used <= s.canvasFrameLastPass &&
		(len(s.canvasFrames)+frames > maxCanvasFrames || s.canvasFramePixels+pixels > maxCanvasFramePixels) {
		s.canvasFramePixels -= pixelCount(s.canvasFrames[0].pixels)
		releaseTints(s.canvasFrames[0].image.img)
		s.canvasFrames = slices.Delete(s.canvasFrames, 0, 1)
	}
}

// pixelsURL returns a data URL of a PNG of p's pixels, which the browser encodes.
func pixelsURL(p *goimage.RGBA) string {
	el := js.Global().Get("document").Call("createElement", "canvas")
	newPixelCanvas(el).put(p, 0)
	return el.Call("toDataURL", "image/png").String()
}
