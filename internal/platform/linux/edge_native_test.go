//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestScrollEdgePixelsFadeAndScale renders a real GTK scroll view with a top
// edge effect over both a transparent background (green parent underneath) and
// an opaque background (red tint), verifying at rest, half-scrolled, and fully
// scrolled pixel values.
func TestScrollEdgePixelsFadeAndScale(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var scrollRef core.Ref
	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(120), Height: core.Pt(200), Background: core.RGB(0x00ff00)},
			Children: []core.Node{
				core.Scroll{
					Ref:           &scrollRef,
					TestID:        "scroll",
					EdgeEffects:   core.EdgeEffects{Top: core.EdgeEffectSoft},
					HideIndicator: true,
					Style:         core.Style{Width: core.Pt(120), Height: core.Pt(200)},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(120), Height: core.Pt(600), Background: core.RGB(0x0000ff)}},
					},
				},
				core.View{
					EdgeBar: core.EdgeBar{Scroll: &scrollRef, Side: core.SideTop},
					Style:   core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Height: core.Pt(40)},
				},
			},
		}
	}, Options{Title: "nsgo-linux-edge-pixels", Width: 120, Height: 200})

	var sv *view
	for deadline := time.Now().Add(5 * time.Second); sv == nil; time.Sleep(10 * time.Millisecond) {
		w.onLoop(t, func() {
			for _, v := range w.views {
				if v != nil && v.kind == driver.KindScroll && v.frame.Size.Height == 200 && v.size.Height >= 600 &&
					v.widget != 0 && gtkWidgetGetWidth(v.widget) > 0 &&
					len(v.children) > 0 && v.children[0].widget != 0 && gtkWidgetGetWidth(v.children[0].widget) > 0 {
					sv = v
					break
				}
			}
		})
		if time.Now().After(deadline) {
			t.Fatal("scroll view never mounted and allocated")
		}
	}

	sample := func(x, y int) [4]byte {
		t.Helper()
		// Let GTK process any queued allocation/redraw from moveOffset.
		time.Sleep(50 * time.Millisecond)
		var got [4]byte
		w.onLoop(t, func() {
			root := w.view(w.root)
			width, height := gtkWidgetGetWidth(root.widget), gtkWidgetGetHeight(root.widget)
			if width <= 0 || height <= 0 {
				t.Fatalf("invalid root size %dx%d", width, height)
			}
			paintable := gtkWidgetPaintableNew(root.widget)
			defer gObjectUnref(paintable)
			snapshot := gtkSnapshotNew()
			gdkPaintableSnapshot(paintable, snapshot, float64(width), float64(height))
			node := gtkSnapshotFreeToNode(snapshot)
			if node == 0 {
				t.Fatal("empty snapshot node")
			}
			defer gskRenderNodeUnref(node)
			surface := cairoImageSurfaceCreate(0, width, height)
			defer cairoSurfaceDestroy(surface)
			cr := cairoCreate(surface)
			defer cairoDestroy(cr)
			gskRenderNodeDraw(node, cr)
			cairoSurfaceFlush(surface)
			data, stride := cairoImageSurfaceGetData(surface), int(cairoImageSurfaceGetStride(surface))
			// Cairo ARGB32 little-endian: [B, G, R, A].
			copy(got[:], pixelAt(data, stride, x, y))
		})
		return got
	}

	near := func(what string, got [4]byte, wantB, wantG, wantR int) {
		t.Helper()
		diff := func(a, b int) int {
			if a > b {
				return a - b
			}
			return b - a
		}
		if diff(int(got[0]), wantB) > 12 || diff(int(got[1]), wantG) > 12 || diff(int(got[2]), wantR) > 12 {
			t.Errorf("%s: got BGR=(%d,%d,%d) A=%d, want BGR≈(%d,%d,%d)", what, got[0], got[1], got[2], got[3], wantB, wantG, wantR)
		}
	}

	// Force non-opaque tint (simulating transparent window/material behind scroll).
	w.onLoop(t, func() {
		cfg := *sv.scrollConfig()
		cfg.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40, Tint: 0}
		sv.scroll = &cfg
		w.moveOffset(sv, driver.Point{})
	})
	// At rest (offset 0): pure blue content, no fade.
	near("transparent at rest (y=10)", sample(60, 10), 255, 0, 0)

	// Half scrolled under (12pt): content alpha = 1 - 0.8*0.5 = 0.6 over green parent.
	w.onLoop(t, func() { w.moveOffset(sv, driver.Point{Y: driver.SoftEdgeTail / 2}) })
	near("transparent half under (y=10)", sample(60, 10), 153, 102, 0)

	// Fully scrolled under (100pt): content alpha = 1 - 0.8 = 0.2 over green parent.
	w.onLoop(t, func() { w.moveOffset(sv, driver.Point{Y: 100}) })
	near("transparent full under (y=10)", sample(60, 10), 51, 204, 0)
	// Below the fade band (y=120): pure blue content.
	near("transparent below band (y=120)", sample(60, 120), 255, 0, 0)

	// Opaque tint (red): no content fade, tint scales smoothly by EdgeStrength.
	w.onLoop(t, func() {
		cfg := *sv.scrollConfig()
		cfg.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40, Tint: driver.RGB(0xff0000)}
		sv.scroll = &cfg
		w.moveOffset(sv, driver.Point{})
	})
	near("opaque at rest (y=10)", sample(60, 10), 255, 0, 0)

	w.onLoop(t, func() { w.moveOffset(sv, driver.Point{Y: driver.SoftEdgeTail / 2}) })
	// UnblurredSoftTint * 0.5 = 0.425 red over blue -> R≈108, B≈147.
	near("opaque half under (y=10)", sample(60, 10), 147, 0, 108)

	w.onLoop(t, func() { w.moveOffset(sv, driver.Point{Y: 100}) })
	// UnblurredSoftTint * 1.0 = 0.85 red over blue -> R≈217, B≈38.
	near("opaque full under (y=10)", sample(60, 10), 38, 0, 217)
}
