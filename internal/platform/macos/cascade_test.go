//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestWindowsCascade opens windows one after the other: each shows its title bar beside the one in front and stays on the screen, while the main window, one at a frame and one over its parent open where they are asked to.
func TestWindowsCascade(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		screen := objc.ID(apple.Class("NSScreen")).Send(sel("mainScreen"))
		if screen == 0 {
			t.Skip("no screen")
		}
		area := objc.Send[apple.CGRect](screen, sel("visibleFrame"))
		app := newSurface(Options{}, false)
		app.engine = engine.Start(app, func(*core.Scope) core.Node { return core.View{} }, engine.Options{})
		defer app.destroy()
		id := uint32(0)
		open := func(cfg driver.SurfaceConfig) *surface {
			id++
			cfg.ID, cfg.Width, cfg.Height, cfg.Title = id, 400, 300, "Cascade"
			app.openSurface(cfg)
			for s := range surfaces {
				if s.windowOwner == app && s.id == id {
					return s
				}
			}
			t.Fatalf("surface %d did not open", id)
			return nil
		}
		frame := func(s *surface) apple.CGRect { return objc.Send[apple.CGRect](s.window, sel("frame")) }
		beside := func(s, front *surface) {
			t.Helper()
			f, g := frame(s), frame(front)
			if right, down := f.Origin.X-g.Origin.X, g.Origin.Y-f.Origin.Y; right < 10 || right > 60 || down < 10 || down > 60 {
				t.Errorf("window %d opened %v points right of and %v below window %d", s.id, right, down, front.id)
			}
		}

		main := open(driver.SurfaceConfig{Main: true})
		defer main.destroy()
		centered := frame(main)
		main.window.Send(sel("center"))
		if got := frame(main); got != centered {
			t.Errorf("the main window opened at %v, centered it is at %v", centered, got)
		}
		// Nothing has shown yet: the newest window will be in front.
		second := open(driver.SurfaceConfig{})
		defer second.destroy()
		beside(second, main)
		third := open(driver.SurfaceConfig{})
		defer third.destroy()
		beside(third, second)
		if got := frame(main); got != centered {
			t.Errorf("opening windows moved the main window to %v", got)
		}

		child := open(driver.SurfaceConfig{Parent: main.id})
		defer child.destroy()
		if f := frame(child); f.Origin != centered.Origin {
			t.Errorf("the window over its parent opened at %v, its parent is at %v", f, centered)
		}
		placed := open(driver.SurfaceConfig{Frame: driver.WindowFrame{Move: true, X: 90, Y: 120, Width: 400, Height: 300}})
		defer placed.destroy()
		if f := placed.windowFrame(); f.X != 90 || f.Y != 120 {
			t.Errorf("the window at 90, 120 opened at %v, %v", f.X, f.Y)
		}

		// Shown, the window in front is the one the user last brought there.
		for _, s := range []*surface{main, second, third, child, placed} {
			s.showFirst = false
		}
		for _, s := range []*surface{third, main, second} {
			s.window.Send(sel("orderFrontRegardless"))
		}
		front := open(driver.SurfaceConfig{})
		defer front.destroy()
		beside(front, second)

		last := front
		for range 60 {
			s := open(driver.SurfaceConfig{})
			defer s.destroy()
			f := frame(s)
			if f.Origin.X < area.Origin.X || f.Origin.X+f.Size.Width > area.Origin.X+area.Size.Width || f.Origin.Y < area.Origin.Y || f.Origin.Y+f.Size.Height > area.Origin.Y+area.Size.Height {
				t.Errorf("window %d opened at %v, off the screen's %v", s.id, f, area)
			}
			if f.Origin == frame(last).Origin {
				t.Errorf("window %d opened exactly over the one in front, at %v", s.id, f)
			}
			last = s
		}
		if t.Failed() {
			t.Logf("the screen shows %v", area)
		}
	})
}
