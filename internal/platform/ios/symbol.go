//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// symbols shows SF Symbols in UIImageViews (driver.SymbolComponent), on
// iOS, iPadOS and tvOS alike.
var symbols = &apple.SymbolKit{
	Configuration:    "UIImageSymbolConfiguration",
	Weight:           func(w driver.FontWeight) any { return apple.UISymbolWeight(w) },
	Color:            uiColor,
	Image:            symbolImage,
	Measure:          apple.MeasureUISymbol,
	NewView:          newSymbolView,
	SetConfiguration: sel("setPreferredSymbolConfiguration:"),
	SetTint:          sel("setTintColor:"),
}

// MeasureSymbol implements driver.Symbols.
func (*surface) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	return symbols.MeasureSymbol(c)
}

func newSymbol(*driver.NativeContext) driver.NativeComponent { return apple.NewSymbolView(symbols) }

func symbolImage(c driver.SymbolConfig) objc.ID { return apple.UISymbolImage(c, 0) }

// newSymbolView makes a UIImageView that fits its symbol; it takes no
// touches, and the view it fills speaks for it.
func newSymbolView() objc.ID {
	v := objc.ID(apple.Class("UIImageView")).Send(selNew)
	const scaleAspectFit = 1
	v.Send(sel("setContentMode:"), scaleAspectFit)
	v.Send(sel("setUserInteractionEnabled:"), false)
	v.Send(sel("setIsAccessibilityElement:"), false)
	return v
}
