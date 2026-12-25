package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestSplitView lays its columns on the chrome and the background with
// hairlines between them, a thumb on phones, and leaves the sidebar clear
// for iOS's own split, keeping the app's styles over ui's.
func TestSplitView(t *testing.T) {
	headless(t)
	each(t, func(t *testing.T, e core.Environment) {
		var chrome core.Color
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			chrome = Chrome(cx)
			page := func(text string) core.Node { return core.Text{Content: text} }
			return SplitView{TestID: "split", HandleLabel: "Resize the columns", Style: core.Style{Height: core.Pt(300)},
				DetailStyle: core.Style{Background: core.RGB(0x3366cc)},
				Sidebar:     page("Mailboxes"), Content: page("Messages"), Detail: page("Message")}
		})
		native := e.OS == core.OSIOS
		sidebar := app.FindMounted("id:split-sidebar").Style.Background
		if want := chrome; native && sidebar != 0 || !native && sidebar != want {
			t.Errorf("the sidebar is on %x, want %x (native %v)", sidebar, want, native)
		}
		if got := app.FindMounted("id:split-content").Style.Background; got != p.Background {
			t.Errorf("the content is on %x, want the background %x", got, p.Background)
		}
		if got := app.FindMounted("id:split-detail").Style.Background; got != core.RGB(0x3366cc) {
			t.Errorf("the detail is on %x, want the app's", got)
		}
		if native {
			if app.Exists("role:adjustable Resize the columns") {
				t.Error("iOS's split shows a handle of its own")
			}
			if app.FindMounted("id:split-split").Component != core.SplitViewComponent {
				t.Error("no UISplitViewController on iOS")
			}
			return
		}
		handle := app.Find("id:split-handle-0")
		if got := handle.Children[0].Style.Background; got != p.Border {
			t.Errorf("the line is %x, want the border color", got)
		}
		if got := handle.Props.Label; got != "Resize the columns" {
			t.Errorf("the handle is named %q, want the app's HandleLabel", got)
		}
		if e.Idiom != core.IdiomDesktop && len(handle.Children) < 2 {
			t.Error("the phone's handle has no thumb")
		}
	})
}
