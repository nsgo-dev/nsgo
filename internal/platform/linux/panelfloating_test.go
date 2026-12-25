//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFloatingPosition(t *testing.T) {
	g := gdkMonitorRectangle{X: -1000, Y: 120, Width: 1000, Height: 800}
	for _, tt := range []struct {
		name   string
		origin driver.Point
		framed bool
		x, y   int32
	}{
		{"default", driver.Point{}, false, 784, 684},
		{"monitor local", driver.Point{X: -900, Y: 180}, true, 100, 60},
		{"past bottom right", driver.Point{X: -1, Y: 900}, true, 800, 700},
		{"past top left", driver.Point{X: -1100, Y: 0}, true, 0, 0},
	} {
		if x, y := floatingPosition(g, 200, 100, tt.origin, tt.framed); x != tt.x || y != tt.y {
			t.Errorf("%s: got (%d,%d), want (%d,%d)", tt.name, x, y, tt.x, tt.y)
		}
	}
	if x, y := floatingPosition(g, 1200, 900, driver.Point{}, false); x != 0 || y != 0 {
		t.Errorf("oversized panel: (%d,%d)", x, y)
	}
}

func TestFloatingDragClamp(t *testing.T) {
	g := gdkMonitorRectangle{Width: 800, Height: 600}
	x, y := int32(50), int32(400)
	dx, dy := int32(-80), int32(150)
	if left, top := clampFloating(g, 200, 100, x+dx, y+dy); left != 0 || top != 500 {
		t.Fatalf("dragged to (%d,%d)", left, top)
	}
}
