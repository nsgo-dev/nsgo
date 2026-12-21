//go:build darwin

package apple

import (
	"reflect"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// SymbolKit is what showing an SF Symbol differs in between AppKit and
// UIKit; the rest, the symbol effects and content transitions of the
// Symbols framework and the image views' messages for them, they share.
type SymbolKit struct {
	// Configuration is the NSImageSymbolConfiguration or
	// UIImageSymbolConfiguration class.
	Configuration string
	// Weight maps a CSS weight to the kit's symbol weight argument.
	Weight func(driver.FontWeight) any
	// Color makes an NSColor or UIColor.
	Color func(driver.Color) objc.ID
	// Image returns the autoreleased symbol image of c's name and
	// variable value, without its configuration, or 0 when the system has
	// none.
	Image func(c driver.SymbolConfig) objc.ID
	// Measure returns the metrics of the image of c's name configured by
	// config.
	Measure func(c driver.SymbolConfig, config objc.ID) (driver.SymbolMetrics, bool)
	// NewView makes the image view, retained, which shows its image
	// fitted and centered and takes no input.
	NewView func() objc.ID
	// SetConfiguration sets the view's symbol configuration, and SetTint
	// its tint color.
	SetConfiguration, SetTint objc.SEL
}

// SymbolConfiguration returns c's autoreleased symbol configuration: its
// point size, weight and scale, and its colors as its mode takes them.
func (k *SymbolKit) SymbolConfiguration(c driver.SymbolConfig, colors bool) objc.ID {
	class := objc.ID(Class(k.Configuration))
	if class == 0 {
		return 0
	}
	scale := 2 // medium, in both kits
	switch c.Scale {
	case driver.SymbolScaleSmall:
		scale = 1
	case driver.SymbolScaleLarge:
		scale = 3
	}
	// AppKit's weight is an NSFontWeight, a CGFloat; UIKit's a
	// UIImageSymbolWeight, an NSInteger.
	var config objc.ID
	switch w := k.Weight(c.Weight).(type) {
	case float64:
		config = ffi.GetIDOfFloatFloatInt(class, Sel("configurationWithPointSize:weight:scale:"), float64(c.Size), w, scale)
	case int:
		config = ffi.GetIDOfFloatIntInt(class, Sel("configurationWithPointSize:weight:scale:"), float64(c.Size), w, scale)
	}
	if !colors || len(c.Colors) == 0 {
		return config
	}
	var look objc.ID
	switch c.Mode {
	case driver.SymbolHierarchical:
		look = ffi.GetIDOfID(class, Sel("configurationWithHierarchicalColor:"), k.Color(c.Colors[0]))
	case driver.SymbolPalette:
		list := ffi.GetID(objc.ID(Class("NSMutableArray")), Sel("array"))
		for _, col := range c.Colors {
			ffi.SendID(list, Sel("addObject:"), k.Color(col))
		}
		look = ffi.GetIDOfID(class, Sel("configurationWithPaletteColors:"), list)
	case driver.SymbolMulticolor:
		look = ffi.GetID(class, Sel("configurationPreferringMulticolor"))
	default:
		if ffi.GetBoolOfSel(class, Sel("respondsToSelector:"), Sel("configurationPreferringMonochrome")) {
			look = ffi.GetID(class, Sel("configurationPreferringMonochrome"))
		}
	}
	if look != 0 {
		config = ffi.GetIDOfID(config, Sel("configurationByApplyingConfiguration:"), look)
	}
	return config
}

type symbolMeasureKey struct {
	name   string
	size   driver.Points
	weight driver.FontWeight
	scale  driver.SymbolScale
}

type symbolMeasure struct {
	metrics driver.SymbolMetrics
	ok      bool
}

var symbolMeasures = struct {
	sync.Mutex
	m map[symbolMeasureKey]symbolMeasure
}{m: map[symbolMeasureKey]symbolMeasure{}}

// MeasureSymbol implements driver.Symbols for a backend, on any goroutine:
// symbol images are immutable, so the kits make and measure them off the
// main thread. It keeps what it measured.
func (k *SymbolKit) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	key := symbolMeasureKey{c.Name, c.Size, c.Weight, c.Scale}
	symbolMeasures.Lock()
	got, ok := symbolMeasures.m[key]
	symbolMeasures.Unlock()
	if ok {
		return got.metrics, got.ok
	}
	if Class(k.Configuration) == 0 {
		// The kit is not loaded yet: no answer to keep.
		return driver.SymbolMetrics{}, false
	}
	WithPool(func() {
		got.metrics, got.ok = k.Measure(c, k.SymbolConfiguration(c, false))
	})
	symbolMeasures.Lock()
	if len(symbolMeasures.m) >= 1024 {
		clear(symbolMeasures.m)
	}
	symbolMeasures.m[key] = got
	symbolMeasures.Unlock()
	return got.metrics, got.ok
}

// SymbolView is driver.SymbolComponent's component on AppKit and UIKit: an
// image view showing the symbol its "symbol" prop configures.
type SymbolView struct {
	kit    *SymbolKit
	view   objc.ID
	shown  driver.SymbolConfig
	effect driver.SymbolEffect // the indefinite effect added
}

// NewSymbolView makes a SymbolComponent's view.
func NewSymbolView(kit *SymbolKit) *SymbolView {
	return &SymbolView{kit: kit, view: kit.NewView()}
}

// View implements driver.NativeComponent.
func (s *SymbolView) View() any { return s.view }

// SetProp implements driver.NativeComponent.
func (s *SymbolView) SetProp(name string, value any) {
	c, ok := value.(driver.SymbolConfig)
	if name != "symbol" || !ok {
		return
	}
	old := s.shown
	s.shown = c
	if old.Name == "" || !sameLook(old, c) {
		ffi.SendID(s.view, s.kit.SetConfiguration, s.kit.SymbolConfiguration(c, true))
	}
	if len(c.Colors) > 0 && (len(old.Colors) == 0 || old.Colors[0] != c.Colors[0]) {
		ffi.SendID(s.view, s.kit.SetTint, s.kit.Color(c.Colors[0]))
	}
	if old.Name != c.Name || old.Variable != c.Variable || old.Value != c.Value {
		s.setImage(old, c)
	}
	if old.Effect != c.Effect || old.Name != c.Name {
		s.setEffect(c.Effect)
	}
}

// sameLook reports whether a and b configure the image view alike.
func sameLook(a, b driver.SymbolConfig) bool {
	return a.Mode == b.Mode && a.Size == b.Size && a.Weight == b.Weight && a.Scale == b.Scale &&
		(a.Mode == driver.SymbolMonochrome || a.Mode == driver.SymbolMulticolor || reflect.DeepEqual(a.Colors, b.Colors))
}

// setImage shows c's image: a changed name replaces the one shown with the
// system's replace transition, and a changed variable value moves to the
// new one, once the view is on screen.
func (s *SymbolView) setImage(old, c driver.SymbolConfig) {
	img := s.kit.Image(c)
	if img == 0 {
		return
	}
	if old.Name != "" && ffi.GetID(s.view, Sel("window")) != 0 &&
		ffi.GetBoolOfSel(s.view, Sel("respondsToSelector:"), Sel("setSymbolImage:withContentTransition:")) {
		var transition objc.ID
		if old.Name != c.Name {
			transition = replaceTransition()
		} else if class := objc.ID(Class("NSSymbolAutomaticContentTransition")); class != 0 {
			transition = ffi.GetID(class, Sel("transition"))
		}
		if transition != 0 {
			ffi.SendIDID(s.view, Sel("setSymbolImage:withContentTransition:"), img, transition)
			return
		}
	}
	ffi.SendID(s.view, Sel("setImage:"), img)
}

// replaceTransition is the system's replace transition: the magic one
// where the system has it, morphing what two symbols share.
func replaceTransition() objc.ID {
	replace := objc.ID(Class("NSSymbolReplaceContentTransition"))
	if replace == 0 {
		return 0
	}
	plain := ffi.GetID(replace, Sel("transition"))
	if ffi.GetBoolOfSel(replace, Sel("respondsToSelector:"), Sel("magicTransitionWithFallback:")) {
		return ffi.GetIDOfID(replace, Sel("magicTransitionWithFallback:"), plain)
	}
	return plain
}

// setEffect plays effect for as long as it is set, replacing the one
// before.
func (s *SymbolView) setEffect(effect driver.SymbolEffect) {
	if !ffi.GetBoolOfSel(s.view, Sel("respondsToSelector:"), Sel("addSymbolEffect:options:animated:")) {
		return
	}
	if s.effect != driver.SymbolNoEffect {
		ffi.Send(s.view, Sel("removeAllSymbolEffects"))
		s.effect = driver.SymbolNoEffect
	}
	fx := symbolEffect(effect)
	if fx == 0 {
		return
	}
	s.effect = effect
	ffi.SendIDIDBool(s.view, Sel("addSymbolEffect:options:animated:"), fx, symbolEffectOptions(effect, true), true)
}

// Command implements driver.NativeComponent: "play" plays a SymbolEffect
// once.
func (s *SymbolView) Command(name string, args any) {
	effect, ok := args.(driver.SymbolEffect)
	if name != "play" || !ok || effect == driver.SymbolScaleUp || effect == driver.SymbolScaleDown ||
		!ffi.GetBoolOfSel(s.view, Sel("respondsToSelector:"), Sel("addSymbolEffect:options:animated:")) {
		return
	}
	if fx := symbolEffect(effect); fx != 0 {
		ffi.SendIDIDBool(s.view, Sel("addSymbolEffect:options:animated:"), fx, symbolEffectOptions(effect, false), true)
	}
}

// Close implements driver.NativeComponent.
func (s *SymbolView) Close() {
	if s.effect != driver.SymbolNoEffect {
		ffi.Send(s.view, Sel("removeAllSymbolEffects"))
	}
	ffi.Send(s.view, Sel("release"))
}

// symbolEffect returns the Symbols framework's effect, or 0 where the
// system has none.
func symbolEffect(e driver.SymbolEffect) objc.ID {
	name, sel := "", "effect"
	switch e {
	case driver.SymbolPulse:
		name = "NSSymbolPulseEffect"
	case driver.SymbolVariableColor:
		name = "NSSymbolVariableColorEffect"
	case driver.SymbolBreathe:
		name = "NSSymbolBreatheEffect"
	case driver.SymbolRotate:
		name = "NSSymbolRotateEffect"
	case driver.SymbolBounce:
		name = "NSSymbolBounceEffect"
	case driver.SymbolWiggle:
		name = "NSSymbolWiggleEffect"
	case driver.SymbolScaleUp:
		name, sel = "NSSymbolScaleEffect", "scaleUpEffect"
	case driver.SymbolScaleDown:
		name, sel = "NSSymbolScaleEffect", "scaleDownEffect"
	default:
		return 0
	}
	// The effects live in the Symbols framework, which AppKit and UIKit
	// load where they have it.
	_, _ = loadOptional("/System/Library/Frameworks/Symbols.framework/Symbols")
	class := objc.ID(Class(name))
	if class == 0 {
		return 0
	}
	return ffi.GetID(class, Sel(sel))
}

// symbolEffectOptions returns the options playing effect: once, or for as
// long as it is set, repeating the effects that end (bounce, wiggle).
func symbolEffectOptions(e driver.SymbolEffect, indefinite bool) objc.ID {
	class := objc.ID(Class("NSSymbolEffectOptions"))
	if class == 0 {
		return 0
	}
	if !indefinite {
		return ffi.GetID(class, Sel("optionsWithNonRepeating"))
	}
	if e != driver.SymbolBounce && e != driver.SymbolWiggle {
		return ffi.GetID(class, Sel("options"))
	}
	if behavior := objc.ID(Class("NSSymbolEffectOptionsRepeatBehavior")); behavior != 0 {
		return ffi.GetIDOfID(class, Sel("optionsWithRepeatBehavior:"), ffi.GetID(behavior, Sel("behaviorPeriodic")))
	}
	return ffi.GetID(class, Sel("optionsWithRepeating"))
}
