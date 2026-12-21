//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// Backdrop filters and blend modes read what lies behind a view out of
// the pass's target, as NSH's Windows backend does: the target is copied
// once the layers pushed so far are flattened into it, then a backdrop
// filter draws the copy through its effects under the view, clipped to
// the view's box, and a blend mode mixes the view, recorded into a
// command list, with the copy through Direct2D's blend effect. Inside a
// view drawn offscreen (filtered or turned out of its plane), whose
// target is a command list, there is no backdrop: the blend is normal and
// the backdrop unfiltered.

var iidD2D1Bitmap = parseGUID("a2296057-ea42-4099-983b-539fb6505426")

// backdropTarget reports the pixel size and alpha mode of the current bitmap render target, or false when none is known.
func (p *painter) backdropTarget() (width, height uint32, premultiplied, ok bool) {
	if p.targetWidth > 0 && p.targetHeight > 0 {
		return p.targetWidth, p.targetHeight, p.targetAlpha, true
	}
	sw := p.w.swap
	if sw == nil {
		return 0, 0, false, false
	}
	return sw.width, sw.height, sw.composed, true
}

// backdrop returns a copy of what the target holds, or nil when it holds
// no pixels to copy.
func (p *painter) backdrop() *comObject {
	return p.backdropRect(nil)
}

// backdropRect returns a copy of src (in target pixels) from what the target
// holds, or the whole target when src is nil; nil when it holds no pixels.
func (p *painter) backdropRect(src *rectU) *comObject {
	var target *comObject
	ffi.DCGetTarget(p.dc.ptr(), unsafe.Pointer(&target))
	if target == nil {
		return nil
	}
	defer target.release()
	bitmap := target.query(&iidD2D1Bitmap)
	if bitmap == nil {
		return nil
	}
	bitmap.release()
	w, h, premultiplied, ok := p.backdropTarget()
	if !ok {
		return nil
	}
	if src != nil {
		if src.right <= src.left || src.bottom <= src.top || src.right > w || src.bottom > h {
			return nil
		}
		w, h = src.right-src.left, src.bottom-src.top
	}
	// A copy takes the target's format, its alpha mode included.
	props := targetProperties(p.scale, premultiplied)
	props.options = 0
	var copied *comObject
	if failed(ffi.DCCreateBitmap(p.dc.ptr(), ffi.SizeU{Width: max(w, 1), Height: max(h, 1)}, nil, 0, unsafe.Pointer(&props), unsafe.Pointer(&copied))) {
		return nil
	}
	// The layers pushed so far hold what they drew until they pop.
	p.flatten(func() {
		ffi.RTFlush(p.dc.ptr(), 0, 0)
		if src != nil {
			r := *src
			ffi.BitmapCopyFromBitmap(copied.ptr(), 0, target.ptr(), unsafe.Pointer(&r))
		} else {
			ffi.BitmapCopyFromBitmap(copied.ptr(), 0, target.ptr(), nil)
		}
	})
	return copied
}

// copyBackdropInto copies what the current target holds behind the view into dst (a target bitmap) under toDst, mapping target DIPs into dst's DIPs, in one flatten pass. It reports false when the target holds no pixels to copy.
func (p *painter) copyBackdropInto(dst *comObject, toDst matrix) bool {
	var target *comObject
	ffi.DCGetTarget(p.dc.ptr(), unsafe.Pointer(&target))
	if target == nil {
		return false
	}
	defer target.release()
	bitmap := target.query(&iidD2D1Bitmap)
	if bitmap == nil {
		return false
	}
	bitmap.release()
	w, h, premultiplied, ok := p.backdropTarget()
	if !ok {
		return false
	}
	props := targetProperties(p.scale, premultiplied)
	props.options = 0
	var copied *comObject
	if failed(ffi.DCCreateBitmap(p.dc.ptr(), ffi.SizeU{Width: max(w, 1), Height: max(h, 1)}, nil, 0, unsafe.Pointer(&props), unsafe.Pointer(&copied))) {
		return false
	}
	defer copied.release()
	p.flatten(func() {
		ffi.RTFlush(p.dc.ptr(), 0, 0)
		ffi.BitmapCopyFromBitmap(copied.ptr(), 0, target.ptr(), nil)
		ffi.DCSetTarget(p.dc.ptr(), dst.ptr())
		m := p.m
		p.setTransform(identity)
		var clear colorF
		ffi.RTClear(p.dc.ptr(), unsafe.Pointer(&clear))
		p.setTransform(toDst)
		ffi.DCDrawImage(p.dc.ptr(), copied.ptr(), nil, nil, d2dInterpolationLinear, 0)
		ffi.DCSetTarget(p.dc.ptr(), target.ptr())
		p.setTransform(m)
	})
	return true
}

// drawBackdrop draws what is behind the view through its backdrop
// filters, clipped to box b; world places the view.
func (p *painter) drawBackdrop(e *driver.Effects, b *box, world matrix) {
	if len(e.BackdropFilters) == 0 {
		return
	}
	copied := p.backdrop()
	if copied == nil {
		return
	}
	defer copied.release()
	var objects []*comObject
	defer func() {
		for _, o := range objects {
			o.release()
		}
	}()
	image := copied
	chain := func(clsid *guid, set func(e *comObject)) {
		var e, out *comObject
		if failed(ffi.DCCreateEffect(p.dc.ptr(), unsafe.Pointer(clsid), unsafe.Pointer(&e))) {
			return
		}
		objects = append(objects, e)
		set(e)
		ffi.EffectSetInput(e.ptr(), 0, image.ptr(), 1)
		ffi.EffectGetOutput(e.ptr(), unsafe.Pointer(&out))
		if out != nil {
			objects = append(objects, out)
			image = out
		}
	}
	m, color, blur, _ := driver.SplitFilters(e.BackdropFilters)
	if blur > 0 {
		sigma := float32(blur)
		chain(&clsidGaussianBlur, func(e *comObject) {
			ffi.EffectSetValue(e.ptr(), 0, d2dPropertyFloat, unsafe.Pointer(&sigma), 4)
			// The edges blur with what is beyond the window as clamped.
			border := uint32(1) // D2D1_BORDER_MODE_HARD
			ffi.EffectSetValue(e.ptr(), 2, d2dPropertyEnum, unsafe.Pointer(&border), 4)
		})
	}
	if color {
		var rows [20]float32
		for in := range 5 {
			for out := range 4 {
				rows[in*4+out] = m[out*5+in]
			}
		}
		chain(&clsidColorMatrix, func(e *comObject) {
			ffi.EffectSetValue(e.ptr(), 0, d2dPropertyMatrix5x4, unsafe.Pointer(&rows[0]), 80)
		})
	}
	p.setTransform(world)
	p.pushClipBox(b)
	p.setTransform(identity)
	ffi.DCDrawImage(p.dc.ptr(), image.ptr(), nil, nil, d2dInterpolationLinear, 0)
	p.pop()
	p.setTransform(world)
}

// drawBlended draws what record draws mixed with what is behind it by
// mode, within area of the view at world; false when the target holds no
// backdrop, for the caller to draw it as it is.
func (p *painter) drawBlended(mode driver.BlendMode, world matrix, area rectF, record func()) bool {
	copied := p.backdrop()
	if copied == nil {
		return false
	}
	defer copied.release()
	var list *comObject
	if failed(ffi.DCCreateCommandList(p.dc.ptr(), unsafe.Pointer(&list))) {
		return false
	}
	defer list.release()
	p.flatten(func() {
		var target *comObject
		ffi.DCGetTarget(p.dc.ptr(), unsafe.Pointer(&target))
		ffi.DCSetTarget(p.dc.ptr(), list.ptr())
		pushed, split, m, areas := p.pushed, p.split, p.m, p.areas
		p.pushed, p.split, p.areas = nil, nil, nil
		p.setTransform(world)
		record()
		for len(p.pushed) > 0 {
			p.pop()
		}
		p.pushed, p.split, p.areas = pushed, split, areas
		ffi.DCSetTarget(p.dc.ptr(), target.ptr())
		target.release()
		p.m = m
	})
	if failed(ffi.CommandListClose(list.ptr())) {
		return true
	}
	clsid, value := &clsidBlend, uint32(0)
	switch mode {
	case driver.BlendPlusLighter:
		clsid, value = &clsidComposite, compositeModes[driver.CompositeLighter]
	case driver.BlendPlusDarker:
		value = d2dBlendLinearBurn
	default:
		value = blendModes[mode-driver.BlendMultiply]
	}
	var e, out *comObject
	if failed(ffi.DCCreateEffect(p.dc.ptr(), unsafe.Pointer(clsid), unsafe.Pointer(&e))) {
		return true
	}
	defer e.release()
	ffi.EffectSetValue(e.ptr(), 0, d2dPropertyEnum, unsafe.Pointer(&value), 4)
	ffi.EffectSetInput(e.ptr(), 0, copied.ptr(), 1)
	ffi.EffectSetInput(e.ptr(), 1, list.ptr(), 1)
	ffi.EffectGetOutput(e.ptr(), unsafe.Pointer(&out))
	if out == nil {
		return true
	}
	defer out.release()
	// The mix replaces what is behind within the view's area.
	p.setTransform(world)
	p.pushClipRect(area)
	p.setTransform(identity)
	ffi.DCDrawImage(p.dc.ptr(), out.ptr(), nil, nil, d2dInterpolationLinear, compositeCopy)
	p.pop()
	p.setTransform(world)
	return true
}
