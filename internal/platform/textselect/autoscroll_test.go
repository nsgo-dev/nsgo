package textselect

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeScrollNode struct {
	parent  *fakeScrollNode
	frame   driver.Bounds
	style   driver.ViewStyle
	scroll  driver.ScrollConfig
	isSc    bool
	deleted bool
	size    driver.Size
	offset  driver.Point
}

func fakeScrollTree(root *fakeScrollNode) ScrollTree[*fakeScrollNode] {
	surfaceBounds := func(v *fakeScrollNode) (driver.Bounds, bool) {
		b, top := v.frame, v
		for p := v.parent; p != nil; p = p.parent {
			b.Origin.X += p.frame.Origin.X - p.offset.X
			b.Origin.Y += p.frame.Origin.Y - p.offset.Y
			top = p
		}
		return b, top == root
	}
	return ScrollTree[*fakeScrollNode]{
		Parent:   func(v *fakeScrollNode) (*fakeScrollNode, bool) { return v.parent, v.parent != nil },
		Deleted:  func(v *fakeScrollNode) bool { return v.deleted },
		IsScroll: func(v *fakeScrollNode) bool { return v.isSc },
		Style:    func(v *fakeScrollNode) *driver.ViewStyle { return &v.style },
		Config:   func(v *fakeScrollNode) *driver.ScrollConfig { return &v.scroll },
		Offset:   func(v *fakeScrollNode) driver.Point { return v.offset },
		ClampOffset: func(v *fakeScrollNode, offset driver.Point) driver.Point {
			minX := -v.scroll.Behavior.ContentInset.Left
			maxX := max(v.size.Width-v.frame.Size.Width+v.scroll.Behavior.ContentInset.Right, minX)
			minY := -v.scroll.Behavior.ContentInset.Top
			maxY := max(v.size.Height-v.frame.Size.Height+v.scroll.Behavior.ContentInset.Bottom, minY)
			if v.scroll.Zooms() {
				return driver.Point{X: min(max(offset.X, minX), maxX), Y: min(max(offset.Y, minY), maxY)}
			}
			if v.scroll.Horizontal {
				return driver.Point{X: min(max(offset.X, minX), maxX)}
			}
			return driver.Point{Y: min(max(offset.Y, minY), maxY)}
		},
		SurfaceBounds: surfaceBounds,
	}
}

func TestEdgeSpeed(t *testing.T) {
	if EdgeSpeed(50, 100) != 0 || EdgeSpeed(0, 0) != 0 || EdgeSpeed(0, -1) != 0 {
		t.Error("interior or empty viewport has edge speed")
	}
	near, far := EdgeSpeed(-1, 100), EdgeSpeed(-1000, 100)
	if near >= 0 || far >= near || far != -4000 || EdgeSpeed(101, 100) != -near {
		t.Errorf("edge ramp: near=%g far=%g opposite=%g", near, far, EdgeSpeed(101, 100))
	}
	// Narrow viewport shrinks the inner band to length/4.
	if EdgeSpeed(10, 40) != 0 || EdgeSpeed(9, 40) >= 0 || EdgeSpeed(31, 40) <= 0 {
		t.Errorf("narrow viewport band: at10=%g at9=%g at31=%g", EdgeSpeed(10, 40), EdgeSpeed(9, 40), EdgeSpeed(31, 40))
	}
}

func TestScrollTreeTargetAndPort(t *testing.T) {
	root := &fakeScrollNode{frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 300}}}
	sc := &fakeScrollNode{
		parent: root,
		isSc:   true,
		frame:  driver.Bounds{Origin: driver.Point{X: 20, Y: 30}, Size: driver.Size{Width: 200, Height: 120}},
		size:   driver.Size{Width: 200, Height: 800},
		offset: driver.Point{Y: 200},
	}
	text := &fakeScrollNode{parent: sc}
	tree := fakeScrollTree(root)

	if v, _ := tree.ScrollTarget(nil, driver.Point{X: 100, Y: 0}, AutoScrollProbeInterval); v != nil {
		t.Error("nil source scrolled")
	}
	if v, _ := tree.ScrollTarget(text, driver.Point{X: 100, Y: 0}, 0); v != nil {
		t.Error("zero dt scrolled")
	}
	if v, _ := tree.ScrollTarget(text, driver.Point{X: 100, Y: 90}, AutoScrollProbeInterval); v != nil {
		t.Error("interior pointer scrolled")
	}

	v, to := tree.ScrollTarget(text, driver.Point{X: 100, Y: 10}, 16*time.Millisecond)
	if v != sc || to.Y >= sc.offset.Y {
		t.Fatalf("above viewport = %v %v, want sc moving up", v, to)
	}
	_, twice := tree.ScrollTarget(text, driver.Point{X: 100, Y: 10}, 32*time.Millisecond)
	if math.Abs(float64((twice.Y-sc.offset.Y)-2*(to.Y-sc.offset.Y))) > 0.01 {
		t.Errorf("32 ms moved %g, want twice 16 ms's %g", twice.Y-sc.offset.Y, to.Y-sc.offset.Y)
	}

	// Zoomable scroll view moves along both axes at a corner.
	sc.scroll.MinZoomScale, sc.scroll.MaxZoomScale = 1, 2
	sc.size = driver.Size{Width: 800, Height: 800}
	sc.offset = driver.Point{X: 200, Y: 200}
	v, to = tree.ScrollTarget(text, driver.Point{X: 230, Y: 170}, AutoScrollProbeInterval)
	if v != sc || to.X <= 200 || to.Y <= 200 {
		t.Fatalf("zoomable corner drag = %v %v, want both axes increasing", v, to)
	}

	// Nested viewports clip inner to outer and fall back to outer when inner is exhausted.
	outer := &fakeScrollNode{
		parent: root,
		isSc:   true,
		frame:  driver.Bounds{Origin: driver.Point{X: 20, Y: 30}, Size: driver.Size{Width: 200, Height: 200}},
		size:   driver.Size{Width: 200, Height: 800},
		offset: driver.Point{Y: 100},
	}
	inner := &fakeScrollNode{
		parent: outer,
		isSc:   true,
		frame:  driver.Bounds{Origin: driver.Point{Y: 50}, Size: driver.Size{Width: 200, Height: 160}},
		size:   driver.Size{Width: 200, Height: 600},
		offset: driver.Point{Y: 100},
	}
	nestedText := &fakeScrollNode{parent: inner}
	port, ok := tree.ScrollPort(inner)
	if !ok || port != (Port{Left: 20, Top: 30, Right: 220, Bottom: 140}) {
		t.Fatalf("clipped inner port = %v, %v", port, ok)
	}
	if v, to := tree.ScrollTarget(nestedText, driver.Point{X: 100, Y: 31}, AutoScrollProbeInterval); v != inner || to.Y >= inner.offset.Y {
		t.Fatalf("nested inner target = %v %v", v, to)
	}
	inner.offset.Y = 0
	if v, to := tree.ScrollTarget(nestedText, driver.Point{X: 100, Y: 31}, AutoScrollProbeInterval); v != outer || to.Y >= outer.offset.Y {
		t.Fatalf("exhausted inner fallback = %v %v", v, to)
	}
}
