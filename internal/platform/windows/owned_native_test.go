//go:build windows

package windows

import (
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestOwnedWindowsFollowVisibility exercises Win32 ownership, stacking and
// visibility through nested owners, minimization and independent child hides.
func TestOwnedWindowsFollowVisibility(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	type handles struct {
		cx                                *core.Scope
		parent, child, grandchild, hidden *core.Window
	}
	opened := make(chan handles, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		view := func(*core.Scope) core.Node { return core.View{} }
		opts := func(title string, parent *core.Window) core.WindowOptions {
			return core.WindowOptions{Title: title, Width: 160, Height: 120, Parent: parent}
		}
		initialOpts := opts("nsgo-owned-initial-parent", nil)
		initialOpts.Hidden = true
		initialParent := cx.OpenWindow(initialOpts, view)
		cx.OpenWindow(opts("nsgo-owned-initial-child", initialParent), view)
		parent := cx.OpenWindow(opts("nsgo-owned-parent", nil), view)
		child := cx.OpenWindow(opts("nsgo-owned-child", parent), view)
		grandchild := cx.OpenWindow(opts("nsgo-owned-grandchild", child), view)
		hiddenOpts := opts("nsgo-owned-hidden", parent)
		hiddenOpts.Hidden = true
		hidden := cx.OpenWindow(hiddenOpts, view)
		cx.OpenWindow(opts("nsgo-owned-other", nil), view)
		opened <- handles{cx, parent, child, grandchild, hidden}
	})
	rt := startRunThread(t, app, Options{Title: "nsgo-owned-app", Width: 120, Height: 80, Hidden: true})
	root := waitForWindow(t, "nsgo-owned-app", rt.done)
	rt.setHWND(root)
	parent := waitForWindow(t, "nsgo-owned-parent", rt.done)
	child := waitForWindow(t, "nsgo-owned-child", rt.done)
	grandchild := waitForWindow(t, "nsgo-owned-grandchild", rt.done)
	hidden := waitForWindow(t, "nsgo-owned-hidden", rt.done)
	other := waitForWindow(t, "nsgo-owned-other", rt.done)
	initialParent := waitForWindow(t, "nsgo-owned-initial-parent", rt.done)
	initialChild := waitForWindow(t, "nsgo-owned-initial-child", rt.done)
	h := <-opened
	shown := func(hwnd uintptr) bool { r, _, _ := isWindowVisible.Call(hwnd); return r != 0 }
	wait := func(what string, ready func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			ok := false
			onMain(t, root, func(*window) { ok = ready() })
			if ok {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	onMain(t, root, func(*window) {
		if shown(initialChild) {
			t.Error("a child opened through its initially hidden owner")
		}
		showWindow.Call(initialParent, swShowNA)
	})
	wait("initially suppressed child did not return", func() bool { return shown(initialChild) })
	onMain(t, root, func(*window) {
		const gwOwner = 4
		for hwnd, want := range map[uintptr]uintptr{parent: 0, child: parent, grandchild: child, hidden: parent, other: 0} {
			owner, _, _ := getWindowProc.Call(hwnd, gwOwner)
			if owner != want {
				t.Errorf("owner of %x = %x, want %x", hwnd, owner, want)
			}
			style, _, _ := getWindowLongPtrW.Call(hwnd, gwlStyle)
			if style&wsChild != 0 {
				t.Error("owned window became an embedded child")
			}
		}
	})
	wait("initial visibility differs", func() bool {
		return shown(parent) && shown(child) && shown(grandchild) && !shown(hidden) && shown(other)
	})
	// Raising an owner must leave its child above it in the native Z order.
	onMain(t, parent, func(w *window) { w.orderFront() })
	onMain(t, root, func(*window) {
		const gwHwndPrev = 3
		found := false
		for at, _, _ := getWindowProc.Call(parent, gwHwndPrev); at != 0; at, _, _ = getWindowProc.Call(at, gwHwndPrev) {
			if at == child {
				found = true
				break
			}
		}
		if !found {
			t.Error("owned child fell behind its owner")
		}
	})
	h.cx.Post(h.parent.Hide)
	wait("children stayed visible with hidden owner", func() bool {
		return !shown(parent) && !shown(child) && !shown(grandchild) && !shown(hidden) && shown(other)
	})
	h.cx.Post(h.parent.Show)
	wait("visible descendants did not return", func() bool { return shown(parent) && shown(child) && shown(grandchild) && !shown(hidden) })
	onMain(t, parent, func(w *window) { w.minimize() })
	wait("minimization did not hide descendants", func() bool { return isIconicWindow(parent) && !shown(child) && !shown(grandchild) && !shown(hidden) })
	onMain(t, parent, func(*window) { showWindow.Call(parent, swRestore) })
	wait("restore did not return descendants", func() bool { return !isIconicWindow(parent) && shown(child) && shown(grandchild) && !shown(hidden) })
	h.cx.Post(func() { h.child.Hide(); h.parent.Hide() })
	wait("explicit hides did not reach native windows", func() bool { return !shown(parent) && !shown(child) && !shown(grandchild) })
	h.cx.Post(h.parent.Show)
	wait("owner did not return", func() bool { return shown(parent) })
	onMain(t, root, func(*window) {
		if shown(child) || shown(grandchild) || shown(hidden) {
			t.Error("restore resurrected an explicitly hidden child")
		}
	})
	h.cx.Post(func() { h.parent.Hide(); h.child.Show(); h.hidden.Show() })
	wait("owner did not hide again", func() bool { return !shown(parent) })
	onMain(t, root, func(*window) {
		if shown(child) || shown(grandchild) || shown(hidden) {
			t.Error("show escaped a hidden owner")
		}
	})
	h.cx.Post(h.parent.Show)
	wait("pending child shows did not follow restore", func() bool { return shown(parent) && shown(child) && shown(grandchild) && shown(hidden) })
	onMain(t, parent, func(*window) { showWindow.Call(parent, swHide) })
	wait("native hide did not hide descendants", func() bool { return !shown(child) && !shown(grandchild) && !shown(hidden) && shown(other) })
	onMain(t, parent, func(*window) { showWindow.Call(parent, swShowNA) })
	wait("native restore did not restore descendants", func() bool { return shown(child) && shown(grandchild) && shown(hidden) })
	h.cx.Post(h.parent.Close)
	wait("close left owned native windows", func() bool {
		return windows[parent] == nil && windows[child] == nil && windows[grandchild] == nil && windows[hidden] == nil && shown(other)
	})
	// A later destroy batch for an already natively destroyed owned HWND is safe.
	onMain(t, other, func(w *window) { w.windowCommand(&driver.WindowCommand{Action: driver.WindowHide}) })
}

// TestOwnedWindowCentersOverParent verifies that newly opened child windows
// center over their parent within the parent's monitor work area while an
// explicit Frame still takes precedence.
func TestOwnedWindowCentersOverParent(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	ready := make(chan *core.Scope, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		ready <- cx
	})
	rt := startRunThread(t, app, Options{Title: "nsgo-owned-center-app", Width: 120, Height: 80, Hidden: true})
	root := waitForWindow(t, "nsgo-owned-center-app", rt.done)
	rt.setHWND(root)
	cx := <-ready

	var work driver.Bounds
	onMain(t, root, func(*window) {
		placements := monitorLayout()
		if len(placements) > 0 {
			work = placements[0].display.VisibleFrame
		}
	})
	if work.Size.Width < 500 || work.Size.Height < 360 {
		t.Skipf("work area %+v too small for centering assertions", work)
	}

	view := func(*core.Scope) core.Node { return core.View{} }
	parentFrame := core.WindowFrame{
		X:      work.Origin.X + 80,
		Y:      work.Origin.Y + 60,
		Move:   true,
		Width:  360,
		Height: 260,
	}
	explicitFrame := core.WindowFrame{
		X:      work.Origin.X + 20,
		Y:      work.Origin.Y + 20,
		Move:   true,
		Width:  200,
		Height: 140,
	}
	edgeParentFrame := core.WindowFrame{
		X:      work.Origin.X + 10,
		Y:      work.Origin.Y + 10,
		Move:   true,
		Width:  160,
		Height: 120,
	}

	cx.Post(func() {
		parent := cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-parent", Frame: parentFrame}, view)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-child", Width: 180, Height: 120, Parent: parent}, view)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-hidden-bar", Width: 180, Height: 120, Parent: parent, TitleBar: core.TitleBarHidden}, view)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-explicit", Frame: explicitFrame, Parent: parent}, view)
		edgeParent := cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-edge-parent", Frame: edgeParentFrame}, view)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-center-clamped", Width: 320, Height: 220, Parent: edgeParent}, view)
	})

	parent := waitForWindow(t, "nsgo-center-parent", rt.done)
	child := waitForWindow(t, "nsgo-center-child", rt.done)
	hiddenBar := waitForWindow(t, "nsgo-center-hidden-bar", rt.done)
	explicit := waitForWindow(t, "nsgo-center-explicit", rt.done)
	edgeParent := waitForWindow(t, "nsgo-center-edge-parent", rt.done)
	clamped := waitForWindow(t, "nsgo-center-clamped", rt.done)

	abs := func(v int32) int32 {
		if v < 0 {
			return -v
		}
		return v
	}
	onMain(t, root, func(*window) {
		rectOf := func(hwnd uintptr) rect {
			var r rect
			getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			return r
		}
		pr := rectOf(parent)
		for name, hwnd := range map[string]uintptr{"child": child, "hidden title bar child": hiddenBar} {
			cr := rectOf(hwnd)
			pcx, pcy := (pr.Left+pr.Right)/2, (pr.Top+pr.Bottom)/2
			ccx, ccy := (cr.Left+cr.Right)/2, (cr.Top+cr.Bottom)/2
			if abs(pcx-ccx) > 1 || abs(pcy-ccy) > 1 {
				t.Errorf("%s rect %+v not centered over parent %+v", name, cr, pr)
			}
		}

		// Explicit Frame must take precedence over parent centering.
		er := rectOf(explicit)
		if placement, ok := placementForFrame(explicitFrame); ok {
			wantX, wantY := placement.pixel(explicitFrame.X, explicitFrame.Y)
			if abs(er.Left-wantX) > 2 || abs(er.Top-wantY) > 2 {
				t.Errorf("explicit child origin (%d,%d), want (%d,%d)", er.Left, er.Top, wantX, wantY)
			}
		}

		// A child larger than a corner-placed parent clamps inside the parent's monitor work area.
		var mi monitorInfo
		mi.Size = uint32(unsafe.Sizeof(mi))
		mon, _, _ := monitorFromWindow.Call(edgeParent, monitorDefaultNear)
		if ok, _, _ := getMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ok != 0 {
			cl := rectOf(clamped)
			if cl.Left < mi.Work.Left || cl.Top < mi.Work.Top || cl.Right > mi.Work.Right || cl.Bottom > mi.Work.Bottom {
				t.Errorf("clamped child rect %+v escaped monitor work area %+v", cl, mi.Work)
			}
		}
	})
}
