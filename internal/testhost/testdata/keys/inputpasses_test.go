package keys_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A focused single-line field passes Tab and the function keys to the view
// around it that hears keys, before its own Tab, and keeps typing.
func TestAFieldPassesTabAndFunctionKeysAround(t *testing.T) {
	switch nsgotest.Target() {
	case "", "macos", "windows", "linux", "web", "tui":
	default:
		t.Skip("hardware keys around a field on mobile are not reported yet")
	}
	var heard, ups []string
	var text string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(20), Gap: 8}, Children: []core.Node{
			core.View{
				OnKeyDown: func(e core.KeyEvent) bool { heard = append(heard, e.Key); return e.Key != "f6" },
				OnKeyUp:   func(e core.KeyEvent) { ups = append(ups, e.Key) },
				Children: []core.Node{core.Input{TestID: "field", Style: core.Style{Width: core.Pt(200), Height: core.Pt(32)},
					OnChange: func(s string) { text = s }}},
			},
			core.Input{TestID: "next", Style: core.Style{Width: core.Pt(200), Height: core.Pt(32)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), nsgotest.Size(300, 160))
	app.Type("id:field", "ab")
	// F6, which the view leaves, does nothing in a field; a Mac's F5 would open the completions.
	app.Key("f6")
	app.Key("tab")
	if !app.Find("id:field").Focused {
		t.Fatal("the Tab the view consumed moved the focus")
	}
	app.Type("id:field", "c")
	if text != "abc" || !slices.Equal(heard, []string{"f6", "tab"}) {
		t.Fatalf("text %q, the view heard %q; want abc and [f6 tab]", text, heard)
	}
	if !slices.Equal(ups, []string{"f6", "tab"}) {
		t.Fatalf("the view heard %q come up, want [f6 tab]", ups)
	}
}
