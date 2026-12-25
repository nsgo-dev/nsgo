//go:build darwin

package apple

import (
	"slices"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const reachLayersBudget = 256

var (
	layerReachOnce       sync.Once
	cgPathGetBoundingBox func(path uintptr) CGRect

	selConvertRectToLayer = sel("convertRect:toLayer:")
	selIsKindOfClass      = sel("isKindOfClass:")
	selFilters            = sel("filters")
	selPath               = sel("path")
	selLineWidth          = sel("lineWidth")
	selMiterLimit         = sel("miterLimit")
	selShadowOpacity      = sel("shadowOpacity")
	selShadowPath         = sel("shadowPath")
	selShadowOffset       = sel("shadowOffset")
	selShadowRadius       = sel("shadowRadius")
	selMasksToBounds      = sel("masksToBounds")
	selIsHidden           = sel("isHidden")
)

func loadLayerReach() {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err == nil {
		purego.RegisterLibFunc(&cgPathGetBoundingBox, cg, "CGPathGetBoundingBox")
	}
}

func cgToBackdropRect(r CGRect) driver.BackdropRect {
	return driver.BackdropRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height}
}

func backdropToCGRect(r driver.BackdropRect) CGRect {
	return Rect(r.X, r.Y, r.W, r.H)
}

func shadowReach(radius float64) float64 {
	return 4*max(radius, 0) + 2
}

// layerDrawn returns where layer itself draws in its local coordinates, or
// false when uncertain (e.g. filters or shadow without shadowPath).
func layerDrawn(layer objc.ID) (driver.BackdropRect, bool) {
	if layer == 0 {
		return driver.BackdropRect{}, true
	}
	if filters := layer.Send(selFilters); filters != 0 && objc.Send[uint](filters, selCount) > 0 {
		return driver.BackdropRect{}, false
	}
	own := cgToBackdropRect(objc.Send[CGRect](layer, selBounds))
	if cls := Class("CAShapeLayer"); cls != 0 && objc.Send[bool](layer, selIsKindOfClass, objc.ID(cls)) {
		if path := uintptr(layer.Send(selPath)); path != 0 {
			layerReachOnce.Do(loadLayerReach)
			if cgPathGetBoundingBox == nil {
				return driver.BackdropRect{}, false
			}
			lineW := MsgFloat64(layer, selLineWidth)
			miter := max(MsgFloat64(layer, selMiterLimit), 1)
			stroke := lineW * miter / 2
			box := driver.BackdropRectGrow(cgToBackdropRect(cgPathGetBoundingBox(path)), stroke)
			own = driver.BackdropRectUnion(own, box)
		}
	}
	if objc.Send[float32](layer, selShadowOpacity) <= 0 {
		return own, true
	}
	shadowPath := uintptr(layer.Send(selShadowPath))
	if shadowPath == 0 {
		return driver.BackdropRect{}, false
	}
	layerReachOnce.Do(loadLayerReach)
	if cgPathGetBoundingBox == nil {
		return driver.BackdropRect{}, false
	}
	cast := cgToBackdropRect(cgPathGetBoundingBox(shadowPath))
	off := objc.Send[CGSize](layer, selShadowOffset)
	cast.X += off.Width
	cast.Y += off.Height
	rad := MsgFloat64(layer, selShadowRadius)
	return driver.BackdropRectUnion(own, driver.BackdropRectGrow(cast, shadowReach(rad))), true
}

// layerClipRect returns where layer clips its subtree in its local space, or
// false when unclipped.
func layerClipRect(layer objc.ID) (driver.BackdropRect, bool) {
	mask := layer.Send(sel("mask"))
	hasMask := mask != 0
	var maskRect driver.BackdropRect
	if hasMask {
		maskRect = cgToBackdropRect(objc.Send[CGRect](mask, sel("frame")))
	}
	if !objc.Send[bool](layer, selMasksToBounds) {
		return maskRect, hasMask
	}
	bounds := cgToBackdropRect(objc.Send[CGRect](layer, selBounds))
	if !hasMask {
		return bounds, true
	}
	if inter, ok := driver.BackdropRectIntersection(bounds, maskRect); ok {
		return inter, true
	}
	return driver.BackdropRect{X: bounds.X, Y: bounds.Y}, true
}

// layerReaches reports whether anything drawn by layer's subtree may intersect
// area (in layer's coordinates). Conservatively returns true on non-finite
// coordinates, filters, or budget exhaustion.
func layerReaches(layer objc.ID, area driver.BackdropRect, budget *int) bool {
	if !driver.BackdropRectFinite(area) || *budget <= 0 {
		return true
	}
	*budget--
	drawn, ok := layerDrawn(layer)
	if !ok {
		return true
	}
	if driver.BackdropRectsMeet(drawn, area) {
		return true
	}
	if clip, clipped := layerClipRect(layer); clipped {
		inter, meets := driver.BackdropRectIntersection(area, clip)
		if !meets {
			return false
		}
		area = inter
	}
	subs := layer.Send(selSublayers)
	if subs == 0 {
		return false
	}
	n := objc.Send[uint](subs, selCount)
	for i := range n {
		sub := subs.Send(selObjectAtIndex, i)
		subArea := cgToBackdropRect(objc.Send[CGRect](layer, selConvertRectToLayer, backdropToCGRect(area), sub))
		if layerReaches(sub, subArea, budget) {
			return true
		}
	}
	return false
}

func layerListed(list []objc.ID, l objc.ID) bool {
	return slices.Contains(list, l)
}

// keepShareableLayers filters members to those that can safely share one
// backdrop picture of root: no layer hidden only by other members may reach
// a surviving member's area. Returns the surviving members and the union of
// non-hidden layers to hide during capture.
func keepShareableLayers[T any](members []T, root objc.ID, info func(T) (driver.BackdropRect, objc.ID)) ([]T, []objc.ID) {
	var hide []objc.ID
	for {
		hide = hide[:0]
		for _, m := range members {
			_, own := info(m)
			if own != 0 && !objc.Send[bool](own, selIsHidden) && !layerListed(hide, own) {
				hide = append(hide, own)
			}
		}
		before := len(members)
		kept := members[:0]
		for _, m := range members {
			area, own := info(m)
			safe := true
			for _, l := range hide {
				if l == own {
					continue
				}
				budget := reachLayersBudget
				subArea := cgToBackdropRect(objc.Send[CGRect](root, selConvertRectToLayer, backdropToCGRect(area), l))
				if layerReaches(l, subArea, &budget) {
					safe = false
					break
				}
			}
			if safe {
				kept = append(kept, m)
			}
		}
		members = kept
		if len(members) == before || len(members) < 2 {
			return members, hide
		}
	}
}
