package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// Sheet is a panel at the bottom over a dimmed backdrop while Open
// (base.Sheet in ui's look), under a grabber; a press on the backdrop,
// Escape or the back button calls OnClose.
type Sheet struct {
	Open    func() bool
	OnClose func()
	// CloseOnSwipe lets a downward drag ask to close the sheet.
	CloseOnSwipe bool
	// Detents are the heights it rests at, as base.Sheet's; none: as tall
	// as its content. Detent controls the one it rests at, DefaultDetent
	// starts it uncontrolled, and OnDetentChange hears the user move it.
	Detents        []base.SheetDetent
	Detent         func() base.SheetDetent
	DefaultDetent  base.SheetDetent
	OnDetentChange func(base.SheetDetent)
	// Label names the sheet for screen readers; LabelFunc follows the signals it reads.
	Label     string
	LabelFunc func() string
	TestID    string
	// Style merges over the sheet's surface style. A CornerRadius without CornerRadii rounds every corner in place of the default rounded top.
	Style core.Style
	// StyleFunc merges over Style and follows the signals it reads.
	StyleFunc func() core.Style
	Children  []core.Node
}

// Render implements core.Node.
func (s Sheet) Render(cx *core.Scope) core.Node {
	env := cx.Env()
	return base.Sheet{
		Open:         s.Open,
		Label:        s.Label,
		LabelFunc:    s.LabelFunc,
		TestID:       s.TestID,
		CloseOnSwipe: s.CloseOnSwipe,
		Detents:      s.Detents, Detent: s.Detent, DefaultDetent: s.DefaultDetent, OnDetentChange: s.OnDetentChange,
		Grabber: true, GrabberStyle: sheetGrabber, GrabberLabelFunc: func() string { return locales.SheetGrabber(cx) },
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				s.OnClose()
			}
		},
		BackdropStyle: core.Style{Background: Black(0.4)},
		PopupStyleFunc: func() core.Style {
			safe := sheetInsets(env)
			style := core.Style{Gap: 12, Padding: core.Edges{Top: 8, Right: safe.Right + 16, Bottom: safe.Bottom + 16, Left: safe.Left + 16},
				CornerRadii: core.Corners{TopLeft: 16, TopRight: 16}, Background: core.ColorSurface}
			style = mergeSheetSurface(style, s.Style)
			if s.StyleFunc != nil {
				style = mergeSheetSurface(style, s.StyleFunc())
			}
			return style
		},
		Children: s.Children,
	}
}

// sheetInsets is what a bottom sheet's content keeps clear of at the window's edges, for its padding: the side insets, on the edges Left and Right swap to right to left, and the bottom one the software keyboard leaves.
func sheetInsets(env *core.Env) core.Edges {
	safe := env.SafeArea()
	if env.RTL() {
		safe.Left, safe.Right = safe.Right, safe.Left
	}
	return core.Edges{Left: safe.Left, Right: safe.Right, Bottom: max(safe.Bottom-max(env.KeyboardHeight(), 0), 0)}
}

// sheetGrabber is a bottom sheet's grabber: a bar of the border's color
// centered at its top.
var sheetGrabber = core.Style{Width: core.Pt(36), Height: core.Pt(5), CornerRadius: 3, AlignSelf: core.AlignCenter, Background: core.ColorBorder}

// mergeSheetSurface merges o over the surface style s. The default rounds the top corners with CornerRadii, which would outrank a CornerRadius in o, so a CornerRadius without CornerRadii drops the default radii.
func mergeSheetSurface(s, o core.Style) core.Style {
	if o.CornerRadius != 0 && o.CornerRadii == (core.Corners{}) {
		s.CornerRadii = core.Corners{}
	}
	return s.Merge(o)
}
