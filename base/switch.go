package base

import "github.com/nsgo-dev/nsgo/core"

// Switch is on or off and takes effect at once, as a setting. Its parts
// are a track and a thumb inside it, then its children, the label.
type Switch struct {
	// Ref and LabelledBy are the control view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Checked  func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of
	// Checked's.
	OnChange func(checked bool)

	Class          string
	Style          core.Style
	StyleFunc      func() core.Style
	TrackClass     string
	TrackStyle     core.Style
	TrackStyleFunc func() core.Style
	ThumbClass     string
	ThumbStyle     core.Style
	ThumbStyleFunc func() core.Style
	// Thumb is optional content inside the thumb view, such as a check mark
	// that travels with it.
	Thumb     core.Node
	Children  []core.Node
	Label     string
	LabelFunc func() string
	Hint      string
	TestID    string
	// HitSlop is how far outside the switch presses count.
	HitSlop core.Edges
	// OnLayout, OnFocusIn, OnFocusOut and Tooltip are its view's, as a core.View's.
	OnLayout              func(core.Bounds)
	OnFocusIn, OnFocusOut func()
	Tooltip               core.Node
}

// Render implements core.Node.
func (s Switch) Render(cx *core.Scope) core.Node {
	hovered := core.NewSignal(cx, false)
	shows := func() core.PartStates {
		return core.PartStates{Checked: is(s.Checked), Disabled: is(s.Disabled), Invalid: is(s.Invalid), Hovered: hovered.Get()}
	}
	thumb := core.View{Class: s.ThumbClass, Style: s.ThumbStyle, StyleFunc: s.ThumbStyleFunc, PartStates: shows}
	if s.Thumb != nil {
		thumb.Children = []core.Node{s.Thumb}
	}
	track := core.View{Class: s.TrackClass, Style: s.TrackStyle, StyleFunc: s.TrackStyleFunc, PartStates: shows,
		Children: []core.Node{thumb}}
	return core.View{Class: s.Class, Style: s.Style, StyleFunc: s.StyleFunc, Ref: s.Ref, LabelledBy: s.LabelledBy, Role: core.RoleSwitch, Label: s.Label, LabelFunc: s.LabelFunc, Hint: s.Hint, TestID: s.TestID, OnLayout: s.OnLayout, OnFocusIn: s.OnFocusIn, OnFocusOut: s.OnFocusOut, Tooltip: s.Tooltip, HitSlop: s.HitSlop,
		Disabled: s.Disabled, Invalid: s.Invalid, Checked: s.Checked,
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress: func(core.PressEvent) {
			if s.OnChange != nil {
				s.OnChange(!is(s.Checked))
			}
		},
		Children: append([]core.Node{track}, s.Children...)}
}
