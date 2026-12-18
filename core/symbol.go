package core

import (
	"reflect"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Symbol is an SF Symbol an Icon shows natively on macOS, iOS, iPadOS,
// tvOS and watchOS, in place of its SVG:
//
//	core.Icon{SVGFunc: lucide.Heart, Symbol: &core.Symbol{Name: "heart.fill"}, Label: "Like"}
//
// Elsewhere, on the web and where the system has no symbol of the name,
// the icon draws its SVG; passed as SVGFunc, an Apple target never parses
// it. SF Symbols may appear only in apps for Apple platforms, so the SVG
// is other artwork, such as Lucide's.
//
// The symbol stands for a character of the text around it: its point
// size is the inherited font size, its weight the font's unless Weight
// sets one, and it is tinted with the inherited text color. Its configured
// image measures it, and in a line of text its baseline sits on the
// line's. A style size scales it to fit the box.
type Symbol struct {
	// Name is the symbol's, as the SF Symbols app shows it: "heart.fill".
	Name string
	// Mode is how its layers take their colors; monochrome by default.
	Mode SymbolMode
	// Colors color its layers: the first colors a monochrome,
	// hierarchical or multicolor symbol (the layers multicolor leaves
	// open), and a palette's layers take one each, the last repeating.
	// Without them it takes the inherited text color.
	Colors []Color
	// Weight is the stroke's weight; the inherited font's when 0.
	Weight FontWeight
	// Scale sizes the symbol against its text: medium by default.
	Scale SymbolScale
	// Value, from 0 to 1, fills a variable symbol's layers (a speaker's
	// waves, a signal's bars) when Variable is set; without it every
	// layer shows.
	Variable bool
	Value    float64
	// Effect plays for as long as it is set, repeating those that end.
	// Ref.PlaySymbolEffect plays one once. A system too old for an effect
	// shows the symbol still.
	Effect SymbolEffect
}

// SymbolMode is how a Symbol's layers take their colors.
type SymbolMode = driver.SymbolMode

const (
	SymbolMonochrome   = driver.SymbolMonochrome
	SymbolHierarchical = driver.SymbolHierarchical
	SymbolPalette      = driver.SymbolPalette
	SymbolMulticolor   = driver.SymbolMulticolor
)

// SymbolScale is a Symbol's size relative to its text.
type SymbolScale = driver.SymbolScale

const (
	SymbolScaleMedium = driver.SymbolScaleMedium
	SymbolScaleSmall  = driver.SymbolScaleSmall
	SymbolScaleLarge  = driver.SymbolScaleLarge
)

// SymbolEffect is a Symbol's animation: Symbol.Effect plays it for as long
// as it is set, Ref.PlaySymbolEffect once. Breathe, rotate and wiggle need
// macOS 15, iOS 18 and tvOS 18; the scales only hold, through Effect.
type SymbolEffect = driver.SymbolEffect

const (
	SymbolNoEffect      = driver.SymbolNoEffect
	SymbolPulse         = driver.SymbolPulse
	SymbolVariableColor = driver.SymbolVariableColor
	SymbolBreathe       = driver.SymbolBreathe
	SymbolRotate        = driver.SymbolRotate
	SymbolBounce        = driver.SymbolBounce
	SymbolWiggle        = driver.SymbolWiggle
	SymbolScaleUp       = driver.SymbolScaleUp
	SymbolScaleDown     = driver.SymbolScaleDown
)

// PlaySymbolEffect plays effect once on the SF Symbol the Icon r names
// shows, as a tap's bounce; an icon drawing its SVG ignores it, as do the
// scales, which only hold.
func (r *Ref) PlaySymbolEffect(effect SymbolEffect) {
	if r.n == nil || r.n.deleted || r.n.native == nil || r.n.native.symbol == nil ||
		effect == SymbolNoEffect || effect == SymbolScaleUp || effect == SymbolScaleDown {
		return
	}
	r.Command("play", effect)
}

// symbolNode is a native symbol's state: what the app asked for, what it
// inherits, and what it measured.
type symbolNode struct {
	platform driver.Symbols
	spec     Symbol
	fontSize Points
	weight   FontWeight
	color    Color
	inherits bool // fontSize, weight and color are resolved
	sent     driver.SymbolConfig
	measured driver.SymbolConfig // the config metrics measure
	metrics  driver.SymbolMetrics
}

// symbols returns the platform's SF Symbols, or nil where it has none.
func (t *Tree) symbols() driver.Symbols {
	s, _ := unwrapPlatform(t.text).(driver.Symbols)
	return s
}

// hasSymbol reports whether the system has a symbol called name.
func (t *Tree) hasSymbol(p driver.Symbols, name string) bool {
	if name == "" {
		return false
	}
	if has, ok := t.rt.symbolNames[name]; ok {
		return has
	}
	_, has := p.MeasureSymbol(driver.SymbolConfig{Name: name, Size: DefaultFontSize, Weight: FontWeightNormal})
	if t.rt.symbolNames == nil {
		t.rt.symbolNames = map[string]bool{}
	}
	t.rt.symbolNames[name] = has
	return has
}

// mountSymbolIcon mounts an Icon with a Symbol on a platform with SF
// Symbols: the native symbol while the system has it, else its SVG.
func (t *Tree) mountSymbolIcon(cx *Scope, parent *node, i Icon, p driver.Symbols) {
	svg := i
	svg.Symbol, svg.SymbolFunc = nil, nil
	if i.SymbolFunc == nil {
		if t.hasSymbol(p, i.Symbol.Name) {
			t.mountNativeSymbol(cx, parent, i, p)
		} else {
			svg.mountIn(t, cx, parent)
		}
		return
	}
	t.mount(cx, parent, Show{
		When: func() bool {
			s := i.SymbolFunc()
			return s != nil && t.hasSymbol(p, s.Name)
		},
		Then: func(cx *Scope) Node { return nativeSymbol(i) },
		Else: func(*Scope) Node { return svg },
	})
}

// nativeSymbol is an Icon whose platform has its symbol.
type nativeSymbol Icon

// Render implements Node.
func (s nativeSymbol) Render(*Scope) Node { return s }

func (s nativeSymbol) mountIn(t *Tree, cx *Scope, parent *node) {
	t.mountNativeSymbol(cx, parent, Icon(s), t.symbols())
}

func (t *Tree) mountNativeSymbol(cx *Scope, parent *node, i Icon, p driver.Symbols) {
	t.enableNative()
	n := t.newNode(driver.KindNative, parent, cx)
	t.setClasses(n, i.Class)
	t.bindStyle(cx, n, i.Style, i.StyleFunc)
	t.setRef(n, i.Ref)
	n.setHandlers(handlers{press: i.OnPress, layout: i.OnLayout})
	n.setProps(driver.ViewProps{Label: i.Label, TestID: i.TestID})
	t.bindIllustrationLabel(cx, n, i.LabelFunc)
	sn := &symbolNode{platform: p}
	n.ownExtra().native = &nativeNode{component: driver.SymbolComponent, symbol: sn}
	if i.SymbolFunc == nil {
		sn.spec = *i.Symbol
		return
	}
	cx.renderEffect(func() {
		if s := i.SymbolFunc(); s != nil {
			sn.spec = *s
		}
		t.updateSymbol(n)
	})
}

// inheritSymbol takes the text style a native symbol inherits.
func (t *Tree) inheritSymbol(n *node, ts driver.TextStyle) {
	sn := n.native.symbol
	weight := ts.Font.Weight
	if weight == 0 {
		weight = FontWeightNormal
	}
	if sn.inherits && sn.fontSize == ts.Font.Size && sn.weight == weight && sn.color == ts.Color {
		return
	}
	sn.inherits, sn.fontSize, sn.weight, sn.color = true, ts.Font.Size, weight, ts.Color
	t.updateSymbol(n)
}

// config is what the platform shows: the spec with what it inherits.
func (sn *symbolNode) config() driver.SymbolConfig {
	s := sn.spec
	c := driver.SymbolConfig{Name: s.Name, Mode: s.Mode, Colors: slices.Clone(s.Colors), Size: sn.fontSize, Weight: s.Weight,
		Scale: s.Scale, Variable: s.Variable, Effect: s.Effect}
	if len(c.Colors) == 0 {
		c.Colors = []Color{sn.color}
	}
	if c.Size <= 0 {
		c.Size = DefaultFontSize
	}
	if c.Weight == 0 {
		c.Weight = sn.weight
	}
	if c.Variable {
		c.Value = min(max(s.Value, 0), 1)
	}
	return c
}

// updateSymbol sends a native symbol's config when it changed, measuring
// it again when its size may have.
func (t *Tree) updateSymbol(n *node) {
	nn := n.native
	sn := nn.symbol
	if !sn.inherits {
		// The first style resolution sends it.
		return
	}
	c := sn.config()
	if nn.props != nil && reflect.DeepEqual(c, sn.sent) {
		return
	}
	sn.sent = c
	m := sn.measured
	if m.Name != c.Name || m.Size != c.Size || m.Weight != c.Weight || m.Scale != c.Scale {
		sn.measured = c
		metrics, _ := sn.platform.MeasureSymbol(c)
		sn.metrics = metrics
		if metrics.Size != nn.size {
			nn.size = metrics.Size
			t.relayout(n)
		}
	}
	nn.props = map[string]any{"symbol": c}
	t.touch(n)
}

// symbolDescent is how far a native symbol of box size reaches below its
// baseline: its image fits the box, centered.
func (sn *symbolNode) descentAt(box Size) Points {
	nat := sn.metrics.Size
	if nat.Width <= 0 || nat.Height <= 0 {
		return 0
	}
	scale := min(box.Width/nat.Width, box.Height/nat.Height)
	return max((box.Height-nat.Height*scale)/2+sn.metrics.Baseline*scale, 0)
}
