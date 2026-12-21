//go:build windows

package windows

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// TestDragAreaKeepsHoverUnderAStillPointer rests the system's own pointer
// on a window drag area inside a hidden title bar while the content keeps
// committing layouts, as a playing video's progress does: the bar around
// the drag area stays hovered, hearing no leave until the pointer leaves
// the window (#4978). It moves the pointer of an interactive desktop
// session, so it runs only with NSGO_LIVE_POINTER=1.
func TestDragAreaKeepsHoverUnderAStillPointer(t *testing.T) {
	if os.Getenv("NSGO_LIVE_POINTER") != "1" {
		t.Skip("set NSGO_LIVE_POINTER=1 in an interactive desktop session")
	}
	title := "nsgo-draghover4978-" + t.Name()
	var enter, leave, ticks atomic.Int32
	ready := make(chan *core.Scope, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: title, Width: 600, Height: 400, TitleBar: core.TitleBarHidden}, func(cx *core.Scope) core.Node {
			tick := core.NewSignal(cx, 0)
			var step func()
			step = func() {
				tick.Update(func(n int) int { return n + 1 })
				ticks.Add(1)
				cx.AfterFunc(50*time.Millisecond, step)
			}
			step()
			ready <- cx
			return core.View{Style: core.Style{FlexGrow: 1, Background: driver.RGB(0x14161c)}, Children: []core.Node{
				core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
					Children: []core.Node{core.View{StyleFunc: func() core.Style {
						return core.Style{Width: driver.Pt(driver.Points(20 + tick.Get()%40)), Height: driver.Pt(20), Background: driver.RGB(0x9fd8ff)}
					}}}},
				core.View{
					OnMouseEnter: func(core.MouseEvent) { enter.Add(1) },
					OnMouseLeave: func(core.MouseEvent) { leave.Add(1) },
					Style: core.Style{Position: core.Absolute, Top: driver.Pt(0), Left: driver.Pt(0), Right: driver.Pt(0),
						Height: driver.Pt(34), Direction: core.Row, Background: driver.RGB(0xdd3333)},
					Children: []core.Node{
						core.View{Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn}, Style: core.Style{FlexGrow: 1}},
						core.View{Style: core.Style{Width: driver.Pt(150)}, OnPress: func(core.PressEvent) {}},
					}},
			}}
		})
	})
	root := startAppWith(t, app, Options{Title: "nsgo-draghover4978-host-" + t.Name(), Width: 200, Height: 100, Hidden: true})
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("the window did not render")
	}
	var top uintptr
	for deadline := time.Now().Add(5 * time.Second); top == 0; time.Sleep(20 * time.Millisecond) {
		top = ffi.FindWindowW(nil, wide(title))
		if top == 0 && time.Now().After(deadline) {
			t.Fatalf("no window %q", title)
		}
	}
	var scale float64
	onMain(t, root, func(*window) {
		ffi.SetWindowPos(top, 0, 100, 100, 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		scale = windows[top].scale
	})
	ffi.SetForegroundWindow(top)
	time.Sleep(100 * time.Millisecond)
	move := func(x, y float64) {
		o := point{}
		ffi.ClientToScreen(top, unsafe.Pointer(&o))
		ffi.SetCursorPos(uintptr(o.X+int32(x*scale)), uintptr(o.Y+int32(y*scale)))
		time.Sleep(40 * time.Millisecond)
	}
	// Each still spot hears one enter and keeps it while layouts commit.
	for _, at := range []struct {
		name string
		x, y float64
	}{{"content", 300, 200}, {"drag area", 200, 17}, {"control", 520, 17}, {"drag area again", 100, 20}} {
		move(700, 500)
		time.Sleep(150 * time.Millisecond)
		e0, l0 := enter.Load(), leave.Load()
		move(at.x, at.y)
		t0 := ticks.Load()
		time.Sleep(1500 * time.Millisecond)
		if n := ticks.Load() - t0; n < 10 {
			t.Fatalf("%s: only %d commits while the pointer rested", at.name, n)
		}
		if at.y > 34 {
			// Below the bar, it hears nothing.
			if got, left := enter.Load()-e0, leave.Load()-l0; got != 0 || left != 0 {
				t.Errorf("%s: the bar heard %d enters and %d leaves under a pointer below it", at.name, got, left)
			}
			continue
		}
		if got, left := enter.Load()-e0, leave.Load()-l0; got != 1 || left != 0 {
			t.Errorf("%s: the bar heard %d enters and %d leaves under a still pointer, want 1 and 0", at.name, got, left)
		}
		if strings.HasPrefix(at.name, "drag area") {
			// Re-picking over a drag area asks for the non-client leave, as a client one would come at once.
			onMain(t, top, func(w *window) {
				if w.tracking || !w.chrome.tracking {
					t.Errorf("%s: client leave tracked %v, non-client %v after the re-picks, want false and true", at.name, w.tracking, w.chrome.tracking)
				}
			})
		}
		l1 := leave.Load()
		move(700, 500)
		time.Sleep(200 * time.Millisecond)
		if leave.Load() != l1+1 {
			t.Errorf("%s: leaving the window gave %d leaves, want 1", at.name, leave.Load()-l1)
		}
	}
	// Up from the content onto the drag area, never leaving the window.
	move(300, 200)
	time.Sleep(150 * time.Millisecond)
	e0, l0 := enter.Load(), leave.Load()
	for y := 190.0; y >= 20; y -= 10 {
		move(300, y)
	}
	time.Sleep(1500 * time.Millisecond)
	if got, left := enter.Load()-e0, leave.Load()-l0; got != 1 || left != 0 {
		t.Errorf("from the content: the bar heard %d enters and %d leaves under a still pointer, want 1 and 0", got, left)
	}
	move(700, 500)
}
