//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A backdrop blur takes the system's material unless it is the default
// BackdropUltraThin, as on macOS; glass and color filters alone take none.
func TestDrawsMaterial(t *testing.T) {
	blur := &driver.Effects{BackdropFilters: []driver.Filter{{Kind: driver.FilterBlur, Amount: 20}}}
	color := &driver.Effects{BackdropFilters: []driver.Filter{{Kind: driver.FilterGrayscale, Amount: 1}}}
	for _, c := range []struct {
		name string
		s    driver.ViewStyle
		want bool
	}{
		{"material blur", driver.ViewStyle{Effects: blur, Material: driver.BackdropRegular}, true},
		{"plain blur", driver.ViewStyle{Effects: blur}, false},
		{"material without blur", driver.ViewStyle{Effects: color, Material: driver.BackdropRegular}, false},
		{"glass", driver.ViewStyle{Effects: blur, Material: driver.BackdropRegular, Glass: driver.GlassRegular}, false},
		{"nothing", driver.ViewStyle{Material: driver.BackdropRegular}, false},
	} {
		if got := drawsMaterial(&c.s); got != c.want {
			t.Errorf("%s: drawsMaterial %v, want %v", c.name, got, c.want)
		}
	}
}

// A material view's blur covers the box its transform maps it to, in
// pixels, with its corners scaled alike and held to half its sides.
func TestPlaceBackdrop(t *testing.T) {
	got := placeBackdrop(scaling(0.5, 0.5).then(translation(10, 20)), 100, 40, 12, 0.5, 2)
	want := backdropPlacement{left: 20, top: 40, width: 100, height: 40, radius: 12, alpha: 0.5}
	if got != want {
		t.Fatalf("placed %+v, want %+v", got, want)
	}
	if got := placeBackdrop(identity, 10, 8, 30, 2, 1); got.radius != 4 || got.alpha != 1 {
		t.Fatalf("placed %+v, want corners held to 4 and opacity to 1", got)
	}
}
