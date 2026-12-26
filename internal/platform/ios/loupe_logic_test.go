package ios

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPlanLoupeUpdateWithCaret(t *testing.T) {
	u := planLoupeUpdate(
		driver.Point{X: 120, Y: 240},
		driver.Bounds{Origin: driver.Point{X: 118, Y: 210}, Size: driver.Size{Width: 2, Height: 22}},
	)
	if !u.trackingCaret {
		t.Fatal("trackingCaret = false, want true")
	}
	if u.pointX != 120 || u.pointY != 240 {
		t.Fatalf("point = (%v, %v), want (120, 240)", u.pointX, u.pointY)
	}
	if u.caretX != 118 || u.caretY != 210 || u.caretW != 2 || u.caretH != 22 {
		t.Fatalf("caret = (%v, %v, %v, %v), want (118, 210, 2, 22)", u.caretX, u.caretY, u.caretW, u.caretH)
	}
}

func TestPlanLoupeUpdateZeroWidthCaretDefaultsToBarWidth(t *testing.T) {
	u := planLoupeUpdate(
		driver.Point{X: 50, Y: 80},
		driver.Bounds{Origin: driver.Point{X: 50, Y: 60}, Size: driver.Size{Width: 0, Height: 18}},
	)
	if !u.trackingCaret {
		t.Fatal("trackingCaret = false, want true")
	}
	if u.caretW != defaultLoupeCaretWidth {
		t.Fatalf("caretW = %v, want %v", u.caretW, defaultLoupeCaretWidth)
	}
}

func TestPlanLoupeUpdateWithoutCaretUsesCGRectNull(t *testing.T) {
	u := planLoupeUpdate(driver.Point{X: 75, Y: 95}, driver.Bounds{})
	if u.trackingCaret {
		t.Fatal("trackingCaret = true, want false")
	}
	if !math.IsInf(u.caretX, 1) || !math.IsInf(u.caretY, 1) || u.caretW != 0 || u.caretH != 0 {
		t.Fatalf("caret = (%v, %v, %v, %v), want CGRectNull", u.caretX, u.caretY, u.caretW, u.caretH)
	}
}
