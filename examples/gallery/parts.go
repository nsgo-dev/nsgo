package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// The parts the gallery's demos share, in ui's look.

// Note is a quiet line of explanation under a demo: Text, or what
// TextFunc returns.
type Note struct {
	Text     string
	TextFunc func() string
}

// Render implements core.Node.
func (n Note) Render(*core.Scope) core.Node {
	t := core.Label(n.Text)
	if n.TextFunc != nil {
		t = core.Label(n.TextFunc)
	}
	return t.Size(12).LineHeight(17).Color(core.ColorTextMuted)
}

// Code is a monospaced line, for API names and values.
type Code struct{ Text string }

// Render implements core.Node.
func (c Code) Render(*core.Scope) core.Node {
	return core.Label(c.Text).Size(12).FontFamily(ui.Mono).Color(ui.ColorCode)
}

// Inset is the recessed surface inside a card.
type Inset struct {
	Gap      core.Points
	Children []core.Node
}

// Render implements core.Node.
func (in Inset) Render(*core.Scope) core.Node {
	return core.VStack().Bg(ui.ColorInset).RoundedContinuous(ui.RadiusInset).Padding(12).Gap(in.Gap).
		Add(in.Children...)
}

// panelMotion eases a pressable panel between its states.
var panelMotion = core.Transition{Duration: 120 * time.Millisecond, Easing: core.EaseOut,
	Properties: core.TransitionBackground | core.TransitionBorder}

// Panel is a card: Head on the page, then the
// surface with the Children and the Footer after a hairline. Flush lays
// the children edge to edge, clipped to the surface's inner corners. OnPress
// makes the surface a button named Label.
type Panel struct {
	Head     core.Node
	Flush    bool
	Children []core.Node
	Footer   []core.Node
	OnPress  func()
	Label    string
	TestID   string
	// Style merges over the surface's.
	Style core.Style
}

// Render implements core.Node.
func (p Panel) Render(*core.Scope) core.Node {
	const inner = ui.RadiusCard - 1
	surface := core.VStack().Bg(core.ColorSurface).RoundedContinuous(ui.RadiusCard).Border(1, core.ColorBorder)
	if len(p.Children) > 0 {
		body := core.VStack()
		if p.Flush {
			r := core.Corners{TopLeft: inner, TopRight: inner}
			if len(p.Footer) == 0 {
				r.BottomLeft, r.BottomRight = inner, inner
			}
			body.Clip().With(core.Style{CornerRadii: r, BorderCurve: core.BorderCurveContinuous})
		} else {
			body.Gap(12).Padding(14)
		}
		surface.Add(body.Add(p.Children...))
	}
	if len(p.Footer) > 0 {
		footer := core.VStack().Gap(6).Padding(10, 14)
		if len(p.Children) > 0 {
			footer.BorderTop(1, ui.ColorLine)
		}
		surface.Add(footer.Add(p.Footer...))
	}
	if p.OnPress != nil {
		surface.WithRole(core.RoleButton).WithLabel(p.Label).
			WithOnPress(func(core.PressEvent) { p.OnPress() }).
			Hover(core.Style{}.WithBorderColor(ui.ColorFieldBorder)).
			Active(core.Style{}.WithBg(ui.ColorRaised)).
			FocusVisible(core.Style{OutlineWidth: 2, OutlineOffset: 2}.WithOutlineColor(ui.ColorInfo)).
			With(core.Style{Transition: panelMotion})
	}
	surface.With(p.Style)
	if p.Head == nil {
		return surface.WithTestID(p.TestID)
	}
	return core.VStack(p.Head, surface).Gap(8).WithTestID(p.TestID)
}

// Card is a demo's titled card: a bold Title with a Description, then
// Actions, above a panel of the Children and an optional Footer. UIOnly
// marks a component package base has no form of.
type Card struct {
	Title       string
	Description string
	UIOnly      bool
	Actions     []core.Node
	Children    []core.Node
	Footer      []core.Node
	// Flush lays the children edge to edge.
	Flush bool
	// OnPress makes the panel a button named Label, else Title.
	OnPress func()
	Label   string
	TestID  string
	// Style merges over the panel's.
	Style core.Style
}

// Render implements core.Node.
func (c Card) Render(cx *core.Scope) core.Node {
	var head core.Node
	if c.Title != "" {
		titles := core.VStack().Grow().Gap(2).Add(
			core.Label(c.Title).Size(13).Bold().Color(core.ColorText).WithRole(core.RoleHeader),
		)
		if c.Description != "" {
			titles.Add(core.Label(c.Description).Size(12).Color(core.ColorTextMuted).Lines(2))
		}
		row := core.HStack().AlignEnd().Gap(10).Padding(0, 2).Add(titles)
		if c.UIOnly {
			row.Add(core.VStack(ui.Badge{Text: locales.For(cx).UiOnly(), Variant: ui.BadgeNeutral}).
				NoShrink().WithTestID("ui-only-" + c.Title))
		}
		head = row.Add(c.Actions...)
	}
	label := c.Label
	if label == "" {
		label = c.Title
	}
	return Panel{TestID: c.TestID, Head: head, Flush: c.Flush, Children: c.Children, Footer: c.Footer, Style: c.Style, OnPress: c.OnPress, Label: label}
}

// Appear fades and lifts its content in once mounted; Index staggers
// siblings, 40 ms apart, and Flex lets it grow and shrink.
type Appear struct {
	Index    int
	Flex     bool
	Children []core.Node
}

// Render implements core.Node.
func (a Appear) Render(cx *core.Scope) core.Node {
	t := core.NewAnimatedValue(cx, 0)
	c := ui.EnterTiming
	c.Delay = time.Duration(min(8, a.Index)) * 40 * time.Millisecond
	ui.Timing(cx, t, 1, c)
	v := core.VStack(a.Children...).With(core.Style{Animated: &core.AnimatedStyle{Opacity: t, TranslateY: ui.Lerp(t, 14, 0)}})
	if a.Flex {
		v.Grow().MinWidth(0).MinHeight(0)
	}
	return v
}

// IconTile is a rounded tile Size points square around an icon.
type IconTile struct {
	Icon func() *core.SVG
	Size core.Points
}

// Render implements core.Node.
func (t IconTile) Render(*core.Scope) core.Node {
	var svg *core.SVG
	if t.Icon != nil {
		svg = t.Icon()
	}
	return core.VStack().Size(t.Size, t.Size).RoundedContinuous(t.Size*0.25).
		Border(1, core.ColorBorder).Bg(ui.ColorRaised).Center().
		Add(core.Glyph(svg).Size(t.Size * 0.5).Color(core.ColorAccent))
}

// Section is a titled card of controls, the demos' sections: a bold
// heading with a quieter Note, or what NoteFunc returns, after it.
type Section struct {
	Title    string
	Note     string
	NoteFunc func() string
	Children []core.Node
}

// Render implements core.Node.
func (s Section) Render(*core.Scope) core.Node {
	note := core.Label(s.Note)
	if s.NoteFunc != nil {
		note = core.Label(s.NoteFunc)
	}
	head := core.HStack(
		core.Label(s.Title).Size(13).Bold().Color(core.ColorText).Grow().WithRole(core.RoleHeader),
		note.Size(12).Color(ui.ColorFaint),
	).AlignBaseline().Gap(8).Padding(0, 2)
	return Panel{TestID: "section-" + s.Title, Head: head, Children: s.Children}
}

// Caption is a Label, or what LabelFunc returns, on the left and a
// quieter Note on the right.
type Caption struct {
	Label     string
	LabelFunc func() string
	Note      func() string
}

// Render implements core.Node.
func (c Caption) Render(*core.Scope) core.Node {
	l := core.Label(c.Label)
	if c.LabelFunc != nil {
		l = core.Label(c.LabelFunc)
	}
	l.Size(13).Color(core.ColorTextMuted)
	if c.Note == nil && c.LabelFunc != nil {
		return l
	}
	row := core.HStack().AlignBaseline().Gap(8).Add(l.Grow())
	if c.Note != nil {
		row.Add(core.Label(c.Note).Size(12).Color(ui.ColorFaint))
	}
	return row
}

// Figure is a large figure with a Unit and a Note in its Tone after it.
type Figure struct {
	Value func() string
	Unit  string
	Note  func() string
	Tone  Tone
}

// Render implements core.Node.
func (f Figure) Render(cx *core.Scope) core.Node {
	spans := []core.Span{{ContentFunc: f.Value}}
	if f.Unit != "" {
		spans = append(spans, core.Span{Content: " " + f.Unit, Style: core.Style{FontSize: 17, FontWeight: ui.Regular}.WithColor(core.ColorTextMuted)})
	}
	if f.Note != nil {
		spans = append(spans, core.Span{ContentFunc: func() string { return " " + f.Note() }, Style: core.Style{FontSize: 15, FontWeight: ui.Medium},
			StyleFunc: ui.Colored(f.Tone.Shade(cx))})
	}
	return core.Text{Spans: spans, Style: core.Style{FontSize: 32, FontWeight: ui.Semibold, LetterSpacing: -0.5}.WithColor(core.ColorText)}
}

// Stat is a label above a value in its Tone, for grids of figures.
type Stat struct {
	Label string
	Value func() string
	Tone  Tone
	Width core.Length
}

// Render implements core.Node.
func (s Stat) Render(cx *core.Scope) core.Node {
	return core.VStack().Gap(3).Padding(4, 0).With(core.Style{Width: s.Width}).Add(
		core.Label(s.Label).Size(12).Color(core.ColorTextMuted),
		ui.Textf(s.Value, 14, ui.Medium, s.Tone.Foreground(cx)),
	)
}

// Legend is a colored square and a label with an optional value, for
// chart legends.
type Legend struct {
	Color func() core.Color
	Label string
	Value func() string
}

// Render implements core.Node.
func (l Legend) Render(*core.Scope) core.Node {
	spans := []core.Span{{Content: l.Label}}
	if l.Value != nil {
		spans = append(spans, core.Span{ContentFunc: func() string { return " " + l.Value() }, Style: core.Style{}.WithColor(core.ColorText)})
	}
	return core.HStack(
		core.VStack().Size(9, 9).Rounded(2.5).WithStyleFunc(ui.Filled(l.Color)),
		core.Text{Spans: spans, Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)},
	).Gap(6)
}

// Row is a row inside an inset, with a hairline above all but the First.
type Row struct {
	First    bool
	OnPress  func()
	Children []core.Node
}

// Render implements core.Node.
func (r Row) Render(*core.Scope) core.Node {
	v := core.HStack(r.Children...).MinHeight(ui.RowHeight).Gap(10)
	if !r.First {
		v.BorderTop(1, ui.ColorLine)
	}
	if r.OnPress != nil {
		v.WithOnPress(func(core.PressEvent) { r.OnPress() })
	}
	return v
}

// Hint is instructions for the device's input: touch on phones and
// tablets, pointer on desktops.
func Hint(cx *core.Scope, touch, pointer string) string {
	if cx.Env().Desktop() {
		return pointer
	}
	return touch
}

// BindRefresh is desktops' way to refresh what phones pull down: Ctrl+R /
// Cmd+R calls refresh while the calling component shows. Browsers keep
// the key to reload the page. It returns the key's label, or "" where it
// is not bound.
func BindRefresh(cx *core.Scope, refresh func()) string {
	if !desktop.IsAvailable(cx) {
		return ""
	}
	cx.OnKey("mod+r", refresh)
	return cx.KeyLabel("mod+r")
}

// API is the names of the API a demo shows, in small faint code.
type API struct{ Text string }

// Render implements core.Node.
func (a API) Render(*core.Scope) core.Node {
	return core.Label(a.Text).Size(12).FontFamily(ui.Mono).Color(ui.ColorFaint)
}

// APILine is what a demo shows on the left and the API's Names on the
// right.
type APILine struct{ Label, Names string }

// Render implements core.Node.
func (a APILine) Render(*core.Scope) core.Node {
	return core.HStack(
		core.Label(a.Label).Size(13).Color(core.ColorTextMuted).Grow(),
		API{Text: a.Names},
	).AlignBaseline().Gap(8)
}

// SwitchRow is a setting: a Label with its API's Code and a Note under
// it, and a switch at the end.
type SwitchRow struct {
	Label, Code, Note string
	Checked           func() bool
	OnChange          func(bool)
}

// Render implements core.Node.
func (r SwitchRow) Render(*core.Scope) core.Node {
	titles := core.VStack().Grow().Gap(2).Add(core.Label(r.Label).Size(13).Color(core.ColorText))
	if r.Code != "" {
		titles.Add(API{Text: r.Code})
	}
	if r.Note != "" {
		titles.Add(core.Label(r.Note).Size(12).Color(core.ColorTextMuted))
	}
	return core.HStack(titles, ui.Switch{Checked: r.Checked, OnChange: r.OnChange, Label: r.Label}).
		Gap(12).MinHeight(ui.RowHeight)
}

// LinkRow is a row that opens a page: an icon tile, a Title and the
// API's name as its Note, a chevron. Divided draws a hairline above it.
type LinkRow struct {
	Icon        func() *core.SVG
	Title, Note string
	Divided     bool
	OnPress     func()
}

// Render implements core.Node.
func (r LinkRow) Render(*core.Scope) core.Node {
	row := core.VStack().WithRole(core.RoleButton).WithLabel(r.Title).
		WithOnPress(func(core.PressEvent) { r.OnPress() }).
		Add(
			core.HStack().MinHeight(44).Gap(10).Padding(6, 8).Rounded(ui.RadiusControl).Add(
				IconTile{Icon: r.Icon, Size: 28},
				core.VStack().Grow().Gap(2).Add(
					core.Label(r.Title).Size(13).Medium().Color(core.ColorText),
					core.Label(r.Note).Size(12).FontFamily(ui.Mono).Color(ui.ColorFaint).Lines(1),
				),
				core.Glyph(lucide.ChevronRight()).Size(14).Color(ui.ColorFaint),
			),
		)
	if !r.Divided {
		return row
	}
	return core.VStack(row).BorderTop(1, ui.ColorLine)
}
