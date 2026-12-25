package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A dialog opened from a focused button gives the focus back to it as it closes, on the desktops, the web and iOS, as their backends do.
func TestModalGivesTheFocusBack(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSWindows, driver.OSLinux, driver.OSWeb, driver.OSIOS} {
		t.Run(string(os), func(t *testing.T) {
			var open *core.Signal[bool]
			var opener, closer core.Ref
			app := Start(t, func(cx *core.Scope) core.Node {
				open = core.NewSignal(cx, false)
				return core.View{Children: []core.Node{
					base.Button{TestID: "opener", Ref: &opener, Children: []core.Node{core.Text{Content: "Open"}}, OnPress: func(core.PressEvent) { open.Set(true) }},
					core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
						return base.Dialog{Open: func() bool { return true }, Label: "Paused", Children: []core.Node{
							base.Button{TestID: "close", Ref: &closer, Children: []core.Node{core.Text{Content: "Close"}}, OnPress: func(core.PressEvent) { open.Set(false) }},
						}}
					}},
				}}
			}, Environment(driver.Environment{OS: os, Idiom: driver.IdiomDesktop}))
			app.Post(func() { opener.Focus() })
			app.Settle()
			app.Post(func() { open.Set(true) })
			app.Settle()
			app.Post(func() { closer.Focus() })
			app.Settle()
			if !app.Find("id:close").Focused {
				t.Fatalf("the dialog's button did not take the focus\n%s", app.Dump())
			}
			app.Press("id:close")
			app.Advance(0)
			if !app.Find("id:opener").Focused {
				t.Fatalf("focus did not come back to the opener\n%s", app.Dump())
			}
		})
	}
}

// The reproduction of #5382: the keyboard opens and closes the dialog.
func TestModalGivesTheFocusBackToTheKeyboard(t *testing.T) {
	var open *core.Signal[bool]
	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			base.Button{TestID: "opener", Children: []core.Node{core.Text{Content: "Open"}}, OnPress: func(core.PressEvent) { open.Set(true) }},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "Paused", Children: []core.Node{
					base.Button{TestID: "close", Children: []core.Node{core.Text{Content: "Close"}}, OnPress: func(core.PressEvent) { open.Set(false) }},
				}}
			}},
		}}
	}, Environment(driver.Environment{OS: driver.OSWeb, Idiom: driver.IdiomDesktop}))
	app.Focus("id:opener")
	app.Key("enter")
	app.Focus("id:close")
	app.Key("enter")
	app.Advance(0)
	if !app.Find("id:opener").Focused {
		t.Fatalf("focus did not come back to the opener\n%s", app.Dump())
	}
	// The focus came back as a platform's does: the app heard it, so Return presses the opener again.
	app.Key("enter")
	if len(app.Query("id:close")) == 0 {
		t.Fatalf("Return on the opener did not open the dialog again\n%s", app.Dump())
	}
}

// A focus the app moved while the dialog showed, to a Topmost overlay's button that a modal does not cover, stays there as the dialog closes, as on the web.
func TestModalLeavesAFocusTheAppMoved(t *testing.T) {
	var open *core.Signal[bool]
	var opener, closer, tool core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			base.Button{TestID: "opener", Ref: &opener, Children: []core.Node{core.Text{Content: "Open"}}, OnPress: func(core.PressEvent) { open.Set(true) }},
			core.Overlay{Topmost: true, Children: []core.Node{
				base.Button{TestID: "tool", Ref: &tool, Children: []core.Node{core.Text{Content: "Tool"}}, OnPress: func(core.PressEvent) {}},
			}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "Paused", Children: []core.Node{
					base.Button{TestID: "close", Ref: &closer, Children: []core.Node{core.Text{Content: "Close"}}, OnPress: func(core.PressEvent) { open.Set(false) }},
				}}
			}},
		}}
	}, Environment(driver.Environment{OS: driver.OSWeb, Idiom: driver.IdiomDesktop}))
	app.Post(func() { opener.Focus() })
	app.Settle()
	app.Post(func() { open.Set(true) })
	app.Settle()
	app.Post(func() { closer.Focus() })
	app.Settle()
	app.Post(func() { tool.Focus() })
	app.Settle()
	if !app.Find("id:tool").Focused {
		t.Fatalf("the Topmost overlay's button did not take the focus under the dialog\n%s", app.Dump())
	}
	app.Post(func() { open.Set(false) })
	app.Settle()
	app.Advance(0)
	if !app.Find("id:tool").Focused || app.Find("id:opener").Focused {
		t.Fatalf("the dialog took the focus the app moved back to the opener\n%s", app.Dump())
	}
}

// Nested dialogs each give back theirs: the inner one to the outer one's control, the outer one to the page.
func TestNestedModalsGiveTheFocusBack(t *testing.T) {
	var outer, inner *core.Signal[bool]
	var opener, openInner, closeInner, closeOuter core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		outer = core.NewSignal(cx, false)
		inner = core.NewSignal(cx, false)
		btn := func(id string, ref *core.Ref, press func()) core.Node {
			return base.Button{TestID: id, Ref: ref, Children: []core.Node{core.Text{Content: id}}, OnPress: func(core.PressEvent) { press() }}
		}
		return core.View{Children: []core.Node{
			btn("opener", &opener, func() { outer.Set(true) }),
			core.Show{When: outer.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "Outer", Children: []core.Node{
					btn("open-inner", &openInner, func() { inner.Set(true) }),
					btn("close-outer", &closeOuter, func() { outer.Set(false) }),
					core.Show{When: inner.Get, Then: func(*core.Scope) core.Node {
						return base.Dialog{Open: func() bool { return true }, Label: "Inner", Children: []core.Node{
							btn("close-inner", &closeInner, func() { inner.Set(false) }),
						}}
					}},
				}}
			}},
		}}
	}, Environment(driver.Environment{OS: driver.OSMacOS, Idiom: driver.IdiomDesktop}))
	focus := func(r *core.Ref, id string) {
		t.Helper()
		app.Post(func() { r.Focus() })
		app.Settle()
		if !app.Find("id:" + id).Focused {
			t.Fatalf("%s did not take the focus\n%s", id, app.Dump())
		}
	}
	focus(&opener, "opener")
	app.Key("enter")
	focus(&openInner, "open-inner")
	app.Key("enter")
	focus(&closeInner, "close-inner")
	app.Key("enter")
	app.Advance(0)
	if !app.Find("id:open-inner").Focused {
		t.Fatalf("closing the inner dialog did not give the focus back to the outer dialog's button\n%s", app.Dump())
	}
	focus(&closeOuter, "close-outer")
	app.Key("enter")
	app.Advance(0)
	if !app.Find("id:opener").Focused {
		t.Fatalf("closing the outer dialog did not give the focus back to the page\n%s", app.Dump())
	}

}

// Closing a dialog under a newer one hands what it covered on to the newer one, which gives it back as it closes, as macOS does.
func TestModalClosedUnderAnotherHandsItsFocusOn(t *testing.T) {
	var first, second *core.Signal[bool]
	var opener, openSecond, closeSecond core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		first = core.NewSignal(cx, false)
		second = core.NewSignal(cx, false)
		btn := func(id string, ref *core.Ref, press func()) core.Node {
			return base.Button{TestID: id, Ref: ref, Children: []core.Node{core.Text{Content: id}}, OnPress: func(core.PressEvent) { press() }}
		}
		return core.View{Children: []core.Node{
			btn("opener", &opener, func() { first.Set(true) }),
			core.Show{When: first.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "First", Children: []core.Node{
					btn("open-second", &openSecond, func() { second.Set(true) }),
				}}
			}},
			core.Show{When: second.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "Second", Children: []core.Node{
					btn("close-second", &closeSecond, func() { second.Set(false) }),
				}}
			}},
		}}
	}, Environment(driver.Environment{OS: driver.OSWindows, Idiom: driver.IdiomDesktop}))
	app.Post(func() { opener.Focus() })
	app.Settle()
	app.Key("enter")
	app.Post(func() { openSecond.Focus() })
	app.Settle()
	app.Key("enter")
	app.Post(func() { closeSecond.Focus() })
	app.Settle()
	if !app.Find("id:close-second").Focused {
		t.Fatalf("the second dialog's button did not take the focus\n%s", app.Dump())
	}
	app.Post(func() { first.Set(false) })
	app.Settle()
	if !app.Find("id:close-second").Focused {
		t.Fatalf("closing the first dialog under the second moved the focus\n%s", app.Dump())
	}
	app.Key("enter")
	app.Advance(0)
	if !app.Find("id:opener").Focused {
		t.Fatalf("closing the second dialog did not give the focus back to the page\n%s", app.Dump())
	}
}

// Android's host takes the focus itself as a focused view leaves the tree, so no view gets it back.
func TestModalGivesNoFocusBackOnAndroid(t *testing.T) {
	var open *core.Signal[bool]
	var opener, closer core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			base.Button{TestID: "opener", Ref: &opener, Children: []core.Node{core.Text{Content: "Open"}}, OnPress: func(core.PressEvent) { open.Set(true) }},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return base.Dialog{Open: func() bool { return true }, Label: "Paused", Children: []core.Node{
					base.Button{TestID: "close", Ref: &closer, Children: []core.Node{core.Text{Content: "Close"}}, OnPress: func(core.PressEvent) { open.Set(false) }},
				}}
			}},
		}}
	}, Environment(driver.Environment{OS: driver.OSAndroid}))
	app.Post(func() { opener.Focus() })
	app.Settle()
	app.Post(func() { open.Set(true) })
	app.Settle()
	app.Post(func() { closer.Focus() })
	app.Settle()
	app.Press("id:close")
	app.Advance(0)
	if app.Find("id:opener").Focused {
		t.Fatalf("the opener took the focus back on Android\n%s", app.Dump())
	}
}
