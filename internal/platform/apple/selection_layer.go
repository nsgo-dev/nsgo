//go:build darwin

package apple

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var selSetActions = sel("setActions:")

func cgPathAddRects(path uintptr, rects []CGRect) {
	if len(rects) == 0 {
		return
	}
	ffi.CGPathAddRects(path, nil, unsafe.SliceData(rects), uintptr(len(rects)))
}

// SelectionRectsPath builds a CGPath containing all non-empty rects shifted
// relative to their tight union bounding box, returning (0, zero) when empty.
// The caller releases a non-zero path with Release.
func SelectionRectsPath(rects []CGRect) (path uintptr, bounds CGRect) {
	has := false
	var minX, minY, maxX, maxY float64
	for _, r := range rects {
		if r.Size.Width <= 0 || r.Size.Height <= 0 {
			continue
		}
		if !has {
			minX, minY = r.Origin.X, r.Origin.Y
			maxX, maxY = r.Origin.X+r.Size.Width, r.Origin.Y+r.Size.Height
			has = true
		} else {
			minX = min(minX, r.Origin.X)
			minY = min(minY, r.Origin.Y)
			maxX = max(maxX, r.Origin.X+r.Size.Width)
			maxY = max(maxY, r.Origin.Y+r.Size.Height)
		}
	}
	if !has {
		return 0, CGRect{}
	}
	local := make([]CGRect, 0, len(rects))
	for _, r := range rects {
		if r.Size.Width <= 0 || r.Size.Height <= 0 {
			continue
		}
		local = append(local, Rect(r.Origin.X-minX, r.Origin.Y-minY, r.Size.Width, r.Size.Height))
	}
	path = ffi.CGPathCreateMutable()
	cgPathAddRects(path, local)
	return path, Rect(minX, minY, maxX-minX, maxY-minY)
}

// UpdateSelectionLayer creates or updates a CAShapeLayer highlighting rects
// with color without dirtying the text view's contentLayer. When rects is
// empty, any existing layer is removed.
func UpdateSelectionLayer(layer *objc.ID, attach func(objc.ID), actions objc.ID, z, scale float64, rects []CGRect, color uintptr) {
	path, bounds := SelectionRectsPath(rects)
	if path == 0 {
		DropSelectionLayer(layer)
		return
	}
	defer Release(path)
	l := *layer
	if l == 0 {
		l = ffi.GetID(objc.ID(Class("CAShapeLayer")), selNew)
		if actions != 0 {
			ffi.SendID(l, selSetActions, actions)
		}
		ffi.SendFloat(l, selSetContentsScale, scale)
		ffi.SendFloat(l, selSetZPos, Z(z))
		attach(l)
		ffi.Send(l, selRelease)
		*layer = l
	} else {
		ffi.SendFloat(l, selSetContentsScale, scale)
	}
	ffi.SendRect(l, selSetFrame, bounds)
	ffi.SendUintptr(l, selSetPath, path)
	ffi.SendUintptr(l, selSetFill, color)
}

// DropSelectionLayer removes a selection highlight CAShapeLayer from its
// superlayer and clears *layer.
func DropSelectionLayer(layer *objc.ID) {
	if *layer != 0 {
		ffi.Send(*layer, selRemoveFromSuper)
		*layer = 0
	}
}
