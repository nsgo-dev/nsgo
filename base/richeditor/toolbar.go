package richeditor

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Toolbar is a base.Toolbar of controls for an editor: its ToolbarButtons
// follow Editor's session and run its commands, and base's ToolbarGroups,
// ToolbarSeparators and other controls go among them. It has no look.
type Toolbar struct {
	// Editor is the session its buttons follow, nil in a View's BubbleMenu
	// for the view's.
	Editor *Session
	// Axis and Disabled are base.Toolbar's.
	Axis      base.Axis
	Disabled  func() bool
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	Label     string
	TestID    string
}

// Render implements core.Node.
func (t Toolbar) Render(cx *core.Scope) core.Node {
	if t.Editor != nil {
		followSession(cx, t.Editor)
	}
	return base.Toolbar{Axis: t.Axis, Disabled: t.Disabled, Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Children: t.Children, Label: t.Label, TestID: t.TestID}
}

// ToolbarButton is a button of a Toolbar for one command. It is disabled
// while the command cannot apply or the editor is read-only, and a press
// runs the command and gives the keyboard back to the editor.
type ToolbarButton struct {
	// Command is the named command it runs with Args; Run, when set, is the
	// command in its place.
	Command string
	Args    Attrs
	Run     Command
	// Active names the mark or node, with Args as its attributes, that makes
	// the button a toggle, pressed while the selection is in one. ActiveFunc,
	// when set, says so in its place, asked again after each change.
	Active     string
	ActiveFunc func(s *Session) bool
	// Disabled disables it, whatever the command says.
	Disabled func() bool
	// Class, Style and Children are the look and content of its own button.
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	Label     string
	LabelFunc func() string
	Tooltip   core.Node
	TestID    string
	// Draw, when set, draws a control of the app's in place of its own
	// button, which goes by p alone: Class to TestID are then unused.
	Draw func(cx *core.Scope, p ToolbarButtonProps) core.Node
}

// ToolbarButtonProps is what the control of a ToolbarButton follows and does.
type ToolbarButtonProps struct {
	// Active is nil for a button that is no toggle.
	Active   func() bool
	Disabled func() bool
	OnPress  func()
}

// Render implements core.Node.
func (b ToolbarButton) Render(cx *core.Scope) core.Node {
	p := b.props(cx)
	if b.Draw != nil {
		return b.Draw(cx, p)
	}
	if p.Active != nil {
		return base.Toggle{Pressed: p.Active, Disabled: p.Disabled, OnChange: func(bool) { p.OnPress() }, Class: b.Class, Style: b.Style, StyleFunc: b.StyleFunc,
			Children: b.Children, Label: b.Label, LabelFunc: b.LabelFunc, Tooltip: b.Tooltip, TestID: b.TestID}
	}
	return base.Button{Disabled: p.Disabled, OnPress: func(core.PressEvent) { p.OnPress() }, Class: b.Class, Style: b.Style, StyleFunc: b.StyleFunc,
		Children: b.Children, Label: b.Label, LabelFunc: b.LabelFunc, Tooltip: b.Tooltip, TestID: b.TestID}
}

func (b ToolbarButton) props(cx *core.Scope) ToolbarButtonProps {
	followed := sessionKey.Use(cx)
	if followed == nil {
		return ToolbarButtonProps{Disabled: func() bool { return true }, OnPress: func() {}}
	}
	s := followed.session
	command := func() Command {
		if b.Run != nil {
			return b.Run
		}
		return s.Command(b.Command, b.Args)
	}
	can := core.NewMemo(cx, func() bool {
		followed.rev.Get()
		c := command()
		return s.Editable() && c != nil && s.Can(c)
	})
	p := ToolbarButtonProps{
		Disabled: func() bool { return !can.Get() || b.Disabled != nil && b.Disabled() },
		OnPress: func() {
			if c := command(); c != nil {
				s.Run(c)
			}
			s.Focus()
		},
	}
	active := b.ActiveFunc
	if active == nil && b.Active != "" {
		active = func(s *Session) bool { return s.IsActive(b.Active, b.Args) }
	}
	if active != nil {
		p.Active = core.NewMemo(cx, func() bool {
			followed.rev.Get()
			return active(s)
		}).Get
	}
	return p
}

// followedSession is the session the toolbar buttons under a scope follow,
// rev counting its changes.
type followedSession struct {
	session *Session
	rev     *core.Signal[int]
}

var sessionKey = core.NewKey[*followedSession]("richeditor.session", nil)

// followSession makes s the session of the toolbar buttons under cx.
func followSession(cx *core.Scope, s *Session) {
	rev := core.NewSignal(cx, 0)
	cx.Cleanup(s.Subscribe(func(*State, []*Transaction) { rev.Update(func(n int) int { return n + 1 }) }))
	sessionKey.Provide(cx, &followedSession{session: s, rev: rev})
}
