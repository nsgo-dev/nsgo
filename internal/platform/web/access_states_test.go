//go:build js && wasm

package web

import (
	"slices"
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestUncheckedMenuItemsSaySo checks that a menu's check and radio items report aria-checked in each state, as ARIA requires of both roles.
func TestUncheckedMenuItemsSaySo(t *testing.T) {
	yes, no := func() bool { return true }, func() bool { return false }
	find := openStates(t, func(*core.Scope) core.Node {
		return core.View{Role: core.RoleMenu, Children: []core.Node{
			core.View{TestID: "check", Role: core.RoleMenuItemCheckbox, Label: "a", Checked: no},
			core.View{TestID: "radio", Role: core.RoleMenuItemRadio, Label: "b", Checked: no},
			core.View{TestID: "mixed", Role: core.RoleMenuItemCheckbox, Label: "c", Indeterminate: yes},
			core.View{TestID: "plain", Role: core.RoleMenuItem, Label: "d"},
		}}
	}, "plain")
	for id, want := range map[string]string{"check": "false", "radio": "false", "mixed": "mixed"} {
		if got := find(id).Call("getAttribute", "aria-checked"); got.IsNull() || got.String() != want {
			t.Errorf("%s has aria-checked %v, want %s", id, got, want)
		}
	}
	if find("plain").Call("hasAttribute", "aria-checked").Bool() {
		t.Error("a plain menu item says it can be checked")
	}
}

// TestShortcutsAreNoAccessibilityActions checks that an arrow performs a focused pressable view's increment, while an arrow held with Control, Alt or Meta stays a shortcut of the app or the browser, such as Alt+Left going back.
func TestShortcutsAreNoAccessibilityActions(t *testing.T) {
	var mu sync.Mutex
	var got []string
	find := openStates(t, func(*core.Scope) core.Node {
		return core.View{TestID: "slider", Role: core.RoleAdjustable, OnPress: func(core.PressEvent) {},
			AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
			OnAccessibilityAction: func(name string) {
				mu.Lock()
				got = append(got, name)
				mu.Unlock()
			}}
	}, "slider")
	el := find("slider")
	el.Call("focus")
	press := func(key, modifier string) (prevented bool) {
		init := map[string]any{"key": key, "code": key, "bubbles": true, "cancelable": true}
		if modifier != "" {
			init[modifier] = true
		}
		return !el.Call("dispatchEvent", js.Global().Get("KeyboardEvent").New("keydown", init)).Bool()
	}
	for _, m := range []string{"ctrlKey", "altKey", "metaKey"} {
		if press("ArrowLeft", m) {
			t.Errorf("%s+ArrowLeft was taken from the browser", m)
		}
	}
	if !press("ArrowUp", "") {
		t.Error("ArrowUp was left to the browser")
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		mu.Lock()
		names := slices.Clone(got)
		mu.Unlock()
		if len(names) > 0 || time.Now().After(deadline) {
			if !slices.Equal(names, []string{core.ActionIncrement}) {
				t.Errorf("actions %q, want the plain arrow's increment alone", names)
			}
			return
		}
	}
}

// openStates mounts app on the page and waits for the view of testID last. It returns a finder by test ID.
func openStates(t *testing.T, app func(*core.Scope) core.Node, last string) func(string) js.Value {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-access-states")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })
	s := open(app, Options{Mount: "#nsgo-access-states"}, nil)
	t.Cleanup(s.engine.Close)
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	for deadline := time.Now().Add(5 * time.Second); !find(last).Truthy(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the app did not mount")
		}
	}
	return find
}
