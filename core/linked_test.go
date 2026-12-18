package core

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLinkedSignalFollowsItsSourceUntilSet(t *testing.T) {
	root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0))})
	items := NewSignal(root, "a,b")
	runs := 0
	selected := NewLinkedSignal(root, func() string {
		runs++
		return items.Get()[:1]
	})
	if runs != 0 {
		t.Fatalf("the function ran %d times before a read", runs)
	}
	var seen []string
	root.Effect(func() { seen = append(seen, selected.Get()) })
	if got := selected.GetUntracked(); got != "a" {
		t.Fatalf("value = %q, want the function's %q", got, "a")
	}

	selected.Set("b")
	if got := selected.GetUntracked(); got != "b" {
		t.Fatalf("value after Set = %q, want %q", got, "b")
	}
	// The value set holds while the sources stay.
	selected.Update(func(s string) string { return s + "!" })
	if got := selected.GetUntracked(); got != "b!" {
		t.Fatalf("value after Update = %q, want %q", got, "b!")
	}

	// A source change replaces it, even with the function's earlier value.
	items.Set("a,c")
	if got := selected.GetUntracked(); got != "a" {
		t.Fatalf("value after the source changed = %q, want %q", got, "a")
	}
	selected.Set("a")
	if want := []string{"a", "b", "b!", "a"}; !slices.Equal(seen, want) {
		t.Fatalf("effect saw %q, want %q", seen, want)
	}
}

func TestLinkedSignalResetsWhileUnobserved(t *testing.T) {
	root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0))})
	doc := NewSignal(root, 1)
	draft := NewLinkedSignal(root, func() int { return doc.Get() * 10 })
	if got := draft.GetUntracked(); got != 10 {
		t.Fatalf("value = %d, want 10", got)
	}
	draft.Set(11)
	if got := draft.Get(); got != 11 {
		t.Fatalf("value after Set = %d, want 11", got)
	}
	doc.Set(2)
	doc.Set(3)
	if got := draft.GetUntracked(); got != 30 {
		t.Fatalf("value after the source changed = %d, want 30", got)
	}
	draft.Set(31)
	if got := draft.GetUntracked(); got != 31 {
		t.Fatalf("value after a second Set = %d, want 31", got)
	}
}

func TestLinkedSignalReadInAHandler(t *testing.T) {
	var (
		query    *Signal[string]
		draft    *LinkedSignal[string]
		inHandle []string
	)
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		query = NewSignal(cx, "go")
		draft = NewLinkedSignal(cx, func() string { return query.Get() })
		return View{Children: []Node{
			Text{TestID: "draft", ContentFunc: draft.Get},
			View{TestID: "edit", OnPress: func(PressEvent) {
				draft.Set("gopher")
				inHandle = append(inHandle, draft.Get())
				query.Set("rust")
				inHandle = append(inHandle, draft.Get())
				draft.Set("ferris")
				inHandle = append(inHandle, draft.GetUntracked())
			}},
		}}
	})
	h.commit()
	if got := h.find("draft").text.content; got != "go" {
		t.Fatalf("text = %q, want %q", got, "go")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("edit").id})
	h.commit()
	if want := []string{"gopher", "rust", "ferris"}; !slices.Equal(inHandle, want) {
		t.Fatalf("handler read %q, want %q", inHandle, want)
	}
	if got := h.find("draft").text.content; got != "ferris" {
		t.Fatalf("text = %q, want %q", got, "ferris")
	}
}

func TestLinkedSignalFuncWithoutEqualNotifiesEverySet(t *testing.T) {
	root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0))})
	src := NewSignal(root, 1)
	list := NewLinkedSignalFunc(root, func() []int { return []int{src.Get()} }, nil)
	runs := 0
	root.Effect(func() { list.Get(); runs++ })
	list.Set([]int{1})
	list.Set([]int{1})
	if runs != 3 {
		t.Fatalf("effect ran %d times, want 3", runs)
	}
}
