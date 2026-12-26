package keys_test

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func mobileHardwareTarget(t *testing.T) {
	t.Helper()
	if !slices.Contains([]string{"ios", "ios_simulator", "android"}, nsgotest.Target()) {
		t.Skip("checks native iPhone/iPad and Android hardware key routing")
	}
}

func TestMobileHardwareKeysConsumeBeforeActions(t *testing.T) {
	mobileHardwareTarget(t)
	var ref core.Ref
	var bindings, presses atomic.Int32
	var mu sync.Mutex
	var downs, ups []core.KeyEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		for _, key := range []string{"k", "x"} {
			cx.OnKeyWith(key, core.KeyOptions{When: core.KeyAlways}, func() { bindings.Add(1) })
		}
		return core.View{Children: []core.Node{
			core.View{TestID: "recorder", Ref: &ref, Focusable: func() bool { return true },
				OnPress: func(core.PressEvent) { presses.Add(1) },
				OnKeyDown: func(e core.KeyEvent) bool {
					mu.Lock()
					downs = append(downs, e)
					mu.Unlock()
					return e.Key == "k" || e.Key == "space"
				},
				OnKeyUp: func(e core.KeyEvent) { mu.Lock(); ups = append(ups, e); mu.Unlock() },
				Style:   core.Style{Width: core.Pt(220), Height: core.Pt(60)}},
			core.Text{TestID: "held", ContentFunc: func() string { return strings.Join(core.KeysDown(cx), " ") }},
		}}
	}, nsgotest.Size(300, 180))
	app.Post(ref.Focus)
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:recorder").Focused })
	app.Key("k")
	app.Key("x")
	app.Key("space")
	if bindings.Load() != 1 || presses.Load() != 0 {
		t.Fatalf("consumed downs reached actions: bindings=%d, presses=%d", bindings.Load(), presses.Load())
	}
	app.KeyDown("shift")
	app.KeyDown("a")
	if got := app.Find("id:held").Text; got != "a shift" {
		t.Fatalf("native held keys = %q", got)
	}
	app.KeyUp("a")
	app.KeyUp("shift")
	app.KeyDown("b")
	app.KeyDown("b")
	app.KeyUp("b")
	app.KeyDown("mod")
	modifier := "meta"
	if nsgotest.Target() == "android" {
		modifier = "ctrl"
	}
	if got := app.Find("id:held").Text; got != modifier {
		t.Fatalf("platform modifier = %q, want %q", got, modifier)
	}
	app.KeyUp("mod")
	if got := app.Find("id:held").Text; got != "" {
		t.Fatalf("released native keys remain held: %q", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ups) != 7 || ups[0].Key != "k" || ups[2].Key != "space" || named(ups[3]) != (core.KeyEvent{Key: "a", Modifiers: core.Modifiers{Shift: true}}) || named(ups[4]) != (core.KeyEvent{Key: "shift"}) || ups[6].Key != modifier {
		t.Fatalf("native ups (consumed keys included) = %+v", ups)
	}
	var repeated []core.KeyEvent
	for _, e := range downs {
		if e.Key == "b" {
			repeated = append(repeated, named(e))
		}
	}
	want := []core.KeyEvent{{Key: "b"}, {Key: "b", Repeat: true}}
	if nsgotest.Target() != "android" {
		want = want[:1]
	}
	if !slices.Equal(repeated, want) {
		t.Fatalf("native repeat sequence = %+v, want %+v", repeated, want)
	}
}

func TestMobileHardwareKeyUpKeepsItsOriginalView(t *testing.T) {
	mobileHardwareTarget(t)
	var first, second core.Ref
	var mu sync.Mutex
	var heard []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		control := func(id string, ref *core.Ref) core.Node {
			return core.View{TestID: id, Ref: ref, Focusable: func() bool { return true },
				OnKeyDown: func(e core.KeyEvent) bool {
					mu.Lock()
					heard = append(heard, id+" down "+e.Key)
					mu.Unlock()
					return false
				},
				OnKeyUp: func(e core.KeyEvent) { mu.Lock(); heard = append(heard, id+" up "+e.Key); mu.Unlock() },
				Style:   core.Style{Width: core.Pt(220), Height: core.Pt(50)}}
		}
		return core.View{Children: []core.Node{control("first", &first), control("second", &second),
			core.Input{TestID: "field", Style: core.Style{Width: core.Pt(220), Height: core.Pt(40)}},
			core.Text{TestID: "held", ContentFunc: func() string { return strings.Join(core.KeysDown(cx), " ") }},
		}}
	}, nsgotest.Size(300, 240))
	app.Post(first.Focus)
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:first").Focused })
	app.KeyDown("b")
	app.Post(second.Focus)
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:second").Focused })
	app.KeyUp("b")
	app.Type("id:field", "z")
	app.KeyDown("a")
	if got := app.Find("id:held").Text; got != "" {
		t.Fatalf("native editor key entered held keys: %q", got)
	}
	app.KeyUp("a")
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(heard, []string{"first down b", "first up b"}) {
		t.Fatalf("release moved with focus or field keys leaked: %v", heard)
	}
}

func TestAndroidHardwareKeysReleaseOnWindowLoss(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("checks Android's native window focus loss")
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Text{TestID: "held", ContentFunc: func() string { return strings.Join(core.KeysDown(cx), " ") }}
	})
	app.KeyDown("shift")
	app.KeyDown("c")
	if got := app.Find("id:held").Text; got != "c shift" {
		t.Fatalf("native keys = %q", got)
	}
	app.BlurWindow()
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:held").Text == "" })
}

func TestAndroidHardwareTabKeepsNativeTraversal(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("checks asynchronous Android key continuation focus search")
	}
	var first core.Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		control := func(id string, consume bool, ref *core.Ref) core.Node {
			return core.View{TestID: id, Ref: ref, Focusable: func() bool { return true },
				OnKeyDown: func(e core.KeyEvent) bool { return consume && e.Key == "tab" },
				Style:     core.Style{Width: core.Pt(220), Height: core.Pt(50)}}
		}
		return core.View{Children: []core.Node{control("first", false, &first), control("second", true, nil), control("third", false, nil)}}
	})
	app.Post(first.Focus)
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:first").Focused })
	app.Key("tab")
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:second").Focused })
	app.Key("tab")
	if !app.Find("id:second").Focused {
		t.Fatal("a consumed Tab reached native focus traversal")
	}
}

// TestAndroidHardwareKeysStayInTheNewestModal holds a modal to take the focus, and so the keys, from the field or control it covers, and to give it back as it goes although its own stop had it.
func TestAndroidHardwareKeysStayInTheNewestModal(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("checks Android's native focus under a modal")
	}
	var open *core.Signal[bool]
	var inside core.Ref
	refs := map[string]*core.Ref{"field": new(core.Ref), "control": new(core.Ref)}
	var presses atomic.Int32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		size := core.Style{Width: core.Pt(220), Height: core.Pt(50)}
		return core.View{Children: []core.Node{
			core.Input{TestID: "field", Ref: refs["field"], Style: size},
			core.View{TestID: "control", Ref: refs["control"], Style: size, OnPress: func(core.PressEvent) { presses.Add(1) }},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Modal{Children: []core.Node{core.View{TestID: "inside", Ref: &inside, Style: size, OnPress: func(core.PressEvent) {}}}}
			}},
		}}
	})
	focused := func(id string) func() bool {
		return func() bool { return app.Exists("id:"+id) && app.Find("id:"+id).Focused }
	}
	set := func(on bool) {
		app.Post(func() { open.Set(on) })
		app.Settle()
	}
	for _, id := range []string{"field", "control"} {
		app.Post(refs[id].Focus)
		app.WaitUntil(5*time.Second, focused(id))
		set(true)
		if focused(id)() {
			t.Errorf("the %s kept the focus under the modal", id)
		}
		app.Key("a")
		app.Key("enter")
		app.Post(refs[id].Focus)
		app.Settle()
		if focused(id)() {
			t.Errorf("Ref.Focus reached the %s under the modal", id)
		}
		app.Post(inside.Focus)
		app.WaitUntil(5*time.Second, focused("inside"))
		set(false)
		if !focused(id)() {
			t.Errorf("the %s did not get the focus back after the modal\n%s", id, app.Dump())
		}
	}
	if text := app.Find("id:field").Text; text != "" || presses.Load() != 0 {
		t.Errorf("under the modal the field took %q and the control %d presses", text, presses.Load())
	}
}

// TestAndroidHardwareKeysReachWhatIsAboveAModal holds the field and the control of an overlay above a modal, one the page opened after it or a Topmost one, to take the focus and keep it, and the keys, as the app goes on rendering.
func TestAndroidHardwareKeysReachWhatIsAboveAModal(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("checks Android's native focus over a modal")
	}
	var ticks *core.Signal[int]
	var modal, over *core.Signal[bool]
	refs := map[string]*core.Ref{}
	for _, id := range []string{"later field", "later control", "topmost field", "topmost control", "page"} {
		refs[id] = new(core.Ref)
	}
	var presses atomic.Int32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ticks, modal, over = core.NewSignal(cx, 0), core.NewSignal(cx, false), core.NewSignal(cx, false)
		size := core.Style{Width: core.Pt(150), Height: core.Pt(50)}
		overlay := func(name string, topmost bool, top core.Points) core.Node {
			return core.Overlay{Topmost: topmost, Style: core.Style{Top: core.Pt(top)}, Children: []core.Node{
				core.Input{TestID: name + " field", Ref: refs[name+" field"], Style: size},
				core.View{TestID: name + " control", Ref: refs[name+" control"], Style: size, OnPress: func(core.PressEvent) { presses.Add(1) }},
			}}
		}
		return core.View{Children: []core.Node{
			core.Input{TestID: "page", Ref: refs["page"], Style: size},
			core.Text{ContentFunc: func() string { return strconv.Itoa(ticks.Get()) }},
			overlay("topmost", true, 300),
			core.Show{When: modal.Get, Then: func(*core.Scope) core.Node { return core.Modal{Children: []core.Node{core.Text{Content: "Modal"}}} }},
			core.Show{When: over.Get, Then: func(*core.Scope) core.Node { return overlay("later", false, 100) }},
		}}
	})
	for _, open := range []*core.Signal[bool]{modal, over} {
		app.Post(func() { open.Set(true) })
		app.Settle()
	}
	focused := func(id string) bool { return app.Find("id:" + id).Focused }
	// keeps focuses id and holds it to have the focus after several batches.
	keeps := func(id string) bool {
		app.Post(refs[id].Focus)
		app.Settle()
		for range 3 {
			app.Post(func() { ticks.Update(func(n int) int { return n + 1 }) })
			app.Settle()
		}
		if !focused(id) {
			t.Errorf("the %s above the modal does not keep the focus", id)
		}
		return focused(id)
	}
	for _, name := range []string{"later", "topmost"} {
		field := name + " field"
		app.Type("id:"+field, "a")
		if keeps(field) {
			app.Key("b")
			app.Settle()
			if text := app.Find("id:" + field).Text; text != "ab" {
				t.Errorf("the %s took %q, want ab", field, text)
			}
		}
		if keeps(name + " control") {
			app.Key("enter")
			if n := presses.Swap(0); n != 1 {
				t.Errorf("Return pressed the %s control %d times, want 1", name, n)
			}
		}
	}
	app.Post(refs["page"].Focus)
	app.Settle()
	if focused("page") {
		t.Error("Ref.Focus reached the field under the modal")
	}
}

// named is e without its physical Code, which only some backends report, so a check compares what every target names.
func named(e core.KeyEvent) core.KeyEvent {
	e.Code = ""
	return e
}

// Escape on Android goes back once a press: a held one closes one modal, and one only a handler that declines hears leaves the app where it is.
func TestAndroidHardwareKeyEscapeGoesBack(t *testing.T) {
	if nsgotest.Target() != "android" {
		t.Skip("checks what Android makes of Escape")
	}
	var modals *core.Signal[int]
	var asked atomic.Int32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		modals = core.NewSignal(cx, 3)
		cx.OnBackPress(func() bool { asked.Add(1); return false })
		var layers []core.Node
		for i := range 3 {
			layers = append(layers, core.Show{When: func() bool { return modals.Get() > i }, Then: func(*core.Scope) core.Node {
				return core.Modal{TestID: "modal", OnRequestClose: func(string) { modals.Set(i) }}
			}})
		}
		return core.View{Children: append(layers, core.Text{TestID: "open", ContentFunc: func() string { return strconv.Itoa(modals.Get()) }})}
	}, nsgotest.Size(300, 180))
	open := func(want string) {
		t.Helper()
		app.Settle()
		if got := app.Find("id:open").Text; got != want {
			t.Fatalf("%s modals are open, want %s", got, want)
		}
	}
	app.Key("escape")
	open("2")
	for range 4 {
		app.KeyDown("escape")
	}
	open("1")
	app.KeyUp("escape")
	open("1")
	app.Key("escape")
	open("0")
	app.Key("escape")
	app.Settle()
	if asked.Load() != 1 || app.BackUnhandled != 0 {
		t.Fatalf("Escape asked the declining handler %d times and left the app %d times, want 1 and 0", asked.Load(), app.BackUnhandled)
	}
	app.Back()
	app.Settle()
	if app.BackUnhandled != 1 {
		t.Fatalf("Back left the app %d times, want once", app.BackUnhandled)
	}
}
