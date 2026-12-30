package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// ContextMenu opens its items about Trigger, as a secondary click or a
// finger resting on it asks: at the pointer, or as a sheet in the touch
// form (SetAdapt).
type ContextMenu struct {
	Open                  func() bool
	OnOpenChange          func(open bool, reason base.Reason)
	OnCancel              func()
	Disabled              bool
	NoLongPress           bool
	AnchorAt              func() core.Point
	NoCloseOnPressOutside bool
	ConsumeOutsidePress   func() bool
	Trigger               core.Node
	Children              []core.Node
	TestID                string
	// Style is the trigger's.
	Style core.Style
}

// Render implements core.Node.
func (m ContextMenu) Render(cx *core.Scope) core.Node { return compactForms(cx, m.render) }

// render is the menu in a small window's forms (Adapt.Compact) or not.
func (m ContextMenu) render(cx *core.Scope, compact bool) core.Node {
	present := presentation(compact)
	sheet := present == base.PresentSheet
	popup, backdrop := menuSurface(cx, sheet)
	var end core.Style
	if !sheet {
		end = popupFaded
	}
	return base.ContextMenu{Open: m.Open, OnOpenChange: m.OnOpenChange, OnCancel: m.OnCancel, Disabled: m.Disabled, NoLongPress: m.NoLongPress, AnchorAt: m.AnchorAt, NoCloseOnPressOutside: m.NoCloseOnPressOutside, ConsumeOutsidePress: m.ConsumeOutsidePress, Presentation: present,
		Offset: 2, Margin: 8,
		Style: m.Style, PopupStyleFunc: popup, BackdropStyle: backdrop, EndingStyle: end,
		Trigger: m.Trigger, Children: checkColumn(m.Children), TestID: m.TestID}
}
