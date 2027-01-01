//go:build darwin && !ios

package macos

import (
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestPanelShowAtAlignAndReportedFrameNative(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		all := displays()
		if len(all) == 0 {
			t.Skip("no native display")
		}
		vis := all[0].VisibleFrame
		if vis.Size.Width < 400 || vis.Size.Height < 300 {
			t.Skipf("display visible frame too small: %+v", vis)
		}

		type handle struct {
			panel *core.Window
			app   *core.Scope
		}
		ready := make(chan handle, 1)
		var reportedInside, reportedWindow atomic.Value
		reportedInside.Store(core.WindowFrame{})
		reportedWindow.Store(core.WindowFrame{})

		owner := newSurface(Options{Width: 320, Height: 200}, false)
		owner.engine = engine.Start(owner, core.AppRoot(func(cx *core.Scope) {
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			var p *core.Window
			p = cx.OpenPanel(core.PanelOptions{Width: 340, Height: 200, NoActivate: true, Transparent: true}, func(inside *core.Scope) core.Node {
				inside.Effect(func() {
					reportedInside.Store(inside.Env().WindowFrame())
				})
				return core.View{Style: core.Style{FlexGrow: 1}}
			})
			cx.Effect(func() {
				reportedWindow.Store(p.Frame())
			})
			ready <- handle{panel: p, app: cx}
		}), engine.Options{Size: driver.Size{Width: 320, Height: 200}, Environment: owner.environment(), Windows: &engine.WindowOptions{Width: 320, Height: 200}})
		defer owner.destroy()

		h := <-ready
		var panelSurf *surface
		defer func() {
			if panelSurf != nil {
				panelSurf.destroy()
			}
		}()
		if !panelTestPump(func() bool {
			for s := range surfaces {
				if s.windowOwner == owner && s.kind == driver.SurfacePanel {
					panelSurf = s
					return int(s.root) < len(s.views) && s.views[s.root] != nil && s.views[s.root].framed
				}
			}
			return false
		}, 3*time.Second) {
			t.Fatal("native panel did not mount")
		}

		approx := func(a, b driver.WindowFrame) bool {
			return a.Move == b.Move &&
				math.Abs(float64(a.X-b.X)) <= 0.5 &&
				math.Abs(float64(a.Y-b.Y)) <= 0.5 &&
				math.Abs(float64(a.Width-b.Width)) <= 0.5 &&
				math.Abs(float64(a.Height-b.Height)) <= 0.5
		}

		check := func(name string, anchor driver.Bounds, align core.Align, wantOrigin driver.Point) {
			t.Helper()
			want := driver.WindowFrame{X: wantOrigin.X, Y: wantOrigin.Y, Move: true, Width: 340, Height: 200}
			h.app.Post(func() {
				if err := h.panel.ShowAt(anchor, core.PlaceBottom, align); err != nil {
					t.Errorf("%s: ShowAt: %v", name, err)
				}
			})
			if !panelTestPump(func() bool {
				real := screenWindowFrame(panelSurf.window)
				in := reportedInside.Load().(core.WindowFrame)
				win := reportedWindow.Load().(core.WindowFrame)
				return objc.Send[bool](panelSurf.window, sel("isVisible")) &&
					approx(real, want) && approx(in, real) && approx(win, real)
			}, 3*time.Second) {
				real := screenWindowFrame(panelSurf.window)
				in := reportedInside.Load().(core.WindowFrame)
				win := reportedWindow.Load().(core.WindowFrame)
				t.Fatalf("%s: want %+v, real %+v, Window.Frame %+v, Env.WindowFrame %+v", name, want, real, win, in)
			}
		}

		// 24pt icon near the right screen edge: right edge aligns with the icon's right edge.
		icon := driver.Bounds{
			Origin: driver.Point{X: vis.Origin.X + vis.Size.Width - 60, Y: vis.Origin.Y},
			Size:   driver.Size{Width: 24, Height: 24},
		}
		wantEnd, _ := driver.PlaceWindow(icon, driver.Size{Width: 340, Height: 200}, vis, driver.WindowPlaceBottom, driver.WindowAlignEnd)
		if gotRight, iconRight := wantEnd.X+340, icon.Origin.X+icon.Size.Width; gotRight != iconRight {
			t.Fatalf("expected right edge %v to match icon right edge %v", gotRight, iconRight)
		}
		check("end aligned", icon, core.AlignEnd, wantEnd)

		// Extend 8pt past the edge, keeping the icon's center on this display
		// even when another display starts at its right edge.
		right := vis.Origin.X + vis.Size.Width
		clamped := icon
		clamped.Origin.X = right - 16
		check("end aligned clamped", clamped, core.AlignEnd, driver.Point{X: right - 340, Y: wantEnd.Y})

		// Once the center crosses onto a neighboring display, that display's
		// visible frame constrains the very same alignment.
		across := icon
		across.Origin.X = all[0].Frame.Origin.X + all[0].Frame.Size.Width - 10
		center := driver.Point{X: across.Origin.X + across.Size.Width/2, Y: across.Origin.Y + across.Size.Height/2}
		for _, d := range all[1:] {
			if d.Frame.Contains(center) {
				want, _ := driver.PlaceWindow(across, driver.Size{Width: 340, Height: 200}, d.VisibleFrame, driver.WindowPlaceBottom, driver.WindowAlignEnd)
				check("end aligned on adjacent display", across, core.AlignEnd, want)
				break
			}
		}

		// Start alignment near the left edge aligns left edges.
		leftIcon := driver.Bounds{
			Origin: driver.Point{X: vis.Origin.X + 40, Y: vis.Origin.Y},
			Size:   driver.Size{Width: 24, Height: 24},
		}
		wantStart, _ := driver.PlaceWindow(leftIcon, driver.Size{Width: 340, Height: 200}, vis, driver.WindowPlaceBottom, driver.WindowAlignStart)
		check("start aligned", leftIcon, core.AlignStart, wantStart)
	})
}
