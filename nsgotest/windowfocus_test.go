package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// The window that opens, comes to the front or takes a step has the keyboard (core.Window.Focused), one at a time, the next in front as it hides or closes, and none while another app is in front (#6395).
func TestWindowFocusedFollowsTheFrontWindow(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	for _, os := range []core.OS{core.OSMacOS, core.OSWindows, core.OSLinux} {
		t.Run(string(os), func(t *testing.T) {
			var app *core.Scope
			var settings, panel, quiet *desktop.Window
			var focused []string
			view := func(id string) func(*core.Scope) core.Node {
				return func(*core.Scope) core.Node {
					return core.View{TestID: id, Label: id, OnPress: func(core.PressEvent) {}, Style: core.Style{Width: core.Pt(80), Height: core.Pt(40)}}
				}
			}
			a := StartApp(t, func(cx *core.Scope) {
				app = cx
				settings = desktop.OpenWindow(cx, desktop.WindowOptions{Width: 200, Height: 100, Title: "Settings"}, view("settings"))
				panel = desktop.OpenPanel(cx, desktop.PanelOptions{Width: 200, Height: 100}, view("panel"))
				quiet = desktop.OpenPanel(cx, desktop.PanelOptions{Width: 200, Height: 100, NoActivate: true}, view("quiet"))
				cx.SetMainView(view("main"))
				cx.Effect(func() {
					focused = nil
					for name, w := range map[string]*desktop.Window{"main": cx.MainWindow(), "settings": settings, "panel": panel, "quiet": quiet} {
						if w.Focused() {
							focused = append(focused, name)
						}
					}
					if len(focused) > 1 {
						t.Errorf("%q have the keyboard at once", focused)
					}
				})
			}, Environment(core.Environment{OS: os}))
			check := func(after string, want ...string) {
				t.Helper()
				if !slices.Equal(focused, want) {
					t.Fatalf("after %s %q has the keyboard, want %q", after, focused, want)
				}
			}
			do := func(fn func()) {
				t.Helper()
				a.Post(fn)
				a.Settle()
			}
			check("opening", "main")
			a.Surface("title:Settings").Press("id:settings")
			check("a press in Settings", "settings")
			a.Press("id:main")
			check("a press in the main window", "main")
			a.Surface("title:Settings").FocusWindow()
			check("FocusWindow", "settings")

			a.BlurWindow()
			check("BlurWindow")
			a.FocusWindow()
			check("FocusWindow back", "main")

			do(panel.Show)
			check("the panel showing", "panel")
			do(quiet.Show)
			a.Surface("id:quiet").Press("id:quiet")
			check("a press in a panel that does not activate", "panel")
			do(panel.Hide)
			check("the panel hiding", "main")

			do(settings.Focus)
			check("Settings coming to the front", "settings")
			a.SetWindowEnvironment("Settings", func(env *core.Environment) { env.Lifecycle, env.Minimized = core.LifecycleBackground, true })
			check("minimizing Settings", "main")
			a.SetWindowEnvironment("Settings", func(env *core.Environment) { env.Lifecycle, env.Minimized = core.LifecycleActive, false })
			check("restoring Settings", "settings")
			do(settings.Close)
			check("closing Settings", "main")
			if core.Untracked(app, app.Env().WindowFocused) {
				t.Fatal("the app's own scope, in no window, has the keyboard")
			}
		})
	}
}

// Where the app opens no windows of its own its one view has the keyboard while the app is active.
func TestWindowFocusedOnAPhone(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	a := Start(t, func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: func() string {
			if cx.Env().WindowFocused() {
				return "focused"
			}
			return "not focused"
		}}
	}, Environment(core.Environment{OS: core.OSIOS}))
	a.Find("text:focused")
	a.SetEnvironment(core.Environment{OS: core.OSIOS, Lifecycle: core.LifecycleInactive})
	a.Find("text:not focused")
	a.SetEnvironment(core.Environment{OS: core.OSIOS})
	a.Find("text:focused")
}
