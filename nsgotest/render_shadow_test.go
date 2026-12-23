//go:build (darwin && !ios) || windows || (linux && !android)

package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestWindowlessShadowsAreInPoints renders shadows at several pixels a
// point, under transforms of the drawing's own: a shadow's offset and blur
// are in the canvas's points whatever either is (#5498).
func TestWindowlessShadowsAreInPoints(t *testing.T) {
	requireWindowlessHost(t)
	for _, s := range canvastest.Shadows(PlatformTextEngine()) {
		for _, scale := range []float64{1, 2, 3} {
			img, err := Render(s.Drawing, core.Size{Width: canvastest.ShadowWidth, Height: canvastest.ShadowHeight}, scale)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range canvastest.CheckShadow(img, s, scale) {
				t.Errorf("%s at %v pixels a point: %s", s.Name, scale, f)
			}
		}
	}
}
