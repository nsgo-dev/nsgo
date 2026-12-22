package base

import "github.com/nsgo-dev/nsgo/core"

// LinkOpenWith is how a Link opens its Href.
type LinkOpenWith uint8

const (
	// LinkOpenSystem opens a URL outside the app (core.Scope.OpenURL) when
	// core.CheckLinkURL accepts it: http, https, mailto, tel, the app's
	// nsgo.yaml url_schemes, and any LinkSchemes. Relative paths and other
	// schemes are only reported to OnOpen.
	LinkOpenSystem LinkOpenWith = iota
	// LinkOpenApp opens nothing: OnOpen is how it opens.
	LinkOpenApp
)

// Link is content that goes somewhere when pressed, with the link role and
// no look of its own. In a Toolbar it is one of its items.
type Link struct {
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid func() bool
	// Href is where it goes, a URL or a path of the app's, shown only by
	// LinkHint.
	Href     string
	HrefFunc func() string
	// Title, when set, is shown above where it goes in its hint.
	Title     string
	TitleFunc func() string
	// LinkHint, when set, draws the hint of where it goes that shows while
	// the pointer rests on it, or the keyboard's focus is on it, as its
	// Tooltip; Tooltip, when set, shows in its place.
	LinkHint func(LinkHint) core.Node
	// OpenWith says who opens Href on a press; OnOpen hears it either way.
	OpenWith LinkOpenWith
	// LinkSchemes are additional URL schemes LinkOpenSystem opens beyond
	// http, https, mailto, tel, and the app's url_schemes.
	LinkSchemes []string
	Disabled    func() bool
	// OnOpen hears it open its Href, before OnPress.
	OnOpen func(href string)
	// OnPress hears the press, after it opened its Href.
	OnPress   func(core.PressEvent)
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	Label     string
	Hint      string
	TestID    string
	// HitSlop and HitSlopFunc are how far outside it presses count.
	HitSlop     core.Edges
	HitSlopFunc func() core.Edges
	// OnLayout, OnFocusIn, OnFocusOut and Tooltip are its view's, as a core.View's.
	OnLayout              func(core.Bounds)
	OnFocusIn, OnFocusOut func()
	Tooltip               core.Node
}

// Render implements core.Node.
func (l Link) Render(cx *core.Scope) core.Node {
	href := func() string {
		if l.HrefFunc != nil {
			return core.Untracked(cx, l.HrefFunc)
		}
		return l.Href
	}
	tip := l.Tooltip
	if tip == nil {
		tip = linkHintTooltip(l.LinkHint, func() string {
			if l.HrefFunc != nil {
				return l.HrefFunc()
			}
			return l.Href
		}, func() string {
			if l.TitleFunc != nil {
				return l.TitleFunc()
			}
			return l.Title
		})
	}
	v := core.View{Class: l.Class, Style: l.Style, StyleFunc: l.StyleFunc, Role: core.RoleLink, Label: l.Label, Hint: l.Hint, TestID: l.TestID, OnLayout: l.OnLayout, OnFocusIn: l.OnFocusIn, OnFocusOut: l.OnFocusOut, Tooltip: tip,
		Web:     core.WebViewProps{Href: l.Href, HrefFunc: l.HrefFunc},
		HitSlop: l.HitSlop, HitSlopFunc: l.HitSlopFunc, Disabled: l.Disabled, Invalid: l.Invalid, Children: l.Children,
		OnPress: func(e core.PressEvent) {
			if to := href(); to != "" {
				if l.OnOpen != nil {
					l.OnOpen(to)
				}
				if l.OpenWith == LinkOpenSystem && core.CheckLinkURL(to, l.LinkSchemes...) == nil {
					cx.OpenURL(to, nil)
				}
			}
			if l.OnPress != nil {
				l.OnPress(e)
			}
		}}
	return barItem(cx, v, nil)
}
