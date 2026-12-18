package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Link is text in the accent that goes somewhere when pressed, underlined
// under the pointer: base.Link's opening, by the system or by OnOpen. As
// the pointer rests on it, its hint (LinkHint) shows where it goes, under
// its Title, if any.
type Link struct {
	Text      string
	Href      string
	Title     string
	TitleFunc func() string
	OpenWith  base.LinkOpenWith
	// LinkSchemes are additional URL schemes LinkOpenSystem opens beyond
	// http, https, mailto, tel, and the app's url_schemes.
	LinkSchemes []string
	Disabled    func() bool
	// OnOpen hears it open its Href, before OnPress.
	OnOpen func(href string)
	// OnPress hears the press, with the modifier keys held.
	OnPress func(core.PressEvent)
	// Label is what assistive technology reads, Text when empty.
	Label  string
	TestID string
	// Style styles the link, including its text color; unset Color takes the accent.
	Style core.Style
}

// Render implements core.Node.
func (l Link) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	label := l.Text
	if l.Label != "" {
		label = l.Label
	}
	return base.Link{Href: l.Href, Title: l.Title, TitleFunc: l.TitleFunc, LinkHint: linkHint, OpenWith: l.OpenWith, LinkSchemes: l.LinkSchemes, Disabled: l.Disabled, OnOpen: l.OnOpen, OnPress: l.OnPress, Label: label, TestID: l.TestID,
		Style: core.Style{Group: "link", AlignSelf: core.AlignStart, CornerRadius: RadiusSmall, Disabled: Dimmed()}.Merge(l.Style),
		StyleFunc: func() core.Style {
			s := core.Style{FocusVisible: FocusRing(cx, 2)}
			if l.Style.Color == 0 {
				s.Color = colors.Accent()
			}
			return s
		},
		Children: []core.Node{core.Text{Content: l.Text, Style: TypeBody.Merge(core.Style{
			GroupStyle: &core.GroupStyle{Name: "link", Hover: &core.Style{TextDecoration: core.TextDecorationUnderline}},
		})}}}
}
