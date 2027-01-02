//go:build windows

package windows

import (
	"image/color"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestScrollEdgePixelsFadeAndScale renders a Direct2D scroll view with a top
// soft edge effect over both a transparent background (green parent underneath)
// and an opaque background (red tint), verifying pixels at rest, half-scrolled,
// and fully scrolled under the bar.
func TestScrollEdgePixelsFadeAndScale(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	const width, height = 120, 200
	w := &window{scale: canvastest.Scale, animator: driver.NewAnimator(nil)}

	root := &view{
		id:    1,
		kind:  driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}},
		style: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x00ff00)},
	}
	scroll := &view{
		id:     2,
		kind:   driver.KindScroll,
		parent: root,
		frame:  driver.Bounds{Size: driver.Size{Width: width, Height: height}},
		size:   driver.Size{Width: width, Height: 600},
		style:  &driver.ViewStyle{Opacity: 1, Clip: true},
		scroll: &driver.ScrollConfig{
			HideIndicator: true,
			Edges: [4]driver.ScrollEdge{
				driver.SideTop: {Effect: driver.EdgeEffectSoft, Extent: 40},
			},
		},
	}
	content := &view{
		id:     3,
		kind:   driver.KindView,
		parent: scroll,
		frame:  driver.Bounds{Size: driver.Size{Width: width, Height: 600}},
		style:  &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x0000ff)},
	}
	root.children = []*view{scroll}
	scroll.children = []*view{content}
	w.root, w.views = root.id, []*view{nil, root, scroll, content}

	sample := func(x, y int) color.RGBA {
		t.Helper()
		img := drawImage(t, g, width, height, func(p *painter) {
			p.targetWidth = uint32(width * canvastest.Scale)
			p.targetHeight = uint32(height * canvastest.Scale)
			p.targetAlpha = true
			p.draw(root, identity, 0, 0)
		}, w)
		return img.RGBAAt(x*canvastest.Scale, y*canvastest.Scale)
	}

	near := func(what string, got color.RGBA, wantR, wantG, wantB int) {
		t.Helper()
		diff := func(a, b int) int {
			if a > b {
				return a - b
			}
			return b - a
		}
		if diff(int(got.R), wantR) > 14 || diff(int(got.G), wantG) > 14 || diff(int(got.B), wantB) > 14 {
			t.Errorf("%s: got RGBA=(%d,%d,%d,%d), want RGB≈(%d,%d,%d)", what, got.R, got.G, got.B, got.A, wantR, wantG, wantB)
		}
	}

	// Non-opaque tint (0): at rest, pure blue content with no fade.
	scroll.offset = driver.Point{}
	near("transparent at rest (y=8)", sample(60, 8), 0, 0, 255)

	// Half scrolled under (12pt): content alpha = 1 - 0.8*0.5 = 0.6 over green parent.
	scroll.offset = driver.Point{Y: driver.SoftEdgeTail / 2}
	near("transparent half under (y=8)", sample(60, 8), 0, 102, 153)

	// Fully scrolled under (100pt): content alpha = 1 - 0.8 = 0.2 over green parent.
	scroll.offset = driver.Point{Y: 100}
	near("transparent full under (y=8)", sample(60, 8), 0, 204, 51)
	// Below the edge band (y=120): pure blue content.
	near("transparent below band (y=120)", sample(60, 120), 0, 0, 255)

	// Opaque tint (red): no content fade, tint scales smoothly by EdgeStrength (EdgeTint=0.8).
	scroll.scroll.Edges[driver.SideTop].Tint = driver.RGB(0xff0000)
	scroll.offset = driver.Point{}
	near("opaque at rest (y=8)", sample(60, 8), 0, 0, 255)

	scroll.offset = driver.Point{Y: driver.SoftEdgeTail / 2}
	// EdgeTint * 0.5 = 0.4 red over blue -> R≈102, B≈153.
	near("opaque half under (y=8)", sample(60, 8), 102, 0, 153)

	scroll.offset = driver.Point{Y: 100}
	// EdgeTint * 1.0 = 0.8 red over blue -> R≈204, B≈51.
	near("opaque full under (y=8)", sample(60, 8), 204, 0, 51)
}
