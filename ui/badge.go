package ui

import "github.com/nsgo-dev/nsgo/core"

// BadgeVariant is a Badge's look.
type BadgeVariant uint8

const (
	// BadgeNeutral is the bordered surface. It is the default.
	BadgeNeutral BadgeVariant = iota
	// BadgeAccent tints the capsule with the accent.
	BadgeAccent
	// BadgeSuccess tints the capsule with the success color.
	BadgeSuccess
	// BadgeWarn tints the capsule with the warning color.
	BadgeWarn
	// BadgeDanger tints the capsule with the danger color.
	BadgeDanger
)

// tint is the color a variant tints the capsule with, and false for a
// variant with none.
func (v BadgeVariant) tint() (core.Color, bool) {
	switch v {
	case BadgeAccent:
		return core.ColorAccent, true
	case BadgeSuccess:
		return core.ColorSuccess, true
	case BadgeWarn:
		return core.ColorWarning, true
	case BadgeDanger:
		return core.ColorDanger, true
	}
	return 0, false
}

// A tinted badge's text leans to the text's color, and its rim to the page's.
func (v BadgeVariant) boxStyle() core.Style {
	if tint, ok := v.tint(); ok {
		return core.Style{Background: Mix(core.ColorBackground, tint, 0.12), BorderColor: Mix(core.ColorBackground, tint, 0.3)}
	}
	return core.Style{Background: core.ColorSurface, BorderColor: core.ColorBorder}
}

func (v BadgeVariant) textColor() core.Color {
	if tint, ok := v.tint(); ok {
		return Mix(tint, core.ColorText, 0.3)
	}
	return core.ColorText
}

// Badge is a small label in a capsule: Text, or what TextFunc returns, in Variant, or the one VariantFunc returns. Style is merged over the capsule's, its colors included, and TestID names the capsule for tests.
type Badge struct {
	Text        string
	TextFunc    func() string
	Variant     BadgeVariant
	VariantFunc func() BadgeVariant
	Style       core.Style
	TestID      string
}

// Render implements core.Node.
func (b Badge) Render(_ *core.Scope) core.Node {
	txt, txtFn := textPair(b.Text, b.TextFunc)
	base := core.Style{Padding: core.Symmetric(2, 8), AlignSelf: core.AlignStart, CornerRadius: 12, JustifyContent: core.JustifyCenter, BorderWidth: 1}
	textStyle := core.Style{FontSize: 11, FontWeight: Medium}
	if b.VariantFunc == nil {
		return core.View{
			TestID: b.TestID,
			Style:  base.Merge(b.Variant.boxStyle()).Merge(b.Style),
			Children: []core.Node{core.Text{
				Content:     txt,
				ContentFunc: txtFn,
				Style:       textStyle.Merge(core.Style{Color: b.Variant.textColor()}),
			}},
		}
	}
	return core.View{
		TestID: b.TestID,
		Style:  base.Merge(b.Style),
		StyleFunc: func() core.Style {
			return b.VariantFunc().boxStyle().Merge(b.Style)
		},
		Children: []core.Node{core.Text{
			Content:     txt,
			ContentFunc: txtFn,
			Style:       textStyle,
			StyleFunc:   func() core.Style { return core.Style{Color: b.VariantFunc().textColor()} },
		}},
	}
}
