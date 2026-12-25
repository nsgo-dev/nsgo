package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestFocusOnTypingNamesTheNewestFieldThatShows holds the keymap to name the field of the newest FocusOnTyping whose owner shows uncovered and which can be edited, sent again only as that changes.
func TestFocusOnTypingNamesTheNewestFieldThatShows(t *testing.T) {
	var page, search, dialog Ref
	var searching, hidden, readonly, disabled, modal, shown *Signal[bool]
	var title *Signal[string]
	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		searching, hidden, readonly, disabled, modal, shown = NewSignal(cx, false), NewSignal(cx, false), NewSignal(cx, false), NewSignal(cx, false), NewSignal(cx, false), NewSignal(cx, true)
		title = NewSignal(cx, "one")
		cx.FocusOnTyping(&page)
		return View{Children: []Node{
			Text{ContentFunc: title.Get},
			View{Disabled: disabled.Get, Children: []Node{Input{Ref: &page, ReadonlyFunc: readonly.Get}}},
			Show{When: searching.Get, Then: func(cx *Scope) Node {
				cx.FocusOnTyping(&search)
				return View{StyleFunc: func() Style {
					if hidden.Get() {
						return Style{Display: DisplayNone}
					}
					return Style{}
				}, Children: []Node{Input{Ref: &search}}}
			}},
			Show{When: modal.Get, Then: func(cx *Scope) Node {
				return Modal{Children: []Node{Show{When: shown.Get, Then: func(cx *Scope) Node {
					cx.FocusOnTyping(&dialog)
					return Input{Ref: &dialog}
				}}}}
			}},
		}}
	})
	sent, field := 0, driver.NodeID(0)
	commit := func() {
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemKeymap {
				sent, field = sent+1, it.Field
			}
		}
	}
	want := func(when string, ref *Ref) {
		t.Helper()
		commit()
		id := driver.NodeID(0)
		if ref != nil {
			id = ref.n.id
		}
		if field != id {
			t.Fatalf("%s: typed text goes to view %d, want %d", when, field, id)
		}
	}
	want("at first", &page)
	before := sent
	title.Set("two")
	want("after a change elsewhere", &page)
	if sent != before {
		t.Fatal("a change elsewhere sent the keymap again")
	}
	readonly.Set(true)
	want("while it is read-only", nil)
	readonly.Set(false)
	disabled.Set(true)
	want("in a disabled view", nil)
	disabled.Set(false)
	want("enabled again", &page)
	searching.Set(true)
	want("with a newer field", &search)
	hidden.Set(true)
	want("with the newer one hidden", &page)
	hidden.Set(false)
	want("with it shown again", &search)
	modal.Set(true)
	want("in a dialog", &dialog)
	shown.Set(false)
	want("under a dialog without a field", nil)
	modal.Set(false)
	want("after the dialog", &search)
	searching.Set(false)
	want("with the newer field gone", &page)
}

func TestFocusOnTypingLeavesOutWhatIsConfined(t *testing.T) {
	var field Ref
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		return Show{When: func() bool { return true }, Then: func(cx *Scope) Node {
			cx.Confine()
			cx.FocusOnTyping(&field)
			return View{Children: []Node{Input{Ref: &field}}}
		}}
	})
	for _, it := range h.commit().Items {
		if it.Kind == driver.ItemKeymap && it.Field != 0 {
			t.Fatal("a confined view takes the keys of the views around it")
		}
	}
}
