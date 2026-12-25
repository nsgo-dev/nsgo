package main

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// The look the demos share: examples/gallery's, which is package ui's, written on base and the theme's colors. A mini program's package has no room for ui, whose buttons link an SVG parser for their spinners, so this example styles base's components the way ui does.

// Metrics, as ui's.
const (
	radiusCard    core.Points = 12
	radiusControl core.Points = 8
	radiusFull    core.Points = 9999
	controlHeight core.Points = 36
)

const (
	regular  = core.FontWeightNormal
	medium   = core.FontWeightMedium
	semibold = core.FontWeightSemibold
	bold     = core.FontWeightBold
)

// Theme roles ui adds to core.DefaultTheme's Palette.Colors.
var (
	colorInset       = core.ThemeColor("inset")
	colorRaised      = core.ThemeColor("raised")
	colorField       = core.ThemeColor("field")
	colorFieldBorder = core.ThemeColor("fieldBorder")
	colorLine        = core.ThemeColor("line")
	colorFaint       = core.ThemeColor("faint")
	colorAccentFill  = core.ThemeColor("accentFill")
	colorTrack       = core.ThemeColor("track")
	colorKnob        = core.ThemeColor("knob")
)

// tint is c faded for a fill behind text.
func tint(c core.Color) core.Color { return c.Faded(0.14) }

// text is a line of content in size and weight, colored by color.
func text(content string, size core.Points, weight core.FontWeight, color core.Color) core.Text {
	return core.Text{Content: content, Style: core.Style{FontSize: size, FontWeight: weight, Color: color}}
}

// textf is a line whose content follows fn.
func textf(fn func() string, size core.Points, weight core.FontWeight, color core.Color) core.Text {
	t := text("", size, weight, color)
	t.ContentFunc = fn
	return t
}

// card is a demo's titled card: a bold title and a quieter note on the page, then a surface of the children.
func card(title, note string, children ...core.Node) core.Node {
	heading := text(title, 13, bold, core.ColorText)
	heading.Role = core.RoleHeader
	head := []core.Node{heading}
	if note != "" {
		n := text(note, 12, regular, core.ColorTextMuted)
		n.MaxLines = 2
		head = append(head, n)
	}
	return core.View{TestID: "card-" + title, Style: core.Style{Gap: 8}, Children: []core.Node{
		core.VStack(core.Style{Gap: 2, Padding: core.Symmetric(0, 2)}, head...),
		core.VStack(core.Style{Gap: 12, Padding: core.All(14), CornerRadius: radiusCard, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1, Background: core.ColorSurface, BorderColor: core.ColorBorder}, children...),
	}}
}

// cards is a demo's page: its cards in one column, scrolling.
func cards(nodes []core.Node) core.Node {
	return core.Scroll{TestID: "demo-scroll", Style: fillPage, Children: []core.Node{
		core.VStack(core.Style{Padding: core.Edges{Top: 12, Right: 12, Bottom: 32, Left: 12}, Gap: 20}, nodes...),
	}}
}

// row lays its children out in a row that wraps.
func row(children ...core.Node) core.Node {
	return core.HStack(core.Style{Wrap: core.Wrap, Gap: 8}, children...)
}

// value is a quiet line that follows fn, for what a control changed.
func value(id string, fn func() string) core.Node {
	t := textf(fn, 13, regular, core.ColorTextMuted)
	t.TestID = id
	return t
}

// variant is a button's look, as ui.ButtonVariant's.
type variant uint8

const (
	primary variant = iota
	secondary
	outline
	ghost
)

// button is base.Button in ui's look: Text on a fill of v's, Disabled faded.
type button struct {
	Text     string
	Variant  variant
	Small    bool
	Disabled func() bool
	OnPress  func()
	TestID   string
}

// Render implements core.Node.
func (b button) Render(*core.Scope) core.Node {
	height, inset, size := controlHeight, core.Points(14), core.Points(14)
	if b.Small {
		height, inset, size = 28, 10, 13
	}
	var rest, held, rim, ink core.Color
	switch b.Variant {
	case secondary:
		rest, held, rim, ink = core.ColorText.Faded(0.08), core.ColorText.Faded(0.14), core.Transparent, core.ColorText
	case outline:
		rest, held, rim, ink = core.Transparent, core.ColorSurfacePressed, colorFieldBorder, core.ColorText
	case ghost:
		rest, held, rim, ink = core.Transparent, core.ColorSurfacePressed, core.Transparent, core.ColorText
	default:
		rest, held, rim, ink = colorAccentFill, colorAccentFill.Faded(0.85), core.Transparent, core.ColorAccentText
	}
	return base.Button{Label: b.Text, TestID: b.TestID, Disabled: b.Disabled, OnPress: func(core.PressEvent) {
		if b.OnPress != nil {
			b.OnPress()
		}
	},
		Style: core.Style{Height: core.Pt(height), Padding: core.Symmetric(0, inset), CornerRadius: radiusControl, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1,
			Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Background: rest, BorderColor: rim, Active: &core.Style{Background: held}, Disabled: &core.Style{Opacity: core.Alpha(0.4)}},
		Children: []core.Node{text(b.Text, size, medium, ink)}}
}

// badge is a capsule of text tinted by color, or bordered when color is 0.
func badge(label string, color core.Color) core.Node {
	ink, bg, rim := color, tint(color), core.Transparent
	if color == 0 {
		ink, bg, rim = core.ColorText, core.ColorSurface, core.ColorBorder
	}
	return core.VStack(core.Style{Padding: core.Symmetric(2, 8), CornerRadius: radiusFull, BorderWidth: 1, Background: bg, BorderColor: rim},
		text(label, 12, medium, ink))
}

// times says how many times something was done: none when n is 0, else verb once or n times.
func times(verb, none string, n int) string {
	switch n {
	case 0:
		return none
	case 1:
		return verb + " once"
	}
	return verb + " " + itoa(n) + " times"
}

// itoa formats an integer.
func itoa(n int) string { return strconv.Itoa(n) }

// fillPage grows to fill its container.
var fillPage = core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), MinWidth: core.Pt(0)}
