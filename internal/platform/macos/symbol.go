//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// symbols shows SF Symbols in NSImageViews (driver.SymbolComponent).
var symbols = &apple.SymbolKit{
	Configuration:    "NSImageSymbolConfiguration",
	Weight:           func(w driver.FontWeight) any { return nsFontWeight(w) },
	Color:            nsColor,
	Image:            symbolImage,
	Measure:          measureSymbol,
	NewView:          newSymbolView,
	SetConfiguration: sel("setSymbolConfiguration:"),
	SetTint:          sel("setContentTintColor:"),
}

// MeasureSymbol implements driver.Symbols.
func (*surface) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	return symbols.MeasureSymbol(c)
}

func newSymbol(*driver.NativeContext) driver.NativeComponent { return apple.NewSymbolView(symbols) }

// nsFontWeight is AppKit's NSFontWeight of a CSS weight, interpolated
// between its named weights.
func nsFontWeight(w driver.FontWeight) float64 {
	weights := [...]float64{-0.8, -0.6, -0.4, 0, 0.23, 0.3, 0.4, 0.56, 0.62}
	f := min(max(float64(w)/100, 1), 9) - 1
	i := min(int(f), len(weights)-2)
	return weights[i] + (weights[i+1]-weights[i])*(f-float64(i))
}

func symbolImage(c driver.SymbolConfig) objc.ID {
	class := objc.ID(apple.Class("NSImage"))
	if c.Variable {
		return class.Send(sel("imageWithSystemSymbolName:variableValue:accessibilityDescription:"),
			apple.NSString(c.Name), c.Value, objc.ID(0))
	}
	return class.Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), apple.NSString(c.Name), objc.ID(0))
}

// measureSymbol measures the image config configures: its size, and its
// baseline, the bottom of its alignment rectangle, AppKit's coordinates
// rising from the image's bottom.
func measureSymbol(c driver.SymbolConfig, config objc.ID) (driver.SymbolMetrics, bool) {
	img := symbolImage(driver.SymbolConfig{Name: c.Name})
	if img == 0 {
		return driver.SymbolMetrics{}, false
	}
	if config != 0 {
		if sized := img.Send(sel("imageWithSymbolConfiguration:"), config); sized != 0 {
			img = sized
		}
	}
	size := objc.Send[apple.CGSize](img, sel("size"))
	align := objc.Send[apple.CGRect](img, sel("alignmentRect"))
	return driver.SymbolMetrics{
		Size:     driver.Size{Width: driver.Points(size.Width), Height: driver.Points(size.Height)},
		Baseline: driver.Points(align.Origin.Y),
	}, true
}

var classSymbolView objc.Class

// newSymbolView makes an NSImageView that fits its symbol and passes the
// pointer through to the view it fills, which assistive technology reads.
func newSymbolView() objc.ID {
	if classSymbolView == 0 {
		classSymbolView = register("NsgoSymbolView", apple.Class("NSImageView"), nil, []objc.MethodDef{
			{Cmd: sel("hitTest:"), Fn: func(objc.ID, objc.SEL, apple.CGPoint) objc.ID { return 0 }},
		})
	}
	v := objc.ID(classSymbolView).Send(selNew)
	const proportionallyUpOrDown = 3
	v.Send(sel("setImageScaling:"), uint(proportionallyUpOrDown))
	v.Send(sel("setEditable:"), false)
	v.Send(sel("setAccessibilityElement:"), false)
	return v
}
