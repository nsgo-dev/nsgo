package richeditor

import (
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Toolbar is richeditor.Toolbar in ui.Toolbar's look, with nothing behind it in
// a View's BubbleMenu, whose surface it is on. ToolbarButtons go in it, among
// ui.ToolbarGroups, ui.ToolbarSeparators and other controls. Style and
// StyleFunc merge over ui's.
type Toolbar richeditor.Toolbar

var inBubbleMenu = core.NewKey("ui.richeditor.bubbleMenu", false)

// Render implements core.Node.
func (t Toolbar) Render(cx *core.Scope) core.Node {
	style := ui.ToolbarStyle()
	if inBubbleMenu.Use(cx) {
		style.Background, style.CornerRadius, style.Padding = 0, 0, core.Edges{}
	}
	out := richeditor.Toolbar(t)
	out.Style = style.Merge(t.Style)
	return out
}

// ToolbarButton is richeditor.ToolbarButton as a ui.IconButton: filled while
// Active says so, faded while its command cannot apply, its label the tooltip.
// For a button drawn otherwise, use richeditor.ToolbarButton's Draw.
type ToolbarButton struct {
	// Command, Args, Run, Active, ActiveFunc and Disabled are
	// richeditor.ToolbarButton's.
	Command    string
	Args       richeditor.Attrs
	Run        richeditor.Command
	Active     string
	ActiveFunc func(s *richeditor.Session) bool
	Disabled   func() bool
	// Icon, Label, LabelFunc, Shortcut and Style are ui.IconButton's.
	Icon      func() *core.SVG
	Label     string
	LabelFunc func() string
	Shortcut  string
	Style     core.Style
	TestID    string
}

// Render implements core.Node.
func (b ToolbarButton) Render(*core.Scope) core.Node {
	return richeditor.ToolbarButton{Command: b.Command, Args: b.Args, Run: b.Run, Active: b.Active, ActiveFunc: b.ActiveFunc, Disabled: b.Disabled,
		Draw: func(_ *core.Scope, p richeditor.ToolbarButtonProps) core.Node {
			return ui.IconButton{Icon: b.Icon, Label: b.Label, LabelFunc: b.LabelFunc, Shortcut: b.Shortcut, Style: b.Style, TestID: b.TestID,
				Selected: p.Active, Disabled: p.Disabled, OnPress: p.OnPress}
		}}
}
