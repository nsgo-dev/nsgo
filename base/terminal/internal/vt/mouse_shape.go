package vt

import "unsafe"

// Effective mouse shape tracking: libghostty-vt initializes dataMouseShape to
// MouseShapeText and updates it only for OSC 22, leaving Ghostty's application
// stream handler to switch the default pointer shape when mouse tracking turns
// on or off. Terminal mirrors that transition here so both the view and Mirror
// observe one effective shape:
//   - initial state is MouseShapeText;
//   - enabling any mouse tracking mode (?9, ?1000, ?1002, ?1003) switches to
//     MouseShapeDefault;
//   - disabling the last active mouse tracking mode switches back to
//     MouseShapeText;
//   - an empty OSC 22 reset selects MouseShapeDefault while tracking is active,
//     otherwise MouseShapeText;
//   - an explicit OSC 22 shape overrides the current shape until the next mode
//     transition, reset, or OSC 22 update.

func isMouseTrackingParam(param int) bool {
	return param == 9 || param == 1000 || param == 1002 || param == 1003
}

func (t *Terminal) rawMouseShape() int {
	var v int32
	if t.get(dataMouseShape, unsafe.Pointer(&v)) != nil {
		return MouseShapeText
	}
	return int(v)
}

func (t *Terminal) defaultMouseShape() int {
	if t.mouseTracking {
		return MouseShapeDefault
	}
	return MouseShapeText
}

func (t *Terminal) syncMouseTracking() {
	tracking := t.MouseTracking()
	if tracking == t.mouseTracking {
		return
	}
	t.mouseTracking = tracking
	t.mouseShape = t.defaultMouseShape()
}

func (t *Terminal) resetMouseShape() {
	t.mouseTracking = t.MouseTracking()
	t.mouseShape = t.defaultMouseShape()
}

func (t *Terminal) applyOSC22(before int) {
	if t.oscLen == 0 {
		t.mouseShape = t.defaultMouseShape()
		return
	}
	after := t.rawMouseShape()
	if after != before {
		t.mouseShape = after
		return
	}
	// When rawMouseShape did not change, distinguish an explicit OSC 22 naming
	// the raw shape (such as "text" while mouse tracking is active) from an
	// unrecognized shape name, which preserves the current shape.
	if shape, ok := mouseShapeNames[string(t.oscBuf[:t.oscLen])]; ok {
		t.mouseShape = shape
	}
}

// mouseShapeNames maps W3C CSS cursor names and Ghostty's X11 aliases to their
// GhosttyMouseShape values.
var mouseShapeNames = map[string]int{
	"default":             MouseShapeDefault,
	"left_ptr":            MouseShapeDefault,
	"context-menu":        MouseShapeContextMenu,
	"help":                MouseShapeHelp,
	"question_arrow":      MouseShapeHelp,
	"pointer":             MouseShapePointer,
	"hand":                MouseShapePointer,
	"progress":            MouseShapeProgress,
	"left_ptr_watch":      MouseShapeProgress,
	"wait":                MouseShapeWait,
	"watch":               MouseShapeWait,
	"cell":                MouseShapeCell,
	"crosshair":           MouseShapeCrosshair,
	"cross":               MouseShapeCrosshair,
	"text":                MouseShapeText,
	"xterm":               MouseShapeText,
	"vertical-text":       MouseShapeVerticalText,
	"alias":               MouseShapeAlias,
	"dnd-link":            MouseShapeAlias,
	"copy":                MouseShapeCopy,
	"dnd-copy":            MouseShapeCopy,
	"move":                MouseShapeMove,
	"dnd-move":            MouseShapeMove,
	"no-drop":             MouseShapeNoDrop,
	"dnd-no-drop":         MouseShapeNoDrop,
	"not-allowed":         MouseShapeNotAllowed,
	"crossed_circle":      MouseShapeNotAllowed,
	"grab":                MouseShapeGrab,
	"hand1":               MouseShapeGrab,
	"grabbing":            MouseShapeGrabbing,
	"all-scroll":          MouseShapeAllScroll,
	"fleur":               MouseShapeAllScroll,
	"col-resize":          MouseShapeColResize,
	"row-resize":          MouseShapeRowResize,
	"n-resize":            MouseShapeNResize,
	"top_side":            MouseShapeNResize,
	"e-resize":            MouseShapeEResize,
	"right_side":          MouseShapeEResize,
	"s-resize":            MouseShapeSResize,
	"bottom_side":         MouseShapeSResize,
	"w-resize":            MouseShapeWResize,
	"left_side":           MouseShapeWResize,
	"ne-resize":           MouseShapeNEResize,
	"top_right_corner":    MouseShapeNEResize,
	"nw-resize":           MouseShapeNWResize,
	"top_left_corner":     MouseShapeNWResize,
	"se-resize":           MouseShapeSEResize,
	"bottom_right_corner": MouseShapeSEResize,
	"sw-resize":           MouseShapeSWResize,
	"bottom_left_corner":  MouseShapeSWResize,
	"ew-resize":           MouseShapeEWResize,
	"ns-resize":           MouseShapeNSResize,
	"nesw-resize":         MouseShapeNESWResize,
	"nwse-resize":         MouseShapeNWSEResize,
	"zoom-in":             MouseShapeZoomIn,
	"zoom-out":            MouseShapeZoomOut,
}
