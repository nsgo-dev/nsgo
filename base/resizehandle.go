package base

import (
	"math"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// handleBandSpec is a handle's band: its axis, parts and behavior.
type handleBandSpec struct {
	horizontal bool
	// edge places the band hugging its container's edge from inside;
	// zero centers it on a zero-length slot between two panels.
	edge HandleEdge
	// thickness is the band's width across its axis.
	thickness   core.Points
	line, thumb part
	label       string
	labelFunc   func() string
	testID      string
	disabled    func() bool
	onPan       func(core.PanEvent)
	onStep      func(string)
	// onDoublePress, when set, hears a second press in a row.
	onDoublePress func()
	// pressAsDrag turns a plain press into a zero-offset pan, which
	// ResizeHandle keeps for DataTable's double-click-to-fit.
	pressAsDrag bool
	value       func() core.AccessibilityValue
	touch       bool
	// state follows the pointer's progression with the band; content is
	// the app's, inside the line.
	state         *core.Signal[ResizeHandleState]
	content       core.Node
	ref           *core.Ref
	onDisableDrag func()
	focusable     func() bool
	onFocus       func()
	onBlur        func()
}

// HandleEdge is where a ResizeHandle sits on its container.
type HandleEdge uint8

const (
	// HandleCentered straddles the boundary it sits on.
	HandleCentered HandleEdge = iota
	// HandleLeading hugs the container's leading edge from inside: its
	// left, or top across.
	HandleLeading
	// HandleTrailing hugs its trailing edge from inside.
	HandleTrailing
)

// handleBandNode is a handle: a band, h.thickness across, with the resize
// cursor, its line in the middle, or on the edge of the container it
// hugs from inside. Between two panels it takes no room: negative
// margins give back its thickness, so the band lies over the boundary
// within its parent's bounds, where the platforms give it its cursor and
// track the pointer over it.
func handleBandNode(cx *core.Scope, h handleBandSpec) core.Node {
	// Screen readers hear the axis the band moves along, as a slider's.
	orientation := core.AccessibilityVertical
	if h.horizontal {
		orientation = core.AccessibilityHorizontal
	}
	zero := core.Pt(0)
	band := core.Style{Group: handleGroup, ZIndex: 1, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	line := core.Style{}
	// The thumb is centered by alignment on a point of the line in its
	// middle, which holds the quarter turn, so the app's thumb keeps its
	// own Transform. The point is the line's width square, so the thumb
	// lies on the line's pixels when its width is odd too.
	over := core.Style{Position: core.Absolute, Width: core.Pt(1), Height: core.Pt(1),
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	thumb := core.Style{Position: core.Absolute}
	switch h.edge {
	case HandleLeading:
		band.Position = core.Absolute
		band.AlignItems, band.JustifyContent = core.AlignStart, core.JustifyStart
	case HandleTrailing:
		band.Position = core.Absolute
		band.AlignItems, band.JustifyContent = core.AlignEnd, core.JustifyEnd
	}
	// The margins either side give the band's thickness back, in whole
	// points, so its line stays on a pixel of the boundary.
	before := core.Points(math.Floor(float64(h.thickness) / 2))
	after := h.thickness - before
	var activation core.PanActivation
	if h.horizontal {
		band.Width, band.Cursor = core.Pt(h.thickness), core.CursorColResize
		switch h.edge {
		case HandleLeading:
			band.Top, band.Bottom, band.Left = zero, zero, zero
			over.Left = zero
		case HandleTrailing:
			band.Top, band.Bottom, band.Right = zero, zero, zero
			over.Right = zero
		default:
			band.Margin = core.Edges{Left: -before, Right: -after}
			over.Left = core.Pt(before)
		}
		line.Width, line.Height = core.Pt(1), core.Pct(100)
		over.Top = core.Pct(50)
		activation = core.PanActivation{ActiveOffsetX: 2, FailOffsetY: 12}
	} else {
		band.Height, band.Cursor = core.Pt(h.thickness), core.CursorRowResize
		switch h.edge {
		case HandleLeading:
			band.Left, band.Right, band.Top = zero, zero, zero
			over.Top = zero
		case HandleTrailing:
			band.Left, band.Right, band.Bottom = zero, zero, zero
			over.Bottom = zero
		default:
			band.Margin = core.Edges{Top: -before, Bottom: -after}
			over.Top = core.Pt(before)
		}
		line.Height, line.Width = core.Pt(1), core.Pct(100)
		over.Left = core.Pct(50)
		over.Transform.Rotate = 90
		activation = core.PanActivation{ActiveOffsetY: 2, FailOffsetX: 12}
	}
	var slop core.Edges
	if h.touch {
		if h.horizontal {
			slop = core.Edges{Left: handleSlop, Right: handleSlop}
		} else {
			slop = core.Edges{Top: handleSlop, Bottom: handleSlop}
		}
	}
	label := h.labelFunc
	if label == nil && h.label == "" {
		label = func() string { return locales.ResizeHandle(cx) }
	}
	parts := []core.Node{core.View{Class: h.line.Class, Style: line.Merge(h.line.Style), StyleFunc: h.line.Fn, Children: []core.Node{h.content}}}
	if h.thumb.Set() {
		parts = append(parts, core.View{Style: over, Children: []core.Node{
			core.View{Class: h.thumb.Class, Style: thumb.Merge(h.thumb.Style), StyleFunc: h.thumb.Fn}}})
	}
	set := func(next ResizeHandleState) {
		if h.state.GetUntracked() != next {
			h.state.Set(next)
		}
	}
	off := func() bool { return h.disabled != nil && h.disabled() }
	cx.Effect(func() {
		if off() {
			cx.Untrack(func() {
				cur := h.state.GetUntracked()
				if cur != HandleIdle {
					set(HandleIdle)
				}
				if cur == HandleDragging && h.onDisableDrag != nil {
					h.onDisableDrag()
				}
			})
		}
	})
	pan := func(e core.PanEvent) {
		if core.Untracked(cx, off) {
			if h.state.GetUntracked() == HandleDragging {
				set(HandleIdle)
				if h.onDisableDrag != nil {
					h.onDisableDrag()
				}
			}
			return
		}
		switch e.Phase {
		case core.GestureBegan:
			set(HandleDragging)
		case core.GestureEnded, core.GestureCancelled:
			set(HandleIdle)
		}
		h.onPan(e)
	}
	v := core.View{
		Ref:   h.ref,
		Style: band, Disabled: h.disabled, HitSlop: slop,
		OnPan: pan, PanActivation: activation,
		OnMouseEnter: func(core.MouseEvent) {
			if !core.Untracked(cx, off) && h.state.GetUntracked() == HandleIdle {
				set(HandleHovered)
			}
		},
		OnMouseLeave: func(core.MouseEvent) {
			if h.state.GetUntracked() == HandleHovered {
				set(HandleIdle)
			}
		},
		// A pointer or finger going down presses the handle until it lifts
		// or a drag takes over, which ends with the pan.
		OnTouch: func(e core.TouchEvent) {
			switch e.Phase {
			case core.TouchStart:
				if !core.Untracked(cx, off) && h.state.GetUntracked() != HandleDragging {
					set(HandlePressed)
				}
			case core.TouchEnd, core.TouchCancel:
				if h.state.GetUntracked() == HandlePressed {
					set(HandleIdle)
				}
			}
		},
		// A press, a pointer that lifts without a drag, is a drag that
		// did not move, as NSH's handle reports one from the pointer going
		// down: a DataTable fits a column on two of them.
		OnPress: func(e core.PressEvent) {
			if core.Untracked(cx, off) {
				return
			}
			if h.pressAsDrag {
				h.onPan(core.PanEvent{Phase: core.GestureBegan})
				h.onPan(core.PanEvent{Phase: core.GestureEnded})
			}
			if e.Clicks == 2 && h.onDoublePress != nil {
				h.onDoublePress()
			}
		},
		NoFocus: h.focusable == nil, Focusable: h.focusable, OnFocus: h.onFocus, OnBlur: h.onBlur,
		Role: core.RoleAdjustable, Label: h.label, LabelFunc: label, TestID: h.testID, AccessibilityOrientation: orientation,
		AccessibilityActions: handleActions, OnAccessibilityAction: h.onStep, AccessibilityValue: h.value,
		Children: parts,
	}
	return v
}

// handleActions are what assistive technology moves a handle with.
var handleActions = []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}}

// ResizeHandle is a handle's band on its own, on a container's edge
// (Edge) or straddling a boundary: it reports a drag, and the app
// resizes what it edges. Screen readers' steps report as a drag of 10
// points. OnDoublePress hears a double click or tap, which apps take to
// restore what it edges to its default size.
type ResizeHandle struct {
	// Axis is the axis it moves along.
	Axis Axis
	Edge HandleEdge
	// Thickness is the band's width across Axis, which takes the drag:
	// 3 points when 0.
	Thickness core.Points
	// OnDragStart, OnDragMove and OnDragEnd follow a drag, with its
	// offset along Axis since it started.
	OnDragStart   func()
	OnDragMove    func(offset core.Points)
	OnDragEnd     func(offset core.Points)
	OnDoublePress func()
	Disabled      func() bool
	// OnStateChange follows the pointer's progression with the handle.
	OnStateChange func(ResizeHandleState)
	// Value is what assistive technology says the handle is at.
	Value          func() core.AccessibilityValue
	Class          string // the line's
	Style          core.Style
	StyleFunc      func() core.Style
	ThumbClass     string
	ThumbStyle     core.Style
	ThumbStyleFunc func() core.Style
	// Label, or what LabelFunc returns, names it for assistive technology; without either base's own word for resizing does.
	Label     string
	LabelFunc func() string
	// Children are the app's, inside the line.
	Children []core.Node
	TestID   string
}

// Render implements core.Node.
func (r ResizeHandle) Render(cx *core.Scope) core.Node {
	horizontal := r.Axis != Vertical
	ref := new(core.Ref)
	rtl := directionOf(cx, ref)
	state := core.NewSignal(cx, HandleIdle)
	if f := r.OnStateChange; f != nil {
		reported := HandleIdle
		cx.Effect(func() {
			if now := state.Get(); now != reported {
				reported = now
				cx.Untrack(func() { f(now) })
			}
		})
	}
	offset := func(e core.PanEvent) core.Points {
		if !horizontal {
			return e.Translation.Y
		}
		if core.Untracked(cx, rtl) {
			return -e.Translation.X
		}
		return e.Translation.X
	}
	off := func() bool { return r.Disabled != nil && r.Disabled() }
	var lastOffset core.Points
	dragging := false
	endDrag := func(by core.Points) {
		if !dragging {
			return
		}
		dragging = false
		lastOffset = 0
		if r.OnDragEnd != nil {
			r.OnDragEnd(by)
		}
	}
	pan := func(e core.PanEvent) {
		if core.Untracked(cx, off) {
			endDrag(lastOffset)
			return
		}
		switch e.Phase {
		case core.GestureBegan:
			dragging = true
			lastOffset = offset(e)
			if r.OnDragStart != nil {
				r.OnDragStart()
			}
		case core.GestureEnded, core.GestureCancelled:
			endDrag(offset(e))
			return
		default:
			if !dragging {
				return
			}
			lastOffset = offset(e)
		}
		if r.OnDragMove != nil {
			r.OnDragMove(lastOffset)
		}
	}
	step := func(name string) {
		if core.Untracked(cx, off) {
			return
		}
		d := handleStep
		switch name {
		case core.ActionIncrement:
		case core.ActionDecrement:
			d = -d
		default:
			return
		}
		if r.OnDragStart != nil {
			r.OnDragStart()
		}
		if r.OnDragMove != nil {
			r.OnDragMove(d)
		}
		if r.OnDragEnd != nil {
			r.OnDragEnd(d)
		}
	}
	thickness := r.Thickness
	if thickness <= 0 {
		thickness = parts.HandleBand
	}
	return handleBandNode(cx, handleBandSpec{horizontal: horizontal, edge: r.Edge, thickness: thickness, line: parts.Of(r.Class, r.Style, r.StyleFunc),
		thumb: parts.Of(r.ThumbClass, r.ThumbStyle, r.ThumbStyleFunc), label: r.Label, labelFunc: r.LabelFunc, testID: r.TestID, disabled: r.Disabled, onPan: pan, onStep: step,
		onDisableDrag: func() { endDrag(lastOffset) },
		onDoublePress: r.OnDoublePress, pressAsDrag: true, value: r.Value, touch: !core.Untracked(cx, cx.Env().Desktop), state: state, content: r.content(), ref: ref})
}

func (r ResizeHandle) content() core.Node {
	if len(r.Children) == 0 {
		return nil
	}
	return core.Group(r.Children)
}
