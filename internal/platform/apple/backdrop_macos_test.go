//go:build darwin && !ios

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestFitBackdropHoldsARadiusToItsBox checks that a pill's backdrop, whose radius is larger than its box, takes half the box: UIKit's Liquid Glass draws nothing with a larger one.
func TestFitBackdropHoldsARadiusToItsBox(t *testing.T) {
	onMain(func() {
		backdrop := objc.ID(Class("NSView")).Send(Sel("new"))
		defer backdrop.Send(Sel("release"))
		backdrop.Send(Sel("setWantsLayer:"), true)
		for _, c := range []struct{ radius, want float64 }{{9999, 22}, {14, 14}, {0, 0}} {
			FitBackdrop(backdrop, &driver.ViewStyle{CornerRadius: driver.Points(c.radius)}, 120, 44)
			if got := objc.Send[float64](backdrop.Send(Sel("layer")), Sel("cornerRadius")); got != c.want {
				t.Errorf("radius %v in 120 by 44 = %v, want %v", c.radius, got, c.want)
			}
		}
	})
}
