package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A Focusable native element is a Tab stop while it says so, and hears
// the focus its platform reports.
func TestNativeFocusableIsATabStop(t *testing.T) {
	var focusable *Signal[bool]
	var heard []string
	h := newHost(t, Size{Width: 300, Height: 400}, func(cx *Scope) Node {
		focusable = NewSignal(cx, true)
		return Native{Component: "editor", TestID: "editor", Focusable: focusable.Get,
			OnFocus: func() { heard = append(heard, "focus") }, OnBlur: func() { heard = append(heard, "blur") }}
	})
	h.commit()
	n := h.find("editor")
	if !isNodeFocusStop(n) {
		t.Fatal("a Focusable native element is no Tab stop")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: n.id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBlur, ID: n.id})
	h.commit()
	if !slices.Equal(heard, []string{"focus", "blur"}) {
		t.Fatalf("heard %q, want focus and blur", heard)
	}
	focusable.Set(false)
	h.commit()
	if isNodeFocusStop(n) {
		t.Fatal("a native element that stopped being Focusable is still a Tab stop")
	}
}
