//go:build darwin

package apple

import (
	"math"

	"github.com/ebitengine/purego/objc"
)

// Picture is what a shader effect or transition reads of views: a layer
// tree drawn with renderInContext: into a bitmap it keeps, made again
// only when its size changes, and the Metal texture the bitmap goes into.
// renderInContext: draws no Metal layer, video, web page, backdrop blur or
// glass.
type Picture struct {
	ctx  uintptr
	tex  objc.ID
	w, h int // pixels
}

// Take draws layer's tree into the picture: the rectangle of w by h
// points from (x, y) in layer's coordinates, at scale pixels a point,
// hiding hide's layer (0 for none) and lifting layer's mask while it
// draws. It reports whether it drew.
func (p *Picture) Take(layer objc.ID, x, y, w, h, scale float64, hide objc.ID) bool {
	if hide != 0 {
		var list [1]objc.ID
		list[0] = hide
		return p.TakeMany(layer, x, y, w, h, scale, list[:])
	}
	return p.TakeMany(layer, x, y, w, h, scale, nil)
}

// TakeMany draws layer's tree into the picture's bitmap and Metal texture,
// temporarily hiding every non-zero layer in hide (and restoring each to its
// previous hidden state) and lifting layer's mask while drawing.
func (p *Picture) TakeMany(layer objc.ID, x, y, w, h, scale float64, hide []objc.ID) bool {
	if !p.renderBitmap(layer, x, y, w, h, scale, hide, true) {
		return false
	}
	p.tex.Send(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: uint(p.w), H: uint(p.h), D: 1}, uint(0),
		cgBitmapContextGetData(p.ctx), uint(p.w*4))
	return true
}

// TakeBitmapMany renders layer's tree into p's bitmap context (without
// allocating or uploading a Metal texture on p) so nearby backdrop readers
// can each upload their own cropped sub-rectangle with UploadSubRect.
func (p *Picture) TakeBitmapMany(layer objc.ID, x, y, w, h, scale float64, hide []objc.ID) bool {
	return p.renderBitmap(layer, x, y, w, h, scale, hide, false)
}

func (p *Picture) renderBitmap(layer objc.ID, x, y, w, h, scale float64, hide []objc.ID, needTex bool) bool {
	pw, ph := int(math.Ceil(w*scale)), int(math.Ceil(h*scale))
	if pw <= 0 || ph <= 0 || layer == 0 {
		return false
	}
	var dev objc.ID
	if needTex {
		dev, _ = retainMetalDevice()
		if dev == 0 {
			return false
		}
		defer dev.Send(selRelease)
	}
	pw, ph = min(pw, maxPictureSide), min(ph, maxPictureSide)
	if pw != p.w || ph != p.h || p.ctx == 0 || (needTex && p.tex == 0) {
		p.Release()
		bitmapsLoaded.Do(loadBitmaps)
		const premultipliedFirst, byteOrder32Little = 2, 2 << 12
		p.ctx = cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, uintptr(pw*4), srgb, premultipliedFirst|byteOrder32Little)
		if p.ctx == 0 {
			return false
		}
		if needTex {
			desc := objc.ID(Class("MTLTextureDescriptor")).Send(
				sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(pw), uint(ph), false)
			p.tex = dev.Send(sel("newTextureWithDescriptor:"), desc)
		}
		p.w, p.h = pw, ph
	}
	ctx := p.ctx
	cgContextClearRect(ctx, Rect(0, 0, float64(pw), float64(ph)))
	cgContextSaveGState(ctx)
	// Layers draw with y down from the top, as the bitmap's rows go.
	cgContextTranslateCTM(ctx, 0, float64(ph))
	cgContextScaleCTM(ctx, scale, -scale)
	cgContextTranslateCTM(ctx, -x, -y)
	mask := layer.Send(sel("mask"))
	var hid []objc.ID
	WithoutAnimation(func() {
		if mask != 0 {
			mask.Send(sel("retain"))
			layer.Send(sel("setMask:"), objc.ID(0))
		}
		for _, h := range hide {
			if h != 0 && !objc.Send[bool](h, selIsHidden) {
				h.Send(sel("setHidden:"), true)
				hid = append(hid, h)
			}
		}
		layer.Send(sel("renderInContext:"), ctx)
		for _, h := range hid {
			h.Send(sel("setHidden:"), false)
		}
		if mask != 0 {
			layer.Send(sel("setMask:"), mask)
			mask.Send(selRelease)
		}
	})
	cgContextRestoreGState(ctx)
	return true
}

// UploadSubRect uploads the (ox, oy, pw, ph) pixel sub-rectangle from src's
// shared bitmap directly into p's Metal texture without allocating a separate
// bitmap for p.
func (p *Picture) UploadSubRect(src *Picture, ox, oy, pw, ph int) bool {
	if src == nil || src.ctx == 0 || ox < 0 || oy < 0 || pw <= 0 || ph <= 0 || ox+pw > src.w || oy+ph > src.h {
		return false
	}
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return false
	}
	defer dev.Send(selRelease)
	if p.tex == 0 || p.w != pw || p.h != ph {
		p.Release()
		desc := objc.ID(Class("MTLTextureDescriptor")).Send(
			sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(pw), uint(ph), false)
		p.tex = dev.Send(sel("newTextureWithDescriptor:"), desc)
		if p.tex == 0 {
			return false
		}
		p.w, p.h = pw, ph
	}
	base := cgBitmapContextGetData(src.ctx)
	if base == 0 {
		return false
	}
	stride := uintptr(src.w * 4)
	offset := uintptr(oy)*stride + uintptr(ox*4)
	p.tex.Send(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: uint(pw), H: uint(ph), D: 1}, uint(0),
		base+offset, uint(stride))
	return true
}

// maxPictureSide bounds a picture's side in pixels, as NSH's frames are.
const maxPictureSide = 4096

// Texture returns the picture's texture and its size in pixels, 0 before
// it was taken.
func (p *Picture) Texture() (objc.ID, int, int) { return p.tex, p.w, p.h }

// Release lets the picture's bitmap and texture go.
func (p *Picture) Release() {
	if p.ctx != 0 {
		Release(p.ctx)
		p.ctx = 0
	}
	if p.tex != 0 {
		p.tex.Send(selRelease)
		p.tex = 0
	}
	p.w, p.h = 0, 0
}
