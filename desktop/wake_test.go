package desktop_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSystemWakesConnectionCheckAndDisposal(t *testing.T) {
	var showWatcher *core.Signal[bool]
	var checks int
	var seen []int

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		showWatcher = core.NewSignal(cx, true)
		return core.View{
			Children: []core.Node{
				core.Text{
					TestID: "count",
					ContentFunc: func() string {
						return fmt.Sprintf("wakes=%d", desktop.SystemWakes(cx))
					},
				},
				core.Show{
					When: showWatcher.Get,
					Then: func(cx *core.Scope) core.Node {
						last := desktop.SystemWakes(cx)
						cx.Effect(func() {
							n := desktop.SystemWakes(cx)
							seen = append(seen, n)
							if n > last {
								last = n
								checks++
							}
						})
						return core.View{TestID: "watcher"}
					},
				},
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac, Lifecycle: core.LifecycleActive}))

	if got := app.Find("id:count").Text; got != "wakes=0" {
		t.Fatalf("initial text = %q, want wakes=0", got)
	}
	if checks != 0 || !slices.Equal(seen, []int{0}) {
		t.Fatalf("initial observer state: checks=%d seen=%v, want 0 [0]", checks, seen)
	}

	// Switching windows, minimizing and restoring leave SystemWakes unchanged.
	app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac, Lifecycle: core.LifecycleInactive})
	app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac, Lifecycle: core.LifecycleBackground, Minimized: true})
	app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac, Lifecycle: core.LifecycleActive, Minimized: false})
	if got := app.Find("id:count").Text; got != "wakes=0" {
		t.Fatalf("after lifecycle transitions text = %q, want wakes=0", got)
	}
	if checks != 0 {
		t.Fatalf("lifecycle transitions ran %d connection checks, want 0", checks)
	}

	// First simulated wake while active triggers exactly one connection check.
	app.SimulateSystemWake()
	if got := app.Find("id:count").Text; got != "wakes=1" {
		t.Fatalf("after 1st wake text = %q, want wakes=1", got)
	}
	if checks != 1 || !slices.Equal(seen, []int{0, 1}) {
		t.Fatalf("after 1st wake: checks=%d seen=%v, want 1 [0 1]", checks, seen)
	}

	// Second simulated wake while still active advances to 2.
	app.SimulateSystemWake()
	if got := app.Find("id:count").Text; got != "wakes=2" {
		t.Fatalf("after 2nd wake text = %q, want wakes=2", got)
	}
	if checks != 2 || !slices.Equal(seen, []int{0, 1, 2}) {
		t.Fatalf("after 2nd wake: checks=%d seen=%v, want 2 [0 1 2]", checks, seen)
	}

	// Disposing the watcher stops further connection checks while the count still advances.
	app.Post(func() { showWatcher.Set(false) })
	app.Settle()
	app.SimulateSystemWake()
	if got := app.Find("id:count").Text; got != "wakes=3" {
		t.Fatalf("after 3rd wake text = %q, want wakes=3", got)
	}
	if checks != 2 || !slices.Equal(seen, []int{0, 1, 2}) {
		t.Fatalf("disposed watcher ran again: checks=%d seen=%v, want 2 [0 1 2]", checks, seen)
	}
}

func TestSystemWakesStableOnNonDesktopPlatforms(t *testing.T) {
	var wakes []int
	var lifecycles []core.Lifecycle

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { wakes = append(wakes, desktop.SystemWakes(cx)) })
		cx.Effect(func() { lifecycles = append(lifecycles, cx.Env().Lifecycle()) })
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleActive}))

	app.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleInactive})
	app.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleBackground})
	app.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleActive})

	if !slices.Equal(wakes, []int{0}) {
		t.Fatalf("non-desktop wakes = %v, want stable [0]", wakes)
	}
	want := []core.Lifecycle{core.LifecycleActive, core.LifecycleInactive, core.LifecycleBackground, core.LifecycleActive}
	if !slices.Equal(lifecycles, want) {
		t.Fatalf("non-desktop lifecycles = %v, want %v", lifecycles, want)
	}
}
