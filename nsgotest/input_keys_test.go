package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A focused input passes Tab and the function keys to the views around it
// that hear keys, nearest first, and keeps the keys it edits with.
func TestInputPassesTabAndFunctionKeysToTheViewsAroundIt(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSWindows, driver.OSLinux, driver.OSWeb} {
		t.Run(string(os), func(t *testing.T) {
			var outer, inner, ups []string
			takeTab := false
			var text string
			a := Start(t, func(cx *core.Scope) core.Node {
				return core.View{
					OnKeyDown: func(e core.KeyEvent) bool { outer = append(outer, e.Key); return false },
					Children: []core.Node{
						core.View{
							OnKeyDown: func(e core.KeyEvent) bool {
								inner = append(inner, e.Key)
								return e.Key == "f6" || e.Key == "tab" && takeTab
							},
							OnKeyUp: func(e core.KeyEvent) { ups = append(ups, e.Key) },
							Children: []core.Node{
								core.Input{TestID: "line", OnChange: func(s string) { text = s }},
								core.Input{TestID: "lines", Multiline: true},
							},
						},
						core.Input{TestID: "after"},
					},
				}
			}, Environment(driver.Environment{OS: os, Idiom: driver.IdiomDesktop}))
			a.Focus("id:line")
			a.Key("a")
			a.Key("f5")
			a.Key("f6")
			if text != "a" || !slices.Equal(inner, []string{"f5", "f6"}) || !slices.Equal(outer, []string{"f5"}) {
				t.Fatalf("text %q, inner heard %q, outer %q; want a, [f5 f6], [f5]", text, inner, outer)
			}
			if !slices.Equal(ups, []string{"f5", "f6"}) {
				t.Fatalf("ups %q, want [f5 f6]", ups)
			}
			takeTab = true
			a.Key("tab")
			if !a.Find("id:line").Focused {
				t.Fatal("a consumed Tab moved the focus")
			}
			takeTab = false
			a.Key("shift+tab")
			if a.Find("id:line").Focused {
				t.Fatal("a Shift+Tab nothing consumed left the focus in the field")
			}
			if want := []string{"f5", "f6", "tab", "tab"}; !slices.Equal(inner, want) {
				t.Fatalf("inner heard %q, want %q", inner, want)
			}
			inner, outer = nil, nil
			a.Focus("id:lines")
			a.Key("f5")
			a.Key("tab")
			if !slices.Equal(inner, []string{"f5"}) {
				t.Fatalf("around a multiline field, heard %q, want only f5", inner)
			}
			inner = nil
			a.Focus("id:line")
			a.Compose("id:line", "ni")
			a.Key("f5")
			if len(inner) != 0 {
				t.Fatalf("during a composition, heard %q", inner)
			}
		})
	}
}

func TestKeysWhileComposingInACommandField(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSIOS} {
		t.Run(string(os), func(t *testing.T) {
			var submits, commands int
			a := Start(t, func(*core.Scope) core.Node {
				submit := func(string) { submits++ }
				return core.View{Children: []core.Node{
					core.Input{TestID: "plain", OnSubmit: submit},
					core.Input{TestID: "editor", OnSubmit: submit, OnTextCommand: func(string) { commands++ }},
				}}
			}, Environment(driver.Environment{OS: os}))
			a.Focus("id:plain")
			a.Compose("id:plain", "ni")
			a.Key("enter")
			if submits != 1 {
				t.Fatal("the plain field lost Return")
			}
			a.Compose("id:plain", "")
			a.Focus("id:editor")
			a.Compose("id:editor", "ni")
			a.Key("ctrl+a")
			a.Key("enter")
			if submits != 1 || commands != 0 {
				t.Fatalf("while composing: %d submits, %d commands", submits, commands)
			}
			a.Key("escape")
			a.Key("ctrl+a")
			if commands != 1 {
				t.Fatal("the editor lost the first command after Escape")
			}
		})
	}
}

// Shift or Alt with Return breaks a multiline field's line where Return alone submits, and a single line takes Shift with it as Return.
func TestShiftReturnBreaksTheLineOfAFieldThatSubmits(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSWindows, driver.OSLinux, driver.OSWeb, driver.OSAndroid} {
		t.Run(string(os), func(t *testing.T) {
			var text string
			var sent []string
			a := Start(t, func(cx *core.Scope) core.Node {
				submit := func(s string) { sent = append(sent, s) }
				return core.View{Children: []core.Node{
					core.Input{TestID: "lines", Multiline: true, SubmitBehavior: core.SubmitBehaviorSubmit, OnChange: func(s string) { text = s }, OnSubmit: submit},
					core.Input{TestID: "line", SubmitBehavior: core.SubmitBehaviorSubmit, OnSubmit: submit},
				}}
			}, Environment(driver.Environment{OS: os, Idiom: driver.IdiomDesktop}))
			a.Focus("id:lines")
			for _, key := range []string{"a", "shift+enter", "b", "alt+enter", "c"} {
				a.Key(key)
			}
			if text != "a\nb\nc" || len(sent) != 0 {
				t.Fatalf("text %q, submitted %q; want a, b and c on lines of their own and nothing submitted", text, sent)
			}
			a.Key("enter")
			a.Focus("id:line")
			a.Key("d")
			a.Key("shift+enter")
			if want := []string{"a\nb\nc", "d"}; !slices.Equal(sent, want) || text != "a\nb\nc" {
				t.Fatalf("submitted %q, text %q; want %q and the text as it was", sent, text, want)
			}
		})
	}
}
