package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Field is the platform's text field with base.Input's fields, in a text
// box's fill and rim that follow neither the pointer nor focus, only
// Invalid and Disabled; its own style sets its size and padding. Its Style and then its StyleFunc merge
// over that look, so core.Transparent in Background and core.Zero in
// BorderWidth turn the box off and leave the text alone.
type Field base.Input

// Render implements core.Node.
func (f Field) Render(_ *core.Scope) core.Node {
	in := base.Input(f)
	static, own := in.Style, in.StyleFunc
	in.Style = core.Style{FontSize: 13, Color: core.ColorText, PlaceholderColor: ColorFaint, SelectionColor: core.ColorAccent,
		Background: ColorField, BorderWidth: 1, BorderColor: ColorFieldBorder, CornerRadius: RadiusControl, BorderCurve: core.BorderCurveContinuous, AriaInvalid: invalidRim(), Disabled: disabledField(static)}.Merge(static)
	if own != nil {
		in.StyleFunc = func() core.Style {
			s := own()
			if static.Disabled == nil && s.Disabled == nil {
				s.Disabled = disabledField(static.Merge(s))
			}
			return s
		}
	}
	return in
}
