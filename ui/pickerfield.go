package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// pickerStyle splits a picker's Style as an Input takes its own: the
// height, padding and type are the field's, merged over its look, and the
// rest lays out the view around it, 200 pt wide unless it says otherwise, which fades with all it holds while disabled unless s has a Disabled style.
func pickerStyle(s core.Style) (root, field core.Style) {
	field = core.Style{Height: s.Height, MinHeight: s.MinHeight, MaxHeight: s.MaxHeight, Padding: s.Padding, FontSize: s.FontSize, LineHeight: s.LineHeight}
	s.Padding, s.FontSize, s.LineHeight = core.Edges{}, 0, 0
	return core.Style{Width: core.Pt(200), AlignSelf: core.AlignStart, Disabled: disabledFade()}.Merge(s), field
}

// invalidRim is a field's rim while its Invalid holds, over the pointer's and the focus's.
func invalidRim() *core.Style { return &core.Style{BorderColor: core.ColorDanger} }

// disabledOpacity fades a field that takes no input, and what lies over it.
const disabledOpacity = 0.5

// disabledFade is the fade alone, for a view around a field and what lies over it: the field in it takes disabledFill, so that nothing fades twice.
func disabledFade() *core.Style { return &core.Style{Opacity: core.Alpha(disabledOpacity)} }

// disabledFill is a disabled field's plain fill and rim.
func disabledFill() *core.Style {
	return &core.Style{Background: ColorInset, BorderColor: core.ColorBorder}
}

// disabledField is a field's look while its Disabled holds: faded, in a plain fill and rim. A fill own, the app's style, sets stays, so a Transparent one keeps the field without its box.
func disabledField(own core.Style) *core.Style {
	s := disabledFill()
	s.Opacity = core.Alpha(disabledOpacity)
	if own.Background != 0 {
		s.Background = 0
	}
	return s
}

// pickerField is the look of what opens a list or a calendar: a field as
// tall as an Input with text, an optional leading part, and a mark at its end, with
// own, the field's part of the picker's Style (pickerStyle), over it. Its
// rim takes the accent while open says so, and the danger color while the control it is in is invalid, and it takes a plain fill while that is disabled, faded by the view around it.
func pickerField(cx *core.Scope, own core.Style, leading, text core.Node, mark func() *core.SVG, open func() bool) core.Node {
	children := []core.Node{}
	if leading != nil {
		children = append(children, leading)
	}
	markIcon := glyph(mark, iconSize-2)
	markIcon.Style.Color = core.ColorTextMuted
	children = append(children, text, markIcon)
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Height: core.Pt(fieldHeight(cx)),
		Padding: core.Edges{Left: 10, Right: 8}, CornerRadius: RadiusControl, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1,
		Background: core.ColorSurface,
		GroupStyle: &core.GroupStyle{Hover: &core.Style{Background: core.ColorSurfaceHover}, Active: &core.Style{Background: core.ColorSurfacePressed}, AriaInvalid: invalidRim(), Disabled: disabledFill()},
		Transition: quick}.Merge(own),
		StyleFunc: func() core.Style {
			if open() {
				return core.Style{BorderColor: core.ColorAccent}
			}
			return core.Style{BorderColor: ColorFieldBorder}
		},
		Children: children}
}

// pickerText is a field's words: value, else placeholder in the faint
// color, in the body's type unless own, the field's part of the picker's
// Style, sets another.
func pickerText(_ *core.Scope, own core.Style, value func() string, placeholder string, placeholderFunc func() string) core.Text {
	return core.Text{MaxLines: 1, Style: TypeBody.Merge(core.Style{FontSize: own.FontSize, LineHeight: own.LineHeight, FlexGrow: 1, FlexShrink: core.Shrink(1)}),
		ContentFunc: func() string {
			if v := value(); v != "" {
				return v
			}
			return textValue(placeholder, placeholderFunc)
		},
		StyleFunc: func() core.Style {
			if value() != "" {
				return core.Style{Color: core.ColorText}
			}
			return core.Style{Color: ColorFaint}
		}}
}

// pickerSurface is a dropdown's panel, or a sheet's with what goes behind
// it. Unlike a menu opened from an icon button, it imposes no fixed floor so
// narrow or FitContent triggers can size their popup to their rows or PopupStyle.
func pickerSurface(cx *core.Scope, p base.Presentation) (func() core.Style, core.Style) {
	return popupSurface(cx, p == base.PresentSheet, core.Length{})
}

// listRowStyle is a dropdown's row: as a menu's, with the row the keys or
// the pointer are on lit by its Focus style and a chosen one by Selected.
func listRowStyle(p base.Presentation) core.Style {
	s := menuRow(p == base.PresentSheet)
	s.JustifyContent = core.JustifyCenter
	s.Color = core.ColorText
	s.Focus = &core.Style{Background: core.ColorSurfaceHover}
	s.Selected = &core.Style{Background: Alpha(core.ColorText, 0.1)}
	return s
}

// listGroupStyle is a dropdown's section header.
func listGroupStyle() core.Style {
	return TypeCaption.Merge(core.Style{Padding: core.Edges{Top: 6, Right: 8, Bottom: 3, Left: 8}, Color: core.ColorTextMuted})
}

// clearMark is what clears a field.
func clearMark(_ *core.Scope) core.Node {
	return core.Icon{SVGFunc: lucide.X, Style: core.Style{Width: core.Pt(iconSize - 2), Height: core.Pt(iconSize - 2), Color: core.ColorTextMuted}}
}

// clearStyle places a field's clear button over its end, before its mark.
var clearStyle = core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(26), Width: core.Pt(20),
	AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}

// searchField is a list's search field: ui's Input.
func searchField(in core.Input) core.Node {
	in.Style = in.Style.Merge(core.Style{Margin: core.Edges{Bottom: 4}})
	return Input(in)
}

// emptyList is what a list shows while nothing matches.
func emptyList(_ *core.Scope, text string) core.Text {
	return core.Text{Content: text, Style: TypeBody.Merge(core.Style{Padding: core.All(12), TextAlign: core.TextAlignCenter, Color: core.ColorTextMuted})}
}
