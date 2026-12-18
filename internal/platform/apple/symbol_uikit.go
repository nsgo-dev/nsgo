//go:build ios

package apple

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// UISymbolWeight is UIKit's UIImageSymbolWeight of a CSS weight: ultra
// light (1) at 100 to black (9) at 900.
func UISymbolWeight(w driver.FontWeight) int {
	return min(max((int(w)+50)/100, 1), 9)
}

// UISymbolImage returns the autoreleased UIImage of c's name and variable
// value configured by config, or 0 when the system has none. iOS's and
// watchOS's UIKit both have it.
func UISymbolImage(c driver.SymbolConfig, config objc.ID) objc.ID {
	class := objc.ID(Class("UIImage"))
	if class == 0 {
		return 0
	}
	if c.Variable && objc.Send[bool](class, Sel("respondsToSelector:"), Sel("systemImageNamed:variableValue:withConfiguration:")) {
		return class.Send(Sel("systemImageNamed:variableValue:withConfiguration:"), NSString(c.Name), c.Value, config)
	}
	return class.Send(Sel("systemImageNamed:withConfiguration:"), NSString(c.Name), config)
}

// MeasureUISymbol measures the UIImage config configures: its size and its
// baseline above its bottom (SymbolKit.Measure).
func MeasureUISymbol(c driver.SymbolConfig, config objc.ID) (driver.SymbolMetrics, bool) {
	img := UISymbolImage(driver.SymbolConfig{Name: c.Name}, config)
	if img == 0 {
		return driver.SymbolMetrics{}, false
	}
	size := objc.Send[CGSize](img, Sel("size"))
	m := driver.SymbolMetrics{Size: driver.Size{Width: driver.Points(size.Width), Height: driver.Points(size.Height)}}
	if objc.Send[bool](img, Sel("hasBaseline")) {
		m.Baseline = driver.Points(MsgFloat64(img, Sel("baselineOffsetFromBottom")))
	}
	return m, true
}
