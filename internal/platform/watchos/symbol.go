//go:build ios

package watchos

import (
	"sync"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// symbols measures SF Symbols with watchOS's UIImage, which the host's
// SwiftUI Image(systemName:) draws alike.
var symbols = &apple.SymbolKit{
	Configuration: "UIImageSymbolConfiguration",
	Weight:        func(w driver.FontWeight) any { return apple.UISymbolWeight(w) },
	Measure:       apple.MeasureUISymbol,
}

var loadUIKit = sync.OnceFunc(func() {
	// SwiftUI links UIKit on watchOS; a test host may not have loaded it yet.
	_, _ = purego.Dlopen("/System/Library/Frameworks/UIKit.framework/UIKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
})

// MeasureSymbol implements driver.Symbols, which shows core.Icon's Symbol
// natively in the host (driver.SymbolComponent).
func (*surface) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	loadUIKit()
	return symbols.MeasureSymbol(c)
}

// configureNative shows a SymbolComponent's config in the host; watchOS
// has no other native components, which show as empty boxes.
func (s *surface) configureNative(v *view, c *driver.NativeConfig) {
	if c.Component != driver.SymbolComponent {
		return
	}
	config, ok := c.Props["symbol"].(driver.SymbolConfig)
	if !ok {
		return
	}
	v.symbol = true
	m, _ := s.MeasureSymbol(config)
	s.w.symbol(v.hostID, config, m.Size)
}

// nativeCommand runs a SymbolComponent's "play", which plays a one-shot
// effect; the scales only hold, through the config.
func (s *surface) nativeCommand(v *view, name string, data any) {
	effect, ok := data.(driver.SymbolEffect)
	if !v.symbol || name != "play" || !ok || effect == driver.SymbolNoEffect ||
		effect == driver.SymbolScaleUp || effect == driver.SymbolScaleDown {
		return
	}
	s.w.playSymbol(v.hostID, effect)
}
