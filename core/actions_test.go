package core

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A key runs the action the innermost key context around the focus binds it to, else the root's: over a focused text input when a context binds it, not when only the root does; an inner context's unbind leaves the key to nothing, and a key bound to no handled action stays out of the surface's keymap.
func TestActionsFollowTheFocusedKeyContexts(t *testing.T) {
	var ran []string
	var keymap *Keymap
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		keymap = cx.Keymap()
		for _, b := range []struct {
			context, key string
			action       Action
		}{
			{"", "f2", Action{Name: "demo::Search"}},
			{"", "a", Action{Name: "demo::Search"}},
			{"Editor", "f2", Action{Name: "editor::Rename"}},
			{"Editor && mode == single", "f3", Action{Name: "editor::Step", Args: 10}},
			{"Panel", "f2", Action{}},
			{"", "f9", Action{Name: "demo::Unhandled"}},
		} {
			if err := keymap.Bind(b.context, b.key, b.action); err != nil {
				t.Fatal(err)
			}
		}
		record := func(e ActionEvent) { ran = append(ran, fmt.Sprint(e.Action.Name, " ", e.Key, " ", e.Action.Args)) }
		cx.OnAction("demo::Search", record)
		cx.OnAction("editor::Rename", record)
		cx.OnAction("editor::Step", record)
		return View{Children: []Node{
			Input{TestID: "outside"},
			View{KeyContext: "Editor mode=single", Children: []Node{
				Input{TestID: "editor"},
				View{KeyContext: "Panel", Children: []Node{Input{TestID: "panel"}}},
			}},
		}}
	})
	h.commit()
	focus := func(id string) {
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find(id).id})
		h.commit()
	}
	if keys, _ := sentKeysOf(h.tree.keymap()); slices.Contains(keys, "f9") {
		t.Fatalf("the keymap holds f9, whose action nothing handles: %q", keys)
	}
	h.pressKey("f2", 0)
	h.pressKey("a", 0)
	focus("outside")
	h.pressKey("a", driver.KeyUseText) // the field types it
	h.pressKey("f2", driver.KeyUseText)
	focus("editor")
	h.pressKey("f2", driver.KeyUseText)
	h.pressKey("f3", driver.KeyUseText)
	focus("panel")
	if h.pressKey("f2", driver.KeyUseText) {
		t.Error("the panel's unbind left f2 bound")
	}
	h.pressKey("f3", driver.KeyUseText) // the Editor around it still binds f3
	want := []string{
		"demo::Search f2 <nil>", "demo::Search a <nil>",
		"demo::Search f2 <nil>",
		"editor::Rename f2 <nil>", "editor::Step f3 10",
		"editor::Step f3 10",
	}
	if !slices.Equal(ran, want) {
		t.Fatalf("actions ran\n%q\nwant\n%q", ran, want)
	}
}

// A user's keymap file loads over the app's bindings: the same key in the same context rebinds it and null unbinds it; a file it refuses changes nothing.
func TestAKeymapFileRebindsTheAppsKeys(t *testing.T) {
	var ran []string
	var keymap *Keymap
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		keymap = cx.Keymap()
		record := func(e ActionEvent) { ran = append(ran, fmt.Sprint(e.Action.Name, " ", e.Key, " ", e.Action.Args)) }
		cx.OnAction("demo::Search", record)
		cx.OnAction("demo::Step", record)
		return View{}
	})
	if err := keymap.Load([]byte("- bindings:\n    f2: demo::Search\n    f3: [demo::Step, {amount: 1}]\n")); err != nil {
		t.Fatal(err)
	}
	h.commit()
	h.pressKey("f2", 0)
	h.pressKey("f3", 0)
	user := `# the user's keymap
- bindings:
    f2: null
    f4: demo::Search
    f3: [demo::Step, {amount: 10}]
`
	if err := keymap.Load([]byte(user)); err != nil {
		t.Fatal(err)
	}
	h.commit()
	if h.pressKey("f2", 0) {
		t.Error("f2 still runs an action after the user unbound it")
	}
	h.pressKey("f4", 0)
	h.pressKey("f3", 0)
	before := slices.Clone(keymap.bindings)
	for _, bad := range []string{
		"bindings: {f5: demo::Search}",
		"- bindings:\n    f5: demo::Search\n    f6: notAnAction\n",
		"- context: 'Editor &&'\n  bindings: {f5: demo::Search}\n",
		"- bindings: {f5: [demo::Step]}\n",
		"- bindings: {'ctrl+': demo::Search}\n",
		"- context: [Editor]\n  bindings: {f5: demo::Search}\n",
		"- f5\n",
	} {
		if err := keymap.Load([]byte(bad)); !errors.Is(err, ErrKeymap) {
			t.Errorf("Load(%q) = %v, want ErrKeymap", bad, err)
		}
	}
	if len(keymap.bindings) != len(before) {
		t.Fatalf("a refused file kept bindings: %d, want %d", len(keymap.bindings), len(before))
	}
	want := []string{"demo::Search f2 <nil>", "demo::Step f3 map[amount:1]", "demo::Search f4 <nil>", "demo::Step f3 map[amount:10]"}
	if !slices.Equal(ran, want) {
		t.Fatalf("actions ran\n%q\nwant\n%q", ran, want)
	}
}

// The keymap reads the keys of an action, at the root or in key contexts, in the order they were bound, and is empty only with no bindings, one of a typed character included.
func TestTheKeymapReadsTheKeysOfAnAction(t *testing.T) {
	var keymap *Keymap
	newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		keymap = cx.Keymap()
		return View{}
	})
	if !keymap.Empty() {
		t.Fatal("a new keymap is not empty")
	}
	if err := keymap.Bind("", "?", Action{Name: "help::Show"}); err != nil {
		t.Fatal(err)
	}
	if keymap.Empty() {
		t.Fatal("a keymap binding only a typed character is empty")
	}
	for _, b := range []struct{ context, key, action string }{
		{"", "mod+k", "workspace::Search"},
		{"", "f3", "workspace::Search"},
		{"", "ctrl+p", "workspace::Search"},
		{"", "f3", "workspace::Next"},
		{"Editor", "ctrl+k ctrl+f", "workspace::Search"},
		{"Editor", "ctrl+p", ""},
	} {
		if err := keymap.Bind(b.context, b.key, Action{Name: b.action}); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		action   string
		contexts []string
		want     []string
	}{
		{"workspace::Search", nil, []string{"ctrl+k", "ctrl+p"}},
		{"workspace::Search", []string{"Editor"}, []string{"ctrl+k", "ctrl+k ctrl+f"}},
		{"workspace::Next", nil, []string{"f3"}},
		{"help::Show", nil, []string{"?"}},
		{"workspace::Gone", nil, nil},
	} {
		if got := keymap.Keys(c.action, c.contexts...); !slices.Equal(got, c.want) {
			t.Errorf("Keys(%q, %q) = %q, want %q", c.action, c.contexts, got, c.want)
		}
	}
	for _, bad := range []struct{ context, key, action string }{
		{"", "f2", "Search"},
		{"", "f2", "workspace::search"},
		{"", "", "workspace::Search"},
		{"(Editor", "f2", "workspace::Search"},
		{"Editor ==", "f2", "workspace::Search"},
		{"Editor & x", "f2", "workspace::Search"},
	} {
		if err := keymap.Bind(bad.context, bad.key, Action{Name: bad.action}); !errors.Is(err, ErrKeymap) {
			t.Errorf("Bind(%q, %q, %q) = %v, want ErrKeymap", bad.context, bad.key, bad.action, err)
		}
	}
}

// A context predicate tests one key context: names, key == value, key != value, !, && before || and parentheses.
func TestContextPredicates(t *testing.T) {
	c, err := parseKeyContext("Editor mode=single read_only")
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]bool{
		"Editor":                             true,
		"Select":                             false,
		"!Select":                            true,
		"mode":                               true,
		"mode == single":                     true,
		"mode != single":                     false,
		"mode != multiple":                   true,
		"other != x":                         true,
		"Select || Editor && !read_only":     false,
		"(Select || Editor) && read_only":    true,
		"Select || Editor && mode == single": true,
		"!(Editor && mode == multiple)":      true,
		"Editor&&read_only":                  true,
	} {
		p, err := parseContextPredicate(text)
		if err != nil {
			t.Errorf("parse %q: %v", text, err)
			continue
		}
		if got := p.eval(c); got != want {
			t.Errorf("%q = %v, want %v", text, got, want)
		}
	}
	if _, err := parseKeyContext("Editor mode=="); err == nil {
		t.Error("parseKeyContext took \"Editor mode==\"")
	}
}

// A handler's keys leave the keymap with its owner, and rest while what it shows is hidden.
func TestActionHandlersLiveWithTheirOwner(t *testing.T) {
	var ran int
	var shown *Signal[bool]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		shown = NewSignal(cx, true)
		if err := cx.Keymap().Bind("", "f2", Action{Name: "demo::Run"}); err != nil {
			t.Fatal(err)
		}
		return Show{When: shown.Get, Then: func(cx *Scope) Node {
			cx.OnAction("demo::Run", func(ActionEvent) { ran++ })
			return View{}
		}}
	})
	h.commit()
	h.pressKey("f2", 0)
	shown.Set(false)
	h.commit()
	if h.pressKey("f2", 0) {
		t.Error("f2 still bound after its handler's owner went")
	}
	if keys, _ := sentKeysOf(h.tree.keymap()); len(keys) != 0 {
		t.Errorf("keymap = %q, want none", keys)
	}
	if ran != 1 {
		t.Fatalf("ran %d times, want 1", ran)
	}
}

func sentKeysOf(keys []driver.KeyBinding) ([]string, bool) {
	var out []string
	for _, k := range keys {
		out = append(out, k.Key)
	}
	return out, len(out) > 0
}
