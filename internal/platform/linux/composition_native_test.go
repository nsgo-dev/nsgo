//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// needsSimpleIM skips the test where another input method than GTK's own takes the keys: GtkIMContextSimple composes a code point after Ctrl+Shift+U on any system.
func needsSimpleIM(t *testing.T) {
	if im := os.Getenv("GTK_IM_MODULE"); im != "" && im != "gtk-im-context-simple" {
		t.Skipf("composes with GTK's own input method, not %s", im)
	}
}

// The input method keeps the keys while it composes: Escape cancels the preedit and reaches neither the app's binding nor the way back.
func TestEscapeWhileComposingGoesToTheInputMethod(t *testing.T) {
	needsSimpleIM(t)
	runTextSteps(t, "nsgo-compose-escape", func(l *eventLog, cx *core.Scope) []core.Node {
		cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() { l.add("binding") })
		in := loggedInput(l, "a", core.Input{})
		in.OnSelectionChange = nil
		return []core.Node{in}
	},
		textStep{"click", clicks(50, 15, 1), "a:focus"},
		textStep{"start a Unicode sequence", presses('u', xkControl, xkShift), `a:comp(true,"u")`},
		textStep{"Escape", presses(xkEsc), `a:comp(false,"")`},
		textStep{"Escape again", presses(xkEsc), "binding"},
	)
}

// needsIBus skips the test without a private IBus running the Cangjie table engine, which composes 日 for a and commits it with a space:
//
//	GTK_IM_MODULE=ibus NSGO_TEST_IBUS=table:cangjie5 dbus-run-session -- sh -c 'ibus-daemon --panel disable --config /usr/libexec/ibus-memconf --cache none & sleep 2; ibus engine table:cangjie5; …'
func needsIBus(t *testing.T) {
	if os.Getenv("NSGO_TEST_IBUS") != "table:cangjie5" {
		t.Skip("needs a private IBus and NSGO_TEST_IBUS=table:cangjie5")
	}
}

func composesCangjie(focus bool) func(*window, *xtest) {
	return func(_ *window, x *xtest) {
		if focus {
			x.click(50, 15, 1)
		}
		x.typeText("a")
		time.Sleep(300 * time.Millisecond)
	}
}

// IBus commits what it composes as GTK resets it, so the field enters it once as the focus leaves or the field turns disabled.
func TestIBusCommitsOnceAsTheFocusLeaves(t *testing.T) {
	needsIBus(t)
	for _, multiline := range []bool{false, true} {
		for name, leave := range map[string]func(x *xtest, scope *core.Scope, off *core.Signal[bool], other *core.Ref){
			"a click":   func(x *xtest, _ *core.Scope, _ *core.Signal[bool], _ *core.Ref) { x.click(50, 45, 1) },
			"Ref.Focus": func(_ *xtest, scope *core.Scope, _ *core.Signal[bool], other *core.Ref) { scope.Post(other.Focus) },
			"disabling": func(_ *xtest, scope *core.Scope, off *core.Signal[bool], _ *core.Ref) {
				scope.Post(func() { off.Set(true) })
			},
		} {
			t.Run(fmt.Sprintf("multiline=%t/%s", multiline, name), func(t *testing.T) {
				var off *core.Signal[bool]
				var scope *core.Scope
				var other core.Ref
				runTextSteps(t, "nsgo-ibus-once", func(l *eventLog, cx *core.Scope) []core.Node {
					scope, off = cx, core.NewSignal(cx, false)
					in := loggedInput(l, "a", core.Input{Multiline: multiline, Disabled: off.Get})
					in.OnSelectionChange, in.OnKeyPress, in.OnFocus = nil, nil, nil
					return []core.Node{in, core.Input{Ref: &other, Style: in.Style}}
				},
					textStep{"compose", composesCangjie(true), `a:comp(true,"日")`},
					textStep{"leaving by " + name, func(_ *window, x *xtest) {
						leave(x, scope, off, &other)
						time.Sleep(300 * time.Millisecond)
					}, `a:change("日") a:comp(false,"") a:blur`},
				)
			})
		}
	}
}

// IBus clears its preedit before it commits: the commit is still reported before the composition's end, and replaces a value the app set meanwhile.
func TestIBusReportsTheCommitBeforeTheEnd(t *testing.T) {
	needsIBus(t)
	var scope *core.Scope
	var val *core.Signal[string]
	commit := func(_ *window, x *xtest) { x.press(' '); time.Sleep(300 * time.Millisecond) }
	runTextSteps(t, "nsgo-ibus-commit", func(l *eventLog, cx *core.Scope) []core.Node {
		scope, val = cx, core.NewSignal(cx, "")
		in := loggedInput(l, "a", core.Input{Value: val.Get, OnChange: func(s string) { l.add("a:change(%q)", s); val.Set(s) }})
		in.OnSelectionChange, in.OnKeyPress, in.OnFocus = nil, nil, nil
		return []core.Node{in}
	},
		textStep{"compose", composesCangjie(true), `a:comp(true,"日")`},
		textStep{"commit", commit, `a:change("日") a:comp(false,"")`},
		textStep{"compose again", composesCangjie(false), `a:comp(true,"日")`},
		textStep{"the app sets a value, then commit", func(w *window, x *xtest) {
			scope.Post(func() { val.Set("SET") })
			time.Sleep(300 * time.Millisecond)
			commit(w, x)
		}, `a:change("日日") a:comp(false,"")`},
	)
}

// A shortcut of the app runs before the keys of a text selection, as on macOS and Windows: Ctrl+C with nothing selected is the app's.
func TestShortcutsComeBeforeTheSelectionsKeys(t *testing.T) {
	runTextSteps(t, "nsgo-selection-keys", func(l *eventLog, cx *core.Scope) []core.Node {
		cx.OnKey("mod+c", func() { l.add("binding") })
		return []core.Node{core.View{Selectable: true, OnTextSelection: func(s core.TextSelection) { l.add("area(%q)", s.Text) },
			Children: []core.Node{core.Text{Content: "hello world", Style: core.Style{FontSize: 16, Height: driver.Pt(30)}}}}}
	},
		textStep{"click the text", clicks(20, 15, 1), "-"},
		textStep{"Ctrl+C", presses('c', xkControl), "binding"},
		textStep{"Ctrl+A", presses('a', xkControl), `area("hello world")`},
		textStep{"Escape", presses(xkEsc), `area("")`},
	)
}
