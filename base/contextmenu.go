package base

import (
	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// ContextMenu opens a menu of MenuItems about its trigger, at the pointer
// or as a sheet as Presentation says: a secondary click opens it, and on
// touch screens a finger resting 400 ms on the trigger, cancelling any
// in-progress press on the trigger while shorter taps and scroll views
// around it go on. Text inputs in the trigger open it in place of the
// platform's menu, as their OnContextMenu would (core.ProvideInputContextMenu).
type ContextMenu struct {
	Open         func() bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	OnCancel     func()
	// OnPosition reports where the popup went, as Popover's.
	OnPosition func(core.OverlayPosition)
	Disabled   bool
	// Presentation is a popup at the pointer, or a sheet.
	Presentation Presentation

	// Offset and Margin place the popup beside the pointer.
	Offset, Margin core.Points
	Class          string // the content's
	Style          core.Style
	StyleFunc      func() core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// StartingStyle and EndingStyle are Menu's.
	StartingClass     string
	StartingStyle     core.Style
	EndingClass       string
	EndingStyle       core.Style
	BackdropClass     string
	BackdropStyle     core.Style
	BackdropStyleFunc func() core.Style
	Trigger           core.Node
	Children          []core.Node
	TestID            string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (m ContextMenu) Render(cx *core.Scope) core.Node {
	st := newPopup(cx, m.Open, false, m.OnOpenChange, m.OnOpen, m.OnClose)
	st.onCancel = m.OnCancel
	point := core.NewSignal(cx, core.Point{})
	triggerRef := new(core.Ref)
	open := func(at core.Point, r Reason) {
		if m.Disabled {
			return
		}
		if r == ReasonLongPress {
			triggerRef.CancelPress()
		}
		point.Set(at)
		st.set(true, r)
	}
	var stopHold func() bool
	var holdAt core.Point
	endHold := func() {
		if stopHold != nil {
			stopHold()
			stopHold = nil
		}
	}
	return core.Group{
		core.View{Ref: triggerRef, Class: m.Class, Style: m.Style, StyleFunc: m.StyleFunc, TestID: m.TestID, OnLayout: m.OnLayout, Tooltip: m.Tooltip,
			OnContextMenu: func(e core.ContextMenuEvent) { open(e.PagePosition, ReasonContextMenu) },
			// Observed, never claimed: shorter taps and scroll views go on,
			// while a hold that opens the menu cancels the trigger's press.
			OnTouch: func(e core.TouchEvent) {
				if cx.Env().Desktop() || len(e.Touches) == 0 {
					return
				}
				at := e.Touches[0].PagePosition
				switch e.Phase {
				case core.TouchStart:
					endHold()
					if len(e.Touches) != 1 {
						return
					}
					holdAt = at
					stopHold = cx.AfterFunc(menuHold, func() {
						stopHold = nil
						open(holdAt, ReasonLongPress)
					})
				case core.TouchMove:
					if dx, dy := at.X-holdAt.X, at.Y-holdAt.Y; dx*dx+dy*dy > menuSlopSquared {
						endHold()
					}
				default:
					endHold()
				}
			},
			Children: []core.Node{core.Func(func(cx *core.Scope) core.Node {
				// The inputs in the trigger open this menu in place of the platform's.
				if !m.Disabled {
					core.ProvideInputContextMenu(cx, func(e core.ContextMenuEvent) { open(e.PagePosition, ReasonContextMenu) })
				}
				return m.Trigger
			})}},
		menuSurface(cx, st, nil, point, menuParts{placement: core.PlaceBottom, align: core.AlignStart, onPosition: m.OnPosition,
			presentation: m.Presentation,
			offset:       m.Offset, margin: m.Margin, popup: parts.Of(m.PopupClass, m.PopupStyle, m.PopupStyleFunc),
			backdrop: parts.Of(m.BackdropClass, m.BackdropStyle, m.BackdropStyleFunc),
			starting: parts.Part{Class: m.StartingClass, Style: m.StartingStyle},
			ending:   parts.Part{Class: m.EndingClass, Style: m.EndingStyle}}, newMenuLevel(cx), m.Children),
	}
}
