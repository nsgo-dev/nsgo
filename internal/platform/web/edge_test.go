//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func mountEdgeScroll(t *testing.T, id string, h core.Points) (*surface, *view) {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", id)
	setStyle(mount, map[string]string{"width": "120px", "height": "200px"})
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })
	s := open(func(*core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(120), Height: core.Pt(200)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(h)}}}}
	}, Options{Mount: "#" + id}, nil)
	t.Cleanup(func() { s.engine.Close() })
	var v *view
	for deadline := time.Now().Add(5 * time.Second); v == nil && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		for _, c := range s.views {
			if c != nil && c.kind == driver.KindScroll && c.size.Height == 200 {
				v = c
			}
		}
	}
	if v == nil {
		t.Fatal("the scroll view never mounted")
	}
	return s, v
}

// A soft edge shows only over content scrolled under its bars, fading the
// content via CSS mask-image over a non-opaque background in place of a tint
// overlay, and scaling the tint overlay by EdgeStrength over an opaque one.
func TestEdgesShowOverContentScrolledUnder(t *testing.T) {
	s, v := mountEdgeScroll(t, "nsgo-edge-scroll", 1000)

	var c driver.ScrollConfig
	c.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40}
	s.configureScroll(v, &c)

	top := &v.sc.edges[driver.SideTop]
	if !top.el.Truthy() {
		t.Fatal("no edge band at the top")
	}
	check := func(what string, shown bool, k float32, fades bool) {
		t.Helper()
		if got := top.el.Get("style").Get("display").String() != "none"; got != shown {
			t.Errorf("%s: band shown = %v, want %v", what, got, shown)
		}
		if top.shown != k {
			t.Errorf("%s: strength = %v, want %v", what, top.shown, k)
		}
		if v.sc.fadeActive != fades {
			t.Errorf("%s: content fade active = %v, want %v (mask=%q)", what, v.sc.fadeActive, fades, v.sc.fadeImage)
		}
	}

	// Non-opaque tint must not create a tint overlay element.
	if top.tintEl.Truthy() {
		t.Fatal("non-opaque background created a tint overlay layer")
	}
	check("at rest", false, 0, false)

	s.scrollTo(v, driver.Point{Y: driver.SoftEdgeTail / 2}, false)
	check("half under", true, 0.5, true)
	if !strings.Contains(v.sc.fadeImage, "rgba(0,0,0,0.6)") {
		t.Errorf("half under fade mask = %q, want 0.6 opacity at side", v.sc.fadeImage)
	}

	s.scrollTo(v, driver.Point{Y: 300}, false)
	check("well under", true, 1, true)
	if !strings.Contains(v.sc.fadeImage, "rgba(0,0,0,0.2)") {
		t.Errorf("full under fade mask = %q, want 0.2 opacity at side", v.sc.fadeImage)
	}

	s.scrollTo(v, driver.Point{}, false)
	check("back at rest", false, 0, false)

	// Switching to an opaque background uses the tint overlay scaled by EdgeStrength, not a content fade.
	c.Edges[driver.SideTop].Tint = driver.RGB(0xf0f0f0)
	s.configureScroll(v, &c)
	if !top.tintEl.Truthy() {
		t.Fatal("opaque background missing tint overlay layer")
	}
	check("opaque at rest", false, 0, false)

	s.scrollTo(v, driver.Point{Y: driver.SoftEdgeTail / 2}, false)
	check("opaque half under", true, 0.5, false)
	if got := top.tintEl.Get("style").Get("opacity").String(); got != "0.5" {
		t.Errorf("opaque half under tint opacity = %q, want 0.5", got)
	}

	s.scrollTo(v, driver.Point{Y: 300}, false)
	check("opaque well under", true, 1, false)
	if got := top.tintEl.Get("style").Get("opacity").String(); got != "1" {
		t.Errorf("opaque well under tint opacity = %q, want 1", got)
	}

	// Hard edge over non-opaque background keeps hairline scaled by EdgeStrength and fades content without tint.
	c.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectHard, Extent: 40, Line: driver.RGBA(0x000000, 0.1)}
	s.configureScroll(v, &c)
	if top.tintEl.Truthy() {
		t.Fatal("non-opaque hard edge created tint layer")
	}
	if !top.lineEl.Truthy() {
		t.Fatal("hard edge missing hairline layer")
	}
	s.scrollTo(v, driver.Point{Y: driver.SoftEdgeTail / 2}, false)
	check("hard non-opaque half under", true, 0.5, true)
	if got := top.lineEl.Get("style").Get("opacity").String(); got != "0.5" {
		t.Errorf("hard half under hairline opacity = %q, want 0.5", got)
	}
}

// Edge effects refresh when content size, bar extent, or viewport changes.
func TestEdgesRefreshWhenContentSizeChanges(t *testing.T) {
	s, v := mountEdgeScroll(t, "nsgo-edge-resize", 100)

	var c driver.ScrollConfig
	c.Edges[driver.SideBottom] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40}
	s.configureScroll(v, &c)

	bottom := &v.sc.edges[driver.SideBottom]
	if !bottom.el.Truthy() {
		t.Fatal("no edge band at the bottom")
	}
	check := func(what string, shown bool, k float32, fades bool) {
		t.Helper()
		if got := bottom.el.Get("style").Get("display").String() != "none"; got != shown {
			t.Errorf("%s: band shown = %v, want %v", what, got, shown)
		}
		if bottom.shown != k {
			t.Errorf("%s: strength = %v, want %v", what, bottom.shown, k)
		}
		if v.sc.fadeActive != fades {
			t.Errorf("%s: content fade active = %v, want %v", what, v.sc.fadeActive, fades)
		}
	}

	check("content fits", false, 0, false)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 120, Height: 200 + driver.SoftEdgeTail/2}},
	}})
	check("content grows half a tail past viewport", true, 0.5, true)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 120, Height: 1000}},
	}})
	check("content overflows", true, 1, true)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 120, Height: 150}},
	}})
	check("content shrank to fit", false, 0, false)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 120, Height: 300}},
	}})
	check("content overflows again", true, 1, true)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemFrame, ID: v.id, Frame: driver.Bounds{Size: driver.Size{Width: 120, Height: 350}}},
	}})
	check("viewport grew to fit", false, 0, false)
}
