package ui

import "github.com/nsgo-dev/nsgo/core"

// GlassVariant is a Glass's look.
type GlassVariant uint8

const (
	// GlassRegular frosts what is behind. It is the default.
	GlassRegular GlassVariant = iota
	// GlassClear barely blurs what is behind, for glass over media.
	GlassClear
)

// GlassTuning tunes the imitation of Liquid Glass that Windows and the web
// draw, the system's glass drawing its own: Blur is how much what is
// behind blurs, Bezel how far in from the edge the lens bends it,
// Refraction how far it moves it at the edge, as a multiple of the bezel,
// and Rim the rim light's strength, from 0 to 1. Zero leaves each to the
// default the glass's size gives it.
type GlassTuning struct {
	Blur, Bezel     core.Points
	Refraction, Rim float32
}

// Glass is a surface of Liquid Glass that holds Children, alike on every
// platform: the system's glass on macOS and iOS 26, NSGo's imitation of it
// on Windows and the web, and elsewhere a blur of what is behind under the
// page's color, rimmed. Variant, or what VariantFunc returns, picks its
// look; Interactive, or what InteractiveFunc returns, turns on the
// system's press response (macOS 27 and iOS 26); Tuning, or what
// TuningFunc returns, tunes the imitation. Style and StyleFunc are merged
// over the surface's, its size, corners and layout included, and TestID
// names it for tests.
type Glass struct {
	Variant         GlassVariant
	VariantFunc     func() GlassVariant
	Interactive     bool
	InteractiveFunc func() bool
	Tuning          GlassTuning
	TuningFunc      func() GlassTuning
	TestID          string
	Style           core.Style
	StyleFunc       func() core.Style
	Children        []core.Node
}

// Render implements core.Node.
func (g Glass) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	variant := g.VariantFunc
	if variant == nil {
		variant = func() GlassVariant { return g.Variant }
	}
	interactive := g.InteractiveFunc
	if interactive == nil {
		interactive = func() bool { return g.Interactive }
	}
	tuning := g.TuningFunc
	if tuning == nil {
		tuning = func() GlassTuning { return g.Tuning }
	}
	return core.View{TestID: g.TestID, StyleFunc: func() core.Style {
		kind := core.GlassRegular
		if variant() == GlassClear {
			kind = core.GlassClear
		}
		t := tuning()
		s := core.Style{CornerRadius: RadiusCard, BackdropFilters: []core.Filter{core.Blur(20)},
			Glass: core.Glass{Kind: kind, Interactive: interactive(), Blur: t.Blur, Bezel: t.Bezel, Refraction: t.Refraction, Rim: t.Rim}}
		if !drawsGlass(cx.Env()) {
			// The blur stands in for the glass: the page's color over it, rimmed.
			s.Background, s.BorderWidth, s.BorderColor = Alpha(colors.Background(), 0.7), 1, colors.Border()
			if variant() == GlassClear {
				s.Background = Alpha(colors.Background(), 0.25)
			}
		}
		s = s.Merge(g.Style)
		if g.StyleFunc != nil {
			s = s.Merge(g.StyleFunc())
		}
		return s
	}, Children: g.Children}
}

// drawsGlass reports whether env's platform draws Liquid Glass: the
// system's on macOS and iOS 26, or the imitation on Windows and the web,
// which a page running as another system is too.
func drawsGlass(env *core.Env) bool {
	if env.Simulated() {
		return true
	}
	switch env.OS() {
	case core.OSWindows, core.OSWeb:
		return true
	case core.OSMacOS, core.OSIOS:
		return env.Idiom() != core.IdiomWatch && env.OSVersion().AtLeast(26, 0)
	}
	return false
}
