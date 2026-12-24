//go:build android || nsgoandroidhost

package android

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestStyleShadowOnTheWire checks what a runtime with featStyleShadow reads after a style, and that an older one keeps its elevation shadow.
func TestStyleShadowOnTheWire(t *testing.T) {
	tail := func(v driver.ViewStyle) (x, y, elevation float32) {
		var old, w writer
		writeViewStyleWithAll(&old, &v, false, false, false, false)
		writeViewStyleWithAll(&w, &v, false, false, false, true)
		if len(w.buf) != len(old.buf)+12 {
			t.Fatalf("the shadow adds %d bytes, want 12", len(w.buf)-len(old.buf))
		}
		var f [3]float32
		for i, b := range w.buf[len(old.buf):] {
			f[i/4] = math.Float32frombits(math.Float32bits(f[i/4])<<8 | uint32(b))
		}
		return f[0], f[1], f[2]
	}
	v := driver.DefaultViewStyle
	v.Elevation = 6
	if x, y, e := tail(v); x != 0 || y != 0 || e != 6 {
		t.Errorf("an elevated view sends %v, %v and elevation %v, want 0, 0 and 6", x, y, e)
	}
	v.ShadowColor, v.ShadowRadius, v.ShadowOffset = driver.RGB(0), 4, driver.Point{X: 2, Y: 3}
	if x, y, e := tail(v); x != 2 || y != 3 || e != 0 {
		t.Errorf("a shadow sends %v, %v and elevation %v, want 2, 3 and 0", x, y, e)
	}
}
