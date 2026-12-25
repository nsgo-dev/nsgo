package driver

// SymbolComponent is the native component that shows core.Icon's Symbol:
// an NSImageView on macOS, a UIImageView on iOS (with iPadOS and tvOS),
// and the host's SwiftUI Image(systemName:) on watchOS. Its one prop, "symbol", is a SymbolConfig the
// core has resolved; a changed Name replaces the symbol with the system's
// content transition. Its command "play" plays the SymbolEffect it carries
// once. A platform that registers it implements Symbols, which the core
// asks for the symbol's metrics before it mounts the component.
const SymbolComponent = "nsgo/symbol"

// SymbolMode is how an SF Symbol's layers take their colors.
type SymbolMode uint8

const (
	// SymbolMonochrome paints every layer in the first color.
	SymbolMonochrome SymbolMode = iota
	// SymbolHierarchical paints the layers in shades of the first color.
	SymbolHierarchical
	// SymbolPalette paints each layer in a color of its own, the last
	// color repeating.
	SymbolPalette
	// SymbolMulticolor paints the layers in the symbol's own colors, the
	// first color filling those it leaves open.
	SymbolMulticolor
)

// SymbolScale is an SF Symbol's size relative to the text it stands with.
type SymbolScale uint8

const (
	// SymbolScaleMedium is the symbol's standard scale.
	SymbolScaleMedium SymbolScale = iota
	SymbolScaleSmall
	SymbolScaleLarge
)

// SymbolEffect is an SF Symbol's animation. Effect plays one for as long
// as it is set, repeating those that end; core.Ref.PlaySymbolEffect plays
// one once.
type SymbolEffect uint8

const (
	// SymbolNoEffect shows the symbol still.
	SymbolNoEffect SymbolEffect = iota
	SymbolPulse
	SymbolVariableColor
	// SymbolBreathe, SymbolRotate and SymbolWiggle need macOS 15, iOS 18
	// and tvOS 18; earlier systems show the symbol still.
	SymbolBreathe
	SymbolRotate
	SymbolBounce
	SymbolWiggle
	// SymbolScaleUp and SymbolScaleDown hold the symbol larger or smaller
	// while Effect sets them; they do not play once.
	SymbolScaleUp
	SymbolScaleDown
)

// SymbolConfig is what SymbolComponent shows, resolved by the core.
type SymbolConfig struct {
	Name string
	Mode SymbolMode
	// Colors has at least one color: the first tints a monochrome,
	// hierarchical or multicolor symbol, and a palette's layers take one
	// each.
	Colors []Color
	// Size is the point size, the font size the symbol stands for.
	Size   Points
	Weight FontWeight
	Scale  SymbolScale
	// Value is the variable value, from 0 to 1, when Variable is set.
	Variable bool
	Value    float64
	Effect   SymbolEffect
}

// SymbolMetrics measure a configured SF Symbol: the size of its image and
// its baseline, above the image's bottom.
type SymbolMetrics struct {
	Size     Size
	Baseline Points
}

// Symbols is implemented by a platform that registers SymbolComponent.
// MeasureSymbol runs on the engine's goroutine and reports false when the
// system has no symbol of c's name, for the icon to draw its SVG instead;
// it reads Name, Size, Weight and Scale.
type Symbols interface {
	MeasureSymbol(c SymbolConfig) (SymbolMetrics, bool)
}
