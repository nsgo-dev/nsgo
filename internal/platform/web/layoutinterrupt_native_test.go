//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// layoutProbe opens a surface in a page and returns a way to mount items in it.
func layoutProbe(t *testing.T) (*surface, func(la *driver.LayoutAnimation, items ...driver.MountItem)) {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-layout")
	setStyle(mount, map[string]string{"width": "600px", "height": "400px"})
	doc.Get("body").Call("appendChild", mount)
	s := open(func(*core.Scope) core.Node { return core.View{Style: core.Style{Height: core.Pt(300)}} }, Options{Mount: "#nsgo-layout"}, nil)
	t.Cleanup(func() { s.engine.Close(); mount.Call("remove") })
	for deadline := time.Now().Add(5 * time.Second); s.root == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no root")
		}
	}
	return s, func(la *driver.LayoutAnimation, items ...driver.MountItem) {
		s.mount(&driver.MountBatch{LayoutAnimation: la, Items: items})
	}
}

// TestPlainFrameEndsLayoutAnimation checks that a frame without a transition places a view at once, whatever animation moves it.
func TestPlainFrameEndsLayoutAnimation(t *testing.T) {
	s, mount := layoutProbe(t)
	frame := func(id driver.NodeID, x driver.Points) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemFrame, ID: id, Frame: driver.Bounds{Origin: driver.Point{X: x}, Size: driver.Size{Width: 50, Height: 50}}}
	}
	for i, curve := range []driver.LayoutCurve{driver.LayoutLinear, driver.LayoutSpring} {
		id := driver.NodeID(1000 + i)
		mount(nil, driver.MountItem{Kind: driver.ItemCreate, ID: id, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: id, Parent: s.root.id}, frame(id, 0))
		mount(&driver.LayoutAnimation{Update: &driver.LayoutTransition{Duration: 5 * time.Second, Curve: curve}}, frame(id, 200))
		time.Sleep(50 * time.Millisecond)
		mount(nil, frame(id, 400))
		for range 2 {
			if x := s.computedBounds(s.view(id)).Origin.X; x != 400 {
				t.Errorf("curve %v: the view shows at %v after a plain frame to 400", curve, x)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}
