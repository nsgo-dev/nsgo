package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Submenu is an item that opens more: beside it in a popup, in place of
// the menu's items on a sheet, under a row of Back, the app's label for
// returning.
type Submenu struct {
	Text string
	// TextFunc, when set, is its text in place of Text and follows it, without rendering it again: open, it stays open.
	TextFunc func() string
	// Key, when set, makes it the same submenu each time it renders, so that one whose row renders again stays open.
	Key      string
	Icon     func() *core.SVG
	Back     string
	Children []core.Node
	Disabled func() bool
	TestID   string
}

// Render implements core.Node.
func (s Submenu) Render(cx *core.Scope) core.Node {
	style, look := menuRow(cx, base.OnSheet(cx))
	chevron := menuIconSize(cx) - 2
	text := s.Text
	if s.TextFunc != nil {
		text = ""
	}
	trigger := append(menuLeading(cx, s.Icon, nil),
		core.Text{Content: text, ContentFunc: s.TextFunc, MaxLines: 1, Style: TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}).WithColor(core.ColorText)},
		core.Icon{SVGFunc: lucide.ChevronRight, Style: core.Style{Width: core.Pt(chevron), Height: core.Pt(chevron)}.WithColor(core.ColorTextMuted)})
	return base.Submenu{Disabled: s.Disabled, Style: style, StyleFunc: look, Trigger: core.Group(trigger),
		Back: core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
			Children: []core.Node{core.Icon{SVGFunc: lucide.ChevronLeft, Style: core.Style{Width: core.Pt(chevron), Height: core.Pt(chevron)}.WithColor(core.ColorTextMuted)},
				core.Text{Content: s.Back, MaxLines: 1, Style: TypeLabel.WithColor(core.ColorTextMuted)}}},
		BackStyle: style, Children: s.Children, Key: s.Key, Label: text, LabelFunc: s.TextFunc, TestID: s.TestID}
}
