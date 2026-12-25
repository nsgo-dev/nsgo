package nsgotest_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSimulateSystemWakeAcrossWindowsAndMinimize(t *testing.T) {
	var appWakes, mainWakes, secondaryWakes []int

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		cx.Effect(func() {
			appWakes = append(appWakes, desktop.SystemWakes(cx))
		})
		desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Secondary"}, func(cx *core.Scope) core.Node {
			cx.Effect(func() {
				secondaryWakes = append(secondaryWakes, desktop.SystemWakes(cx))
			})
			return core.Text{
				TestID:      "sec-wakes",
				ContentFunc: func() string { return fmt.Sprintf("%d", desktop.SystemWakes(cx)) },
			}
		})
		cx.SetMainView(func(cx *core.Scope) core.Node {
			cx.Effect(func() {
				mainWakes = append(mainWakes, desktop.SystemWakes(cx))
			})
			return core.Text{
				TestID:      "main-wakes",
				ContentFunc: func() string { return fmt.Sprintf("%d", desktop.SystemWakes(cx)) },
			}
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac}))

	secondary := app.Surface("title:Secondary")

	// Switching windows, minimizing and restoring do not advance SystemWakes.
	app.SetWindowEnvironment("", func(env *core.Environment) { env.Lifecycle, env.Minimized = core.LifecycleBackground, true })
	app.SetWindowEnvironment("Secondary", func(env *core.Environment) { env.Lifecycle = core.LifecycleInactive })
	app.SetWindowEnvironment("", func(env *core.Environment) { env.Lifecycle, env.Minimized = core.LifecycleActive, false })
	app.SetWindowEnvironment("Secondary", func(env *core.Environment) { env.Lifecycle = core.LifecycleActive })

	if app.Find("id:main-wakes").Text != "0" || secondary.Find("id:sec-wakes").Text != "0" {
		t.Fatalf("minimize/restore changed wake counts: main=%q sec=%q", app.Find("id:main-wakes").Text, secondary.Find("id:sec-wakes").Text)
	}

	// SimulateSystemWake advances the shared app wake count across the app and all open surfaces.
	app.SimulateSystemWake()
	app.SimulateSystemWake()

	if got := app.Find("id:main-wakes").Text; got != "2" {
		t.Fatalf("main-wakes = %q, want 2", got)
	}
	if got := secondary.Find("id:sec-wakes").Text; got != "2" {
		t.Fatalf("sec-wakes = %q, want 2", got)
	}
	if !slices.Equal(appWakes, []int{0, 1, 2}) || !slices.Equal(mainWakes, []int{0, 1, 2}) || !slices.Equal(secondaryWakes, []int{0, 1, 2}) {
		t.Fatalf("wakes: app=%v main=%v sec=%v, want [0 1 2]", appWakes, mainWakes, secondaryWakes)
	}
}
