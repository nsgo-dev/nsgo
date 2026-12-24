//go:build linux && !android

package linux

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// contentSize returns the size GTK gave the surface.
func (w *window) contentSize(t *testing.T) (width, height int32) {
	w.onLoop(t, func() { width, height = gtkWidgetGetWidth(w.surface), gtkWidgetGetHeight(w.surface) })
	return
}

// TestSetFrameSizesAFixedWindow holds SetWindowFrame to a window its user cannot resize, both larger and smaller, one change after another. Constraints set along with a frame keep it.
func TestSetFrameSizesAFixedWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	for _, fixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("fixed=%v", fixed), func(t *testing.T) {
			c := driver.WindowConstraints{NoResize: fixed, NoMaximize: true}
			w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-fixed-frame", Width: 300, Height: 200, Constraints: c})
			for i, to := range []driver.WindowFrame{{Width: 420, Height: 320}, {Width: 240, Height: 160}, {Width: 260, Height: 180}} {
				w.onLoop(t, func() {
					w.setFrame(to)
					if i == 2 {
						c.MinWidth = 50
						w.setConstraints(c)
					}
				})
				waitFrameCondition(t, fmt.Sprintf("the window did not take the frame %vx%v", to.Width, to.Height), func() (ok bool) {
					w.onLoop(t, func() {
						ok = gtkWidgetGetAllocatedWidth(w.win) == int32(to.Width) && gtkWidgetGetAllocatedHeight(w.win) == int32(to.Height)
					})
					return
				})
				time.Sleep(200 * time.Millisecond) // A Wayland compositor may still answer for the last size.
			}
		})
	}
}

// TestConstraintsKeepTheContentsSize changes constraints the content meets, which leave it its size under a menu bar and GTK's title bar, whether they bring a title bar, fix the window or let it resize again.
func TestConstraintsKeepTheContentsSize(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	for _, menu := range []bool{false, true} {
		t.Run(fmt.Sprintf("menu=%v", menu), func(t *testing.T) {
			w := startTestWindow(t, func(cx *core.Scope) core.Node {
				if menu {
					cx.SetApplicationMenu([]core.MenuItem{{Label: "File", Items: []core.MenuItem{{Label: "Open", OnSelect: func() {}}}}})
				}
				return core.View{}
			}, Options{Title: "nsgo-menu-constraints", Width: 300, Height: 260})
			waitFrameCondition(t, "the window was not laid out", func() (ok bool) {
				w.onLoop(t, func() { ok = gtkWidgetGetWidth(w.surface) > 0 && (w.menuBar != 0) == menu })
				return
			})
			time.Sleep(200 * time.Millisecond)
			width, height := w.contentSize(t)
			for _, c := range []driver.WindowConstraints{
				{MinWidth: 100}, {MinWidth: 101}, {MinWidth: 101, NoMaximize: true}, {NoResize: true}, {MinHeight: 50}, {},
			} {
				w.onLoop(t, func() { w.setConstraints(c) })
				time.Sleep(200 * time.Millisecond)
				if gotWidth, gotHeight := w.contentSize(t); gotWidth != width || gotHeight != height {
					t.Fatalf("content is %dx%d after %+v, want %dx%d", gotWidth, gotHeight, c, width, height)
				}
			}
		})
	}
}
