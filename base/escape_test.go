package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEscapeClosesTheDialogAroundASearch has Escape clear a command menu's or an emoji picker's query, then close the dialog around it, unless OnCancel takes it (#6196).
func TestEscapeClosesTheDialogAroundASearch(t *testing.T) {
	size := core.Style{Width: core.Pt(300), Height: core.Pt(200)}
	for name, search := range map[string]func(cancel func()) core.Node{
		"command": func(cancel func()) core.Node {
			return base.Command{Label: "Menu", SearchLabel: "Search", AutoFocus: true, OnCancel: cancel, Style: size,
				Items: func() []base.CommandItem { return []base.CommandItem{{ID: "a", Label: "Alpha"}} }}
		},
		"command without a search": func(cancel func()) core.Node {
			return base.Command{Label: "Search", NoSearch: true, OnCancel: cancel, Style: size,
				Items: func() []base.CommandItem { return []base.CommandItem{{ID: "a", Label: "Alpha"}} }}
		},
		"emoji picker": func(cancel func()) core.Node {
			return base.EmojiPicker{SearchLabel: "Search", AutoFocus: true, OnCancel: cancel, Style: size}
		},
	} {
		for _, cancels := range []bool{false, true} {
			t.Run(name+map[bool]string{true: " with OnCancel"}[cancels], func(t *testing.T) {
				cancelled := 0
				var cancel func()
				if cancels {
					cancel = func() { cancelled++ }
				}
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					open := core.NewSignal(cx, true)
					return base.Dialog{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
						Children: []core.Node{core.Text{Content: "title"}, search(cancel)}}
				}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), nsgotest.Size(600, 400))
				app.Settle()
				if name == "command without a search" {
					app.Focus("label:Search")
				} else {
					app.Type("label:Search", "a")
					app.Key("escape")
					app.Settle()
					if got := app.Find("label:Search").Text; got != "" || cancelled != 0 || !app.Exists("text:title") {
						t.Fatalf("Escape with a query left %q, cancelled %d times, dialog open %v", got, cancelled, app.Exists("text:title"))
					}
				}
				app.Key("escape")
				app.Settle()
				if want := map[bool]int{true: 1}[cancels]; cancelled != want || app.Exists("text:title") != cancels {
					t.Fatalf("Escape cancelled %d times, want %d, and left the dialog open %v, want %v", cancelled, want, app.Exists("text:title"), cancels)
				}
			})
		}
	}
}
