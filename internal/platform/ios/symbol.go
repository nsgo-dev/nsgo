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
	Weight:           func(w driver.FontWeight) any { return uiSymbolWeight(w) },
	Color:            uiColor,
	Image:            symbolImage,
	Measure:          measureSymbol,
	NewView:          newSymbolView,
	SetConfiguration: sel("setPreferredSymbolConfiguration:"),
	SetTint:          sel("setTintColor:"),
}

// MeasureSymbol implements driver.Symbols.
func (*surface) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	return symbols.MeasureSymbol(c)
}

func newSymbol(*driver.NativeContext) driver.NativeComponent { return apple.NewSymbolView(symbols) }

// uiSymbolWeight is UIKit's UIImageSymbolWeight of a CSS weight: ultra
// light (1) at 100 to black (9) at 900.
func uiSymbolWeight(w driver.FontWeight) int {
	return min(max((int(w)+50)/100, 1), 9)
}

func symbolImage(c driver.SymbolConfig) objc.ID {
	return symbolImageWith(c, 0)
}

func symbolImageWith(c driver.SymbolConfig, config objc.ID) objc.ID {
	class := objc.ID(apple.Class("UIImage"))
	if c.Variable && objc.Send[bool](class, sel("respondsToSelector:"), sel("systemImageNamed:variableValue:withConfiguration:")) {
		return class.Send(sel("systemImageNamed:variableValue:withConfiguration:"), apple.NSString(c.Name), c.Value, config)
	}
	return class.Send(sel("systemImageNamed:withConfiguration:"), apple.NSString(c.Name), config)
}

// measureSymbol measures the image config configures: its size and its
// baseline above its bottom.
func measureSymbol(c driver.SymbolConfig, config objc.ID) (driver.SymbolMetrics, bool) {
	img := symbolImageWith(driver.SymbolConfig{Name: c.Name}, config)
	if img == 0 {
		return driver.SymbolMetrics{}, false
	}
	size := objc.Send[apple.CGSize](img, sel("size"))
	m := driver.SymbolMetrics{Size: driver.Size{Width: driver.Points(size.Width), Height: driver.Points(size.Height)}}
	if objc.Send[bool](img, sel("hasBaseline")) {
		m.Baseline = driver.Points(apple.MsgFloat64(img, sel("baselineOffsetFromBottom")))
	}
	return m, true
}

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
