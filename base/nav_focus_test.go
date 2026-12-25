package base_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var focusDesktop = core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en-US"}

// expectFocus fails unless id has the keyboard focus, or nothing for "".
func expectFocus(t *testing.T, app *nsgotest.App, when, id string) {
	t.Helper()
	root := app.Query("text:/./")[0]
	for root.Parent != nil {
		root = root.Parent
	}
	got := ""
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Focused {
			if got = v.Props.TestID; got == "" {
				got = "a view without a TestID"
			}
		}
		for _, c := range v.Children {
			walk(c)
		}
	}
	walk(root)
	if got != id {
		t.Fatalf("%s: the focus is on %q, want %q\n%s", when, got, id, app.Dump())
	}
}

func focusButton(id string, ref *core.Ref, press func()) core.Node {
	return base.Button{TestID: id, Ref: ref, Style: core.Style{Width: core.Pt(80), Height: core.Pt(30)}, Children: []core.Node{core.Text{Content: id}},
		OnPress: func(core.PressEvent) {
			if press != nil {
				press()
			}
		}}
}

// A page the keyboard pushes takes the focus from the page it covers, and gives it back as it is popped.
func TestNavMovesTheFocusWithItsPages(t *testing.T) {
	for _, os := range []core.OS{core.OSMacOS, core.OSWindows, core.OSLinux, core.OSWeb} {
		for name, autoFocus := range map[string]bool{"first control": false, "AutoFocus": true} {
			t.Run(string(os)+" "+name, func(t *testing.T) {
				blurs := 0
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					nav := base.NewNav(cx, "home")
					return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
						if route == "home" {
							return base.NavPage{Children: []core.Node{
								focusButton("first", nil, nil),
								core.View{OnFocusOut: func() { blurs++ }, Children: []core.Node{focusButton("open", nil, func() { nav.Push("next") })}},
							}}
						}
						return base.NavPage{Children: []core.Node{base.Input{TestID: "name", AutoFocus: autoFocus}, focusButton("save", nil, nil)}}
					})
				}, nsgotest.Environment(core.Environment{OS: os, Idiom: core.IdiomDesktop, Locale: "en-US"}))
				app.Focus("id:open")
				for round := 1; round <= 2; round++ {
					app.Key("enter")
					expectFocus(t, app, "pushed", "name")
					app.Advance(time.Second)
					expectFocus(t, app, "a second after the push", "name")
					if blurs != round {
						t.Fatalf("the covered button lost the focus %d times, want %d", blurs, round)
					}
					app.Key("tab")
					expectFocus(t, app, "Tab in the page", "save")
					app.Key("escape")
					expectFocus(t, app, "popped", "open")
				}
			})
		}
	}
}

// Pages popped together give the focus back to what had it on the page that shows again, not on one between.
func TestNavPopToRootGivesTheFocusBack(t *testing.T) {
	var nav *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "a")
		next := map[string]string{"a": "b", "b": "c", "c": "d"}
		return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
			return base.NavPage{Children: []core.Node{focusButton(route+"1", nil, nil), focusButton(route+"2", nil, func() { nav.Push(next[route]) })}}
		})
	}, nsgotest.Environment(focusDesktop))
	for _, page := range []string{"a", "b", "c"} {
		app.Focus("id:" + page + "2")
		app.Key("enter")
	}
	expectFocus(t, app, "pushed", "d1")
	app.Post(func() { nav.Pop(1) })
	app.Settle()
	expectFocus(t, app, "popped", "c2")
	app.Post(func() { nav.PopToRoot() })
	app.Settle()
	expectFocus(t, app, "popped to the root", "a2")
}

// A page that cannot take the focus leaves it nowhere, never on the page it covers, and an opener that went meanwhile gets none back.
func TestNavLeavesNoFocusOnACoveredPage(t *testing.T) {
	var nav *base.Nav[string]
	var gone *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		gone = core.NewSignal(cx, false)
		return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				return base.NavPage{Children: []core.Node{core.Show{When: func() bool { return !gone.Get() }, Then: func(*core.Scope) core.Node {
					return focusButton("open", nil, func() { nav.Push("next") })
				}}, focusButton("other", nil, nil)}}
			}
			return base.NavPage{Children: []core.Node{core.Text{Content: "Nothing to press"}}}
		})
	}, nsgotest.Environment(focusDesktop))
	app.Focus("id:open")
	app.Key("enter")
	expectFocus(t, app, "pushed", "")
	app.Advance(time.Second)
	expectFocus(t, app, "a second after the push", "")
	app.Back()
	expectFocus(t, app, "popped", "open")
	app.Key("enter")
	app.Post(func() { gone.Set(true) })
	app.Settle()
	app.Back()
	expectFocus(t, app, "popped without the opener", "")
}

// A stack takes no focus from outside it, such as from the list beside it that chooses its page, nor one the app moves as it pushes or pops.
func TestNavLeavesOtherFocus(t *testing.T) {
	var nav *base.Nav[string]
	var aside, second core.Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			focusButton("aside", &aside, func() { nav.Push("next") }),
			nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
				if route == "home" {
					return base.NavPage{Children: []core.Node{focusButton("open", nil, func() { nav.Push("next") })}}
				}
				return base.NavPage{Children: []core.Node{focusButton("first", nil, nil), focusButton("second", &second, nil)}}
			}),
		}}
	}, nsgotest.Environment(focusDesktop))
	app.Focus("id:aside")
	app.Key("enter")
	expectFocus(t, app, "pushed from beside the stack", "aside")
	app.Post(func() { nav.Pop(1) })
	app.Settle()
	expectFocus(t, app, "popped from beside the stack", "aside")

	app.Focus("id:open")
	app.Post(func() { nav.Push("next"); aside.Focus() })
	app.Settle()
	expectFocus(t, app, "the app focused a view beside the stack as it pushed", "aside")
	app.Post(second.Focus)
	app.Settle()
	app.Post(func() { nav.Pop(1); aside.Focus() })
	app.Settle()
	expectFocus(t, app, "the app focused a view beside the stack as it popped", "aside")
}

// A touch screen's pushed page takes the focus off the page it covers and asks for none, and a pop raises no keyboard for a field, unless a keyboard is connected.
func TestNavFocusOnPhones(t *testing.T) {
	for _, os := range []core.OS{core.OSIOS, core.OSAndroid} {
		for _, keyboard := range []bool{false, true} {
			name := string(os) + " touch"
			if keyboard {
				name = string(os) + " keyboard"
			}
			t.Run(name, func(t *testing.T) {
				var nav *base.Nav[string]
				var open, field core.Ref
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					nav = base.NewNav(cx, "home")
					return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
						if route == "home" {
							return base.NavPage{Children: []core.Node{focusButton("open", &open, nil), base.Input{TestID: "field", Ref: &field}}}
						}
						return base.NavPage{Children: []core.Node{core.Text{Content: "Name"}, base.Input{TestID: "name"}}}
					})
				}, nsgotest.Environment(core.Environment{OS: os, Idiom: core.IdiomPhone, Locale: "en-US", HardwareKeyboard: keyboard}))
				for _, c := range []struct {
					ref      *core.Ref
					id, back string
				}{{&open, "open", "open"}, {&field, "field", map[bool]string{true: "field"}[keyboard]}} {
					app.Post(c.ref.Focus)
					app.Settle()
					expectFocus(t, app, "focused", c.id)
					app.Post(func() { nav.Push("next") })
					app.Settle()
					expectFocus(t, app, "pushed", "")
					app.Advance(time.Second)
					expectFocus(t, app, "a second after the push", "")
					app.Post(func() { nav.Pop(1) })
					app.Settle()
					expectFocus(t, app, "popped", c.back)
				}
			})
		}
	}
}

// What is on a covered page when the app asks to focus it, a menu's trigger as the menu pushes a page included, has the focus once the page is back.
func TestNavKeepsTheFocusACoveredPageAsksFor(t *testing.T) {
	var nav *base.Nav[string]
	var other core.Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				return base.NavPage{Children: []core.Node{
					base.Menu{TestID: "more", Trigger: core.Text{Content: "More"}, Children: []core.Node{
						base.MenuItem{TestID: "item", OnSelect: func() { nav.Push("next") }, Children: []core.Node{core.Text{Content: "Open"}}},
					}},
					focusButton("other", &other, nil),
				}}
			}
			return base.NavPage{Children: []core.Node{focusButton("first", nil, nil)}}
		})
	}, nsgotest.Environment(focusDesktop))
	app.Focus("id:more")
	app.Key("enter")
	expectFocus(t, app, "the menu opened", "item")
	app.Key("enter")
	expectFocus(t, app, "pushed from the menu", "first")
	app.Back()
	expectFocus(t, app, "popped", "more")

	app.Post(func() { nav.Push("next") })
	app.Settle()
	expectFocus(t, app, "pushed", "first")
	app.Post(other.Focus)
	app.Settle()
	expectFocus(t, app, "the covered page asked", "first")
	app.Back()
	expectFocus(t, app, "popped", "other")
}

// A dialog on the page that asks before it leaves is no reason to lose the focus: the page below gets it back as both go.
func TestNavGivesTheFocusBackPastADialog(t *testing.T) {
	var nav *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "home")
		return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
			if route == "home" {
				return base.NavPage{Children: []core.Node{focusButton("open", nil, func() { nav.Push("next") })}}
			}
			asks := core.NewSignal(cx, false)
			return base.NavPage{NoPopOnBack: true, OnBackPress: func() { asks.Set(true) }, Children: []core.Node{
				focusButton("first", nil, nil),
				base.Dialog{Open: asks.Get, OnOpenChange: func(open bool, _ base.Reason) { asks.Set(open) }, Children: []core.Node{
					focusButton("discard", nil, func() { asks.Set(false); nav.Pop(1) }),
				}},
			}}
		})
	}, nsgotest.Environment(focusDesktop))
	app.Focus("id:open")
	app.Key("enter")
	expectFocus(t, app, "pushed", "first")
	app.Back()
	expectFocus(t, app, "asked", "discard")
	app.Key("enter")
	app.Advance(time.Second)
	expectFocus(t, app, "popped", "open")
}

// A page that leaves in the commit that pushed it, as one that sends the user on as it comes or turns them back, takes no focus with it.
func TestNavFocusPastAPageGoneAtOnce(t *testing.T) {
	for _, c := range []struct {
		name  string
		leave func(nav *base.Nav[string])
		focus string
	}{
		{"replaced", func(nav *base.Nav[string]) { nav.Replace("next") }, ""},
		{"popped", func(nav *base.Nav[string]) { nav.Pop(1) }, "open"},
	} {
		t.Run(c.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				nav := base.NewNav(cx, "home")
				return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, route string, _ func() int) base.NavPage {
					switch route {
					case "home":
						return base.NavPage{Children: []core.Node{focusButton("first", nil, nil), focusButton("open", nil, func() { nav.Push("checking") })}}
					case "checking":
						return base.NavPage{Animation: core.ScreenNone, OnTransitionEnd: func(e core.ScreenTransitionEvent) {
							if !e.Closing {
								c.leave(nav)
							}
						}, Children: []core.Node{focusButton("skip", nil, nil)}}
					}
					return base.NavPage{Children: []core.Node{focusButton("second", nil, nil)}}
				})
			}, nsgotest.Environment(focusDesktop))
			app.Focus("id:open")
			app.Key("enter")
			app.Advance(time.Second)
			if got := len(app.Query("id:skip")); got != 0 {
				t.Fatalf("%d pages left of the one that went", got)
			}
			expectFocus(t, app, "the page went", c.focus)
			if c.name == "replaced" {
				app.Back()
				expectFocus(t, app, "popped", "open")
			}
		})
	}
}
