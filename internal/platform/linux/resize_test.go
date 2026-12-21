//go:build linux && !android

package linux

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestSurfaceAllocationReportsResizeAsynchronously exercises real window resizes
// through GTK's size_allocate vfunc: size_allocate reports each new size to the
// engine without blocking, and the idle mount path applies the layout, native
// widget allocations, and rendered pixels for every size.
func TestSurfaceAllocationReportsResizeAsynchronously(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, resizeTestApp, Options{Width: 240, Height: 160})
	w.onLoop(t, func() { ffi.GtkWindowSetDecorated(w.win, 0) })
	waitResizeApp(t, w)
	for _, size := range []driver.Size{{Width: 320, Height: 200}, {Width: 180, Height: 140}, {Width: 280, Height: 180}} {
		resizeTestWindow(t, w, size)
		w.onLoop(t, func() {
			checkResizeAllocation(t, w, size)
		})
	}
}

// TestWindowDestroyDuringAllocationWaitsForGTK verifies that a queued
// WindowDestroy batch is not drained synchronously inside GTK's size_allocate,
// keeping the surface alive until GTK returns and destroying the window on the
// following main-loop turn.
func TestWindowDestroyDuringAllocationWaitsForGTK(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-destroyed", Width: 160, Height: 120}, resizeTestApp)
	})
	w := startTestWindow(t, app, Options{Title: "nsgo-app", Width: 120, Height: 80, Hidden: true})
	defer w.onLoop(t, w.close)
	var opened *window
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() {
			windowHandles.Range(func(_, v any) bool {
				if o := v.(*window); !o.primary && !o.embedded && o.win != 0 && o.kind == driver.SurfaceWindow && o.view(o.root) != nil {
					opened = o
				}
				return opened == nil
			})
		})
		if opened != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the window did not open")
		}
	}
	w.onLoop(t, func() {
		opened.Mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemWindow, Payload: &driver.WindowCommand{Action: driver.WindowDestroy}}}})
		ffi.GtkWidgetAllocate(opened.surface, 220, 150, -1, 0)
		if opened.win == 0 || opened.surface == 0 {
			t.Error("WindowDestroy released the surface GTK was allocating")
		}
	})
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var gone bool
		w.onLoop(t, func() {
			_, registered := windowHandles.Load(opened.handle)
			gone = opened.win == 0 && opened.surface == 0 && !registered
		})
		if gone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the window was not destroyed after the allocation returned")
		}
	}
}

func resizeTestApp(cx *core.Scope) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, Background: core.RGB(0xff0000)}, Children: []core.Node{
		core.View{TestID: "edge", StyleFunc: func() core.Style {
			size := cx.Env().Window()
			return abs(size.Width-20, size.Height-20, 20, 20, core.RGB(0x0000ff))
		}},
	}}
}

func waitResizeApp(t *testing.T, w *window) {
	t.Helper()
	waitPixels(t, w, "the app's initial layout", func(p pixels) bool {
		return isColor(p.at(p.width-10, p.height-10), 0x0000ff)
	})
}

func resizeTestWindow(t *testing.T, w *window, size driver.Size) {
	t.Helper()
	w.onLoop(t, func() {
		ffi.GtkWindowSetDefaultSize(w.win, int32(size.Width), int32(size.Height))
	})
	waitResizeSettled(t, w, size)
}

func waitResizeSettled(t *testing.T, w *window, size driver.Size) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var settled bool
		w.onLoop(t, func() {
			root := w.view(w.root)
			if root == nil || root.widget == 0 {
				return
			}
			settled = w.lastWidth == size.Width && w.lastHeight == size.Height &&
				root.frame.Size == size &&
				gtkWidgetGetWidth(w.surface) == int32(size.Width) &&
				gtkWidgetGetHeight(w.surface) == int32(size.Height) &&
				gtkWidgetGetWidth(root.widget) == int32(size.Width) &&
				gtkWidgetGetHeight(root.widget) == int32(size.Height)
		})
		if settled {
			return
		}
		if time.Now().After(deadline) {
			var lw, lh, rw, rh, sw, sh, nw, nh float64
			w.onLoop(t, func() {
				lw, lh = float64(w.lastWidth), float64(w.lastHeight)
				sw, sh = float64(gtkWidgetGetWidth(w.surface)), float64(gtkWidgetGetHeight(w.surface))
				if r := w.view(w.root); r != nil {
					rw, rh = float64(r.frame.Size.Width), float64(r.frame.Size.Height)
					if r.widget != 0 {
						nw, nh = float64(gtkWidgetGetWidth(r.widget)), float64(gtkWidgetGetHeight(r.widget))
					}
				}
			})
			t.Fatalf("surface resize did not settle at %v: last=%vx%v surf=%vx%v root=%vx%v native=%vx%v",
				size, lw, lh, sw, sh, rw, rh, nw, nh)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func checkResizeAllocation(t *testing.T, w *window, size driver.Size) {
	t.Helper()
	root := w.view(w.root)
	if root == nil || root.frame.Size != size {
		t.Errorf("root layout does not match %v", size)
		return
	}
	if width, height := gtkWidgetGetWidth(root.widget), gtkWidgetGetHeight(root.widget); width != int32(size.Width) || height != int32(size.Height) {
		t.Errorf("native root allocation = %dx%d, want %v", width, height, size)
	}
	width, height := int32(size.Width), int32(size.Height)
	surface := ffi.CairoImageSurfaceCreate(0, width, height)
	defer ffi.CairoSurfaceDestroy(surface)
	cr := ffi.CairoCreate(surface)
	defer ffi.CairoDestroy(cr)
	snap := ffi.GtkSnapshotNew()
	viewSnapshotCallback(w.surface, snap)
	if node := ffi.GtkSnapshotFreeToNode(snap); node != 0 {
		ffi.GskRenderNodeDraw(node, cr)
		gskRenderNodeUnref(node)
	}
	ffi.CairoSurfaceFlush(surface)
	stride := int(ffi.CairoImageSurfaceGetStride(surface))
	data := (*[1 << 30]byte)(cPointer(ffi.CairoImageSurfaceGetData(surface)))[:stride*int(height)]
	p := pixels{data: data, stride: stride, width: int(width), height: int(height)}
	if !isColor(p.at(p.width-10, p.height-10), 0x0000ff) || !isColor(p.at(p.width-30, p.height-10), 0xff0000) {
		t.Errorf("snapshot did not lay out the bottom right marker at %v", size)
	}
}

// TestSurfaceResizeStormDoesNotBlockAndAppliesLatestSize holds the engine while
// GTK allocates a burst of sizes: none of the allocations wait on the engine
// (whether inside a mount batch or not), and once the engine resumes the idle
// commit applies the latest allocated size with no stale size left behind.
func TestSurfaceResizeStormDoesNotBlockAndAppliesLatestSize(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	ready := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return resizeTestApp(cx)
	}, Options{Width: 240, Height: 160})
	w.onLoop(t, func() { ffi.GtkWindowSetDecorated(w.win, 0) })
	waitResizeApp(t, w)
	cx := <-ready
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	cx.Post(func() { close(held); <-release })
	select {
	case <-held:
	case <-time.After(5 * time.Second):
		t.Fatal("the engine did not enter the held handler")
	}
	w.onLoop(t, func() {
		// Reporting sizes during a mount batch or across a rapid resize storm
		// must never block GTK's size_allocate on the engine.
		start := time.Now()
		w.applying = true
		for i := range 12 {
			w.resize(driver.Size{Width: driver.Points(250 + i), Height: 160})
		}
		w.applying = false
		for i := range 20 {
			ffi.GtkWidgetAllocate(w.surface, int32(260+i*4), int32(170+i*2), -1, 0)
		}
		if elapsed := time.Since(start); elapsed >= 100*time.Millisecond {
			t.Errorf("resize storm blocked GTK's allocation for %v while engine was held", elapsed)
		}
	})
	unblock()
	w.engine.Sync()
	waitPixels(t, w, "the last reported size after the engine resumes", func(p pixels) bool {
		return isColor(p.at(p.width-10, p.height-10), 0x0000ff)
	})
	w.onLoop(t, func() {
		// The window manager may have allocated the surface again; the idle commit must agree with its most recent allocation in either case.
		size := driver.Size{Width: w.lastWidth, Height: w.lastHeight}
		if root := w.view(w.root); root == nil || root.frame.Size != size {
			t.Errorf("late layout does not match the most recent allocation %v", size)
		}
	})
	finalSize := driver.Size{Width: 300, Height: 190}
	resizeTestWindow(t, w, finalSize)
	w.onLoop(t, func() {
		checkResizeAllocation(t, w, finalSize)
	})
}

// TestApplyBatchesDoesNotDrainRecursively keeps batches queued when GTK's native calls allocate another surface while a batch is being applied.
func TestApplyBatchesDoesNotDrainRecursively(t *testing.T) {
	w := &window{applying: true}
	batch := &driver.MountBatch{}
	w.batches.Push(batch)
	w.applyBatches()
	if batches := w.batches.Drain(); len(batches) != 1 || batches[0] != batch {
		t.Error("a recursive mount drain lost the pending batch")
	}
}

// TestSurfaceResizePlacesNestedChildrenInFixedContainer verifies that resizing
// a window asynchronously lays out and places both resized row children and
// descendants inside an unchanged-size container once the idle commit applies.
func TestSurfaceResizePlacesNestedChildrenInFixedContainer(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const (
		red, blue, green, yellow = 0xff0000, 0x0000ff, 0x00ff00, 0xffff00
		left, strip              = 160, 24
	)
	app := func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, FlexGrow: 1}, Children: []core.Node{
			// Fixed-size container whose own allocation never changes on resize;
			// its child moves with the window width.
			core.View{TestID: "fixed", Style: core.Style{Width: driver.Pt(left), Height: driver.Pt(120), Background: driver.RGB(red)}, Children: []core.Node{
				core.View{TestID: "nested", StyleFunc: func() core.Style {
					size := cx.Env().Window()
					x := min(max(size.Width-220, 0), left-20)
					return abs(x, 20, 20, 20, core.RGB(yellow))
				}},
			}},
			core.View{TestID: "fill", Style: core.Style{FlexGrow: 1, Background: driver.RGB(blue)}},
			core.View{TestID: "strip", StyleFunc: func() core.Style {
				_ = cx.Env().Window()
				return core.Style{Width: driver.Pt(strip), Background: driver.RGB(green)}
			}},
		}}
	}
	w := startTestWindow(t, app, Options{Width: 300, Height: 160})
	w.onLoop(t, func() { ffi.GtkWindowSetDecorated(w.win, 0) })
	waitPixels(t, w, "the initial nested resize layout", func(p pixels) bool {
		return isColor(p.at(p.width-12, p.height/2), green) && isColor(p.at(90, 30), yellow)
	})
	viewByTestID := func(id string) *view {
		for _, v := range w.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	for _, size := range []driver.Size{{Width: 360, Height: 180}, {Width: 240, Height: 150}, {Width: 320, Height: 170}} {
		wantStripX := float32(size.Width - strip)
		wantNestedX := float32(min(max(size.Width-220, 0), left-20))
		resizeTestWindow(t, w, size)
		deadline := time.Now().Add(10 * time.Second)
		for {
			var ready bool
			w.onLoop(t, func() {
				stripView := viewByTestID("strip")
				nestedView := viewByTestID("nested")
				if stripView == nil || nestedView == nil {
					return
				}
				var sb, nb grapheneRect
				if gtkWidgetComputeBounds(stripView.widget, w.surface, &sb) == 0 ||
					gtkWidgetComputeBounds(nestedView.widget, w.surface, &nb) == 0 {
					return
				}
				ready = sb.x == wantStripX && sb.w == strip && sb.h == float32(size.Height) &&
					nb.x == wantNestedX && nb.y == 20 && nb.w == 20 && nb.h == 20
			})
			if ready {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("size %v: nested/strip native bounds did not settle", size)
			}
			time.Sleep(10 * time.Millisecond)
		}
		w.onLoop(t, func() {
			if w.allocating != 0 {
				t.Errorf("size %v: lingering allocating=%d", size, w.allocating)
			}
			width, height := int32(size.Width), int32(size.Height)
			surface := ffi.CairoImageSurfaceCreate(0, width, height)
			defer ffi.CairoSurfaceDestroy(surface)
			cr := ffi.CairoCreate(surface)
			defer ffi.CairoDestroy(cr)
			snap := ffi.GtkSnapshotNew()
			viewSnapshotCallback(w.surface, snap)
			if node := ffi.GtkSnapshotFreeToNode(snap); node != 0 {
				ffi.GskRenderNodeDraw(node, cr)
				gskRenderNodeUnref(node)
			}
			ffi.CairoSurfaceFlush(surface)
			stride := int(ffi.CairoImageSurfaceGetStride(surface))
			data := (*[1 << 30]byte)(cPointer(ffi.CairoImageSurfaceGetData(surface)))[:stride*int(height)]
			p := pixels{data: data, stride: stride, width: int(width), height: int(height)}
			if !isColor(p.at(p.width-12, p.height/2), green) || !isColor(p.at(p.width-strip-10, p.height/2), blue) {
				t.Errorf("size %v: snapshot did not place the right-edge green strip", size)
			}
			if !isColor(p.at(int(wantNestedX)+10, 30), yellow) {
				t.Errorf("size %v: snapshot did not place the nested child at x=%v", size, wantNestedX)
			}
		})
	}
}
