//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestVisibleLabelARIAReferences(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-label-relations")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	label, extra, field := new(core.Ref), new(core.Ref), new(core.Ref)
	var scope *core.Scope
	var show *core.Signal[bool]
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		show = core.NewSignal(cx, true)
		return core.View{Children: []core.Node{
			core.Text{TestID: "label", Ref: label, Content: "Email", LabelFor: field},
			core.View{Ref: extra, Children: []core.Node{core.Text{Content: "Required"}}},
			core.Show{When: show.Get, Then: func(*core.Scope) core.Node {
				return core.Input{Ref: field, TestID: "field", LabelledBy: []*core.Ref{label, extra}}
			}},
		}}
	}, Options{Mount: "#nsgo-label-relations"}, nil)
	defer s.engine.Close()
	wait := func(what string, ready func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	wait("label relations", func() bool {
		return find("field").Truthy() && find("field").Call("hasAttribute", "aria-labelledby").Bool()
	})
	input, source := find("field"), find("label")
	ids := strings.Fields(input.Call("getAttribute", "aria-labelledby").String())
	if len(ids) != 2 || !doc.Call("getElementById", ids[0]).Equal(source) || !doc.Call("getElementById", ids[1]).Truthy() {
		t.Fatalf("invalid DOM label references: %v", ids)
	}
	if input.Get("tagName").String() != "INPUT" || input.Call("getAttribute", "aria-label").String() != "Email Required" {
		t.Fatal("relations did not reach actual input")
	}
	if source.Call("hasAttribute", "tabindex").Bool() || source.Call("getAttribute", "role").String() == "button" {
		t.Fatal("label acquired a Tab stop or button role")
	}
	scope.Post(func() { show.Set(false) })
	wait("target removal", func() bool { return !find("field").Truthy() })
	scope.Post(func() { show.Set(true) })
	wait("target remount", func() bool {
		return find("field").Truthy() && find("field").Call("getAttribute", "aria-labelledby").String() == strings.Join(ids, " ")
	})
}

func TestActiveDescendantAndControlsARIAAttributes(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-active-descendant")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	listRef, statusRef, opt0, opt1 := new(core.Ref), new(core.Ref), new(core.Ref), new(core.Ref)
	var scope *core.Scope
	var isOpen *core.Signal[bool]
	var active *core.Signal[*core.Ref]
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		isOpen = core.NewSignal(cx, false)
		active = core.NewSignal(cx, opt0)
		return core.View{Children: []core.Node{
			core.Input{
				TestID:               "search",
				Role:                 core.RoleCombobox,
				DefaultValue:         "alp",
				Expanded:             isOpen.Get,
				ActiveDescendantFunc: active.Get,
				Controls:             []*core.Ref{listRef, nil, listRef, statusRef},
			},
			core.View{
				TestID:           "trigger",
				Role:             core.RoleCombobox,
				ActiveDescendant: opt1,
				Controls:         []*core.Ref{listRef},
			},
			core.Show{When: isOpen.Get, Then: func(*core.Scope) core.Node {
				return core.View{Children: []core.Node{
					core.View{
						TestID: "listbox",
						Ref:    listRef,
						Role:   core.RoleListbox,
						Children: []core.Node{
							core.View{TestID: "opt-0", Ref: opt0, Role: core.RoleOption, Label: "Alpha"},
							core.View{TestID: "opt-1", Ref: opt1, Role: core.RoleOption, Label: "Alpine"},
						},
					},
					core.Text{TestID: "status", Ref: statusRef, Content: "2 results"},
				}}
			}},
		}}
	}, Options{Mount: "#nsgo-active-descendant"}, nil)
	defer s.engine.Close()

	wait := func(what string, ready func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	wait("search mounted", func() bool { return find("search").Truthy() && find("trigger").Truthy() })

	input := find("search")
	if input.Call("hasAttribute", "aria-activedescendant").Bool() || input.Call("hasAttribute", "aria-controls").Bool() {
		t.Fatal("unmounted targets emitted ARIA attributes")
	}
	input.Call("focus")
	input.Call("setSelectionRange", 1, 2)

	// Open the popup without refocusing; late-mounted targets resolve to live DOM IDs in declared order.
	scope.Post(func() { isOpen.Set(true) })
	wait("popup ARIA refs", func() bool {
		return find("opt-0").Truthy() &&
			input.Call("hasAttribute", "aria-activedescendant").Bool() &&
			input.Call("hasAttribute", "aria-controls").Bool()
	})
	activeID := input.Call("getAttribute", "aria-activedescendant").String()
	if !doc.Call("getElementById", activeID).Equal(find("opt-0")) {
		t.Fatalf("aria-activedescendant = %q, did not match opt-0", activeID)
	}
	controlIDs := strings.Fields(input.Call("getAttribute", "aria-controls").String())
	if len(controlIDs) != 2 || !doc.Call("getElementById", controlIDs[0]).Equal(find("listbox")) || !doc.Call("getElementById", controlIDs[1]).Equal(find("status")) {
		t.Fatalf("aria-controls = %v, want [listbox status] DOM IDs", controlIDs)
	}
	trigger := find("trigger")
	if !doc.Call("getElementById", trigger.Call("getAttribute", "aria-activedescendant").String()).Equal(find("opt-1")) {
		t.Fatal("view aria-activedescendant did not match opt-1")
	}
	if !doc.Call("getElementById", trigger.Call("getAttribute", "aria-controls").String()).Equal(find("listbox")) {
		t.Fatal("view aria-controls did not match listbox")
	}

	// Switch active option while input keeps focus, value, and selection range.
	scope.Post(func() { active.Set(opt1) })
	wait("second option active", func() bool {
		id := input.Call("getAttribute", "aria-activedescendant").String()
		return id != "" && doc.Call("getElementById", id).Equal(find("opt-1"))
	})
	if !doc.Get("activeElement").Equal(input) || input.Get("value").String() != "alp" ||
		input.Get("selectionStart").Int() != 1 || input.Get("selectionEnd").Int() != 2 {
		t.Fatal("updating aria-activedescendant disturbed input focus, value, or selection")
	}

	// Closing the popup removes both attributes cleanly.
	scope.Post(func() { isOpen.Set(false) })
	wait("popup closed clears ARIA refs", func() bool {
		return !find("listbox").Truthy() &&
			!input.Call("hasAttribute", "aria-activedescendant").Bool() &&
			!input.Call("hasAttribute", "aria-controls").Bool() &&
			!trigger.Call("hasAttribute", "aria-activedescendant").Bool() &&
			!trigger.Call("hasAttribute", "aria-controls").Bool()
	})
}
