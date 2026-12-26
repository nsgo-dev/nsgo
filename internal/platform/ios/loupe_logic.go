package ios

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// defaultLoupeCaretWidth is the width given to a zero-width caret rect passed
// to UITextLoupeSession so UIKit receives a non-degenerate caret bar.
const defaultLoupeCaretWidth = 2

// loupeGeometry holds the platform-independent geometry for UITextLoupeSession:
// touch center (pointX, pointY), caret rectangle (caretX, caretY, caretW,
// caretH — or {+Inf, +Inf, 0, 0} for CoreGraphics' CGRectNull), and whether
// UIKit should track the caret instead of the touch point directly.
type loupeGeometry struct {
	pointX, pointY                 float64
	caretX, caretY, caretW, caretH float64
	trackingCaret                  bool
}

// planLoupeUpdate converts a touch point and optional caret box (in the
// interaction view's points) into the arguments for UITextLoupeSession.
// A caret with positive height tracks the caret; otherwise trackingCaret is
// false and the caret rect is CGRectNull so the loupe tracks point directly.
func planLoupeUpdate(point driver.Point, caret driver.Bounds) loupeGeometry {
	px, py := float64(point.X), float64(point.Y)
	if caret.Size.Height <= 0 {
		inf := math.Inf(1)
		return loupeGeometry{
			pointX:        px,
			pointY:        py,
			caretX:        inf,
			caretY:        inf,
			trackingCaret: false,
		}
	}
	w := float64(caret.Size.Width)
	if w <= 0 {
		w = defaultLoupeCaretWidth
	}
	return loupeGeometry{
		pointX:        px,
		pointY:        py,
		caretX:        float64(caret.Origin.X),
		caretY:        float64(caret.Origin.Y),
		caretW:        w,
		caretH:        float64(caret.Size.Height),
		trackingCaret: true,
	}
}
