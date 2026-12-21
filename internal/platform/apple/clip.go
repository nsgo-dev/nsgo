//go:build darwin

package apple

import (
	"math"
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// NeedsClipHolder reports whether a view that clips draws outside where it clips its children: an outer shadow, a React Native shadow, an outline or a border, which the children stay inside of (driver.ViewStyle.ClipBox). Core Animation clips those with the children when a layer sets masksToBounds or a mask, so the backends clip such a view's children in a holder view of their own and leave the styled layer unclipped, as CSS keeps a box's own shadows and outline outside its overflow clip and clips inside its border.
func NeedsClipHolder(vs *driver.ViewStyle) bool {
	if vs == nil || !vs.Clip {
		return false
	}
	if vs.Outline.Visible() || vs.ShadowColor&0xff != 0 || vs.BorderWidths() != (driver.Edges{}) {
		return true
	}
	if vs.Effects != nil {
		for _, sh := range vs.Effects.Shadows {
			if !sh.Inset && sh.Color&0xff != 0 {
				return true
			}
		}
	}
	return false
}

// SameClipStyle reports whether a and b describe the same holder clip and child
// perspective, so an animated frame changing only opacity or transform can skip
// refitting the clip holder. Callers compare Clip separately because a view's
// own drawn style clears Clip while its holder clips in its place.
func SameClipStyle(a, b *driver.ViewStyle) bool {
	return a.ChildPerspective == b.ChildPerspective &&
		a.CornerRadius == b.CornerRadius &&
		a.Corners == b.Corners &&
		a.ContinuousCorners == b.ContinuousCorners &&
		a.BorderWidth == b.BorderWidth &&
		a.Borders == b.Borders
}

// ShapedCorners reports whether vs's rounded corners differ in radius, which a layer's own corner radius cannot draw and a shape mask does.
func ShapedCorners(vs *driver.ViewStyle) bool {
	// Fitting to a box scales every radius alike, so an unbounded box answers for all.
	return needsShape(vs, vs.Radii(driver.Size{Width: math.MaxFloat32, Height: math.MaxFloat32}))
}

// holderMasks are the shape masks ClipHolder gave holders whose corners differ, which they keep.
var holderMasks = map[objc.ID]objc.ID{}

// ClipHolder clips layer, the layer of the view holding a view's children, to the box and corners of vs, the view's style, inside its border (driver.ViewStyle.ClipBox); nil or a style that does not clip leaves the children unclipped, or clipped to the holder's bounds for a scroll view's container (scrolls), as NSClipView clips. Corners of different radii and a border take a shape mask over the current bounds; a scroll holder calls this again after committing a new bounds origin. A mask an effect set in its place, hiding the children, stays until the effect puts back HolderMask. A holder that is not a scroll view's container also takes the view's perspective (ChildPerspective), clipping or not, which would otherwise stop at the holder.
func ClipHolder(layer objc.ID, vs *driver.ViewStyle, scrolls bool) {
	if layer == 0 {
		return
	}
	WithoutAnimation(func() {
		m := holderMasks[layer]
		b := ffi.GetRect(layer, selBounds)
		w, h := b.Size.Width, b.Size.Height
		if !scrolls {
			// The view's perspective reaches only its own sublayer, the holder, which is flat: the holder gives it to the children. A scroll view's container moves its children with its sublayer transform.
			var depth driver.Points
			if vs != nil {
				depth = vs.ChildPerspective
			}
			setPerspective(layer, depth, w, h)
		}
		if vs == nil || !vs.Clip {
			dropHolderMask(layer, m)
			ffi.SendFloat(layer, selSetCornerRadius, 0.0)
			ffi.SendBool(layer, selSetMasksToBounds, scrolls)
			return
		}
		size := driver.Size{Width: driver.Points(w), Height: driver.Points(h)}
		radii := vs.Radii(size)
		bordered := vs.BorderWidths() != (driver.Edges{})
		if !bordered && !needsShape(vs, radii) {
			dropHolderMask(layer, m)
			r, masked := cornersOf(radii)
			setCorners(layer, r, masked, vs.ContinuousCorners, w, h)
			ffi.SendBool(layer, selSetMasksToBounds, true)
			return
		}
		ffi.SendFloat(layer, selSetCornerRadius, 0.0)
		ffi.SendBool(layer, selSetMasksToBounds, false)
		if m == 0 {
			m = ffi.GetID(objc.ID(Class("CAShapeLayer")), selNew)
			holderMasks[layer] = m
			// The corners take the place of the content's fade.
			if cur := ffi.GetID(layer, sel("mask")); cur == 0 || cur == fadeMask(layer) {
				ffi.SendID(layer, selSetMask, m)
			}
		}
		ffi.SendRect(m, selSetFrame, CGRect{Origin: b.Origin, Size: b.Size})
		var path uintptr
		if bordered {
			// Inside the border, as CSS clips overflow to the padding box.
			x, y, iw, ih, inner := vs.ClipBox(size)
			path = cgPath(driver.EllipticRect(nil, x, y, iw, ih, inner, vs.ContinuousCorners, false))
		} else {
			path = boxPath(0, 0, w, h, radii, vs.ContinuousCorners)
		}
		ffi.SendUintptr(m, selSetPath, path)
		Release(path)
	})
}

// dropHolderMask removes m, layer's shape mask, putting the content's fade back in its place, unless an effect's mask stands in for it.
func dropHolderMask(layer, m objc.ID) {
	if m == 0 {
		return
	}
	if ffi.GetID(layer, sel("mask")) == m {
		ffi.SendID(layer, selSetMask, fadeMask(layer))
	}
	ffi.Send(m, selRelease)
	delete(holderMasks, layer)
}

// HolderMask is the mask ClipHolder or FadeHolder keeps on layer, 0 for none: what an effect that hid the holder's children puts back.
func HolderMask(layer objc.ID) objc.ID {
	if m := holderMasks[layer]; m != 0 {
		return m
	}
	return fadeMask(layer)
}

// holderFade is the gradient mask FadeHolder gave a scroll view's container whose content fades at its edges, and the fade it last painted.
type holderFade struct {
	g          objc.ID
	stops      []driver.GradientStop
	horizontal bool
}

// holderFades are the fades FadeHolder keeps, by container layer.
var holderFades = map[objc.ID]*holderFade{}

// fadeMask is layer's fade's mask, 0 for none.
func fadeMask(layer objc.ID) objc.ID {
	if f := holderFades[layer]; f != nil {
		return f.g
	}
	return 0
}

// FadeHolder fades the content of a scroll view's container, layer, along its axis as stops say (driver.FadeStops), over b, the viewport in the layer's points before its sublayerTransform, which Core Animation applies to a layer's mask as to its sublayers; nil stops take the fade away. It paints the fade again only when it changes, so it can follow the viewport on every scroll. A shape mask ClipHolder keeps for the container's corners, or an effect's, takes its place while it stands.
func FadeHolder(layer objc.ID, stops []driver.GradientStop, horizontal bool, b CGRect) {
	f := holderFades[layer]
	if stops == nil {
		if f != nil {
			WithoutAnimation(func() {
				if ffi.GetID(layer, sel("mask")) == f.g {
					ffi.SendID(layer, selSetMask, objc.ID(0))
				}
			})
			ffi.Send(f.g, selRelease)
			delete(holderFades, layer)
		}
		return
	}
	WithoutAnimation(func() {
		if f == nil {
			f = &holderFade{g: ffi.GetID(objc.ID(Class("CAGradientLayer")), selNew)}
			holderFades[layer] = f
		}
		if ffi.GetID(layer, sel("mask")) == 0 {
			ffi.SendID(layer, selSetMask, f.g)
		}
		ffi.SendRect(f.g, selSetFrame, b)
		if f.horizontal == horizontal && slices.Equal(f.stops, stops) {
			return
		}
		f.stops, f.horizontal = slices.Clone(stops), horizontal
		p := &driver.GradientPaint{X0: 0.5, Y0: 0, X1: 0.5, Y1: 1, Stops: stops}
		if horizontal {
			p.X0, p.Y0, p.X1, p.Y1 = 0, 0.5, 1, 0.5
		}
		paintGradient(f.g, p, b.Size.Width, b.Size.Height)
	})
}

// MoveFade keeps layer's fade, if FadeHolder gave it one, over b as the container's translation moves its content, and so its mask, between commits of its bounds.
func MoveFade(layer objc.ID, b CGRect) {
	if f := holderFades[layer]; f != nil {
		WithoutAnimation(func() { ffi.SendRect(f.g, selSetFrame, b) })
	}
}

// ForgetHolder releases what ClipHolder and FadeHolder made for a holder going away.
func ForgetHolder(layer objc.ID) {
	if m := holderMasks[layer]; m != 0 {
		ffi.Send(m, selRelease)
		delete(holderMasks, layer)
	}
	if f := holderFades[layer]; f != nil {
		ffi.Send(f.g, selRelease)
		delete(holderFades, layer)
	}
}
