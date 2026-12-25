package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellModalTrapsFocusAndPointer(t *testing.T) {
	tr, events := fixture()
	input, button := tr.views[2], tr.views[3]
	tr.setFocus(input)
	press := driver.EventMask(1 << driver.EventPress)
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 10, View: driver.KindModal}, {Kind: driver.ItemFrame, ID: 10, Frame: driver.Bounds{Origin: driver.Point{X: 160}, Size: driver.Size{Width: 160, Height: 160}}},
		{Kind: driver.ItemCreate, ID: 11, View: driver.KindView}, {Kind: driver.ItemInsert, ID: 11, Parent: 10}, {Kind: driver.ItemEvents, ID: 11, Events: press},
		{Kind: driver.ItemFrame, ID: 11, Frame: driver.Bounds{Size: driver.Size{Width: 80, Height: 16}}},
		{Kind: driver.ItemCreate, ID: 12, View: driver.KindView}, {Kind: driver.ItemInsert, ID: 12, Parent: 10}, {Kind: driver.ItemEvents, ID: 12, Events: press},
		{Kind: driver.ItemFrame, ID: 12, Frame: driver.Bounds{Origin: driver.Point{Y: 32}, Size: driver.Size{Width: 80, Height: 16}}},
		{Kind: driver.ItemInsert, ID: 10, Parent: 1},
	}})
	first, second := tr.views[11], tr.views[12]
	if tr.focus != first {
		t.Fatalf("presenting the modal focused %v, want its first control", tr.focus)
	}
	shown := false
	for _, e := range *events {
		shown = shown || e.Kind == driver.EventModalShown && e.ID == 10
	}
	if !shown {
		t.Fatal("no EventModalShown")
	}
	for _, want := range []*view{second, first, second} {
		tr.key("tab", "", driver.Modifiers{}, false)
		if tr.focus != want {
			t.Fatalf("Tab left the modal for %v", tr.focus)
		}
	}
	// The page's button, beside the modal, takes no press.
	n := len(*events)
	tr.mouseDown(driver.Point{X: 8, Y: 56}, driver.Modifiers{})
	tr.mouseUp(driver.Point{X: 8, Y: 56}, driver.Modifiers{})
	for _, e := range (*events)[n:] {
		if e.ID == button.id {
			t.Fatalf("the page took %+v behind a modal", e)
		}
	}
	tr.mouseDown(driver.Point{X: 168, Y: 8}, driver.Modifiers{})
	tr.mouseUp(driver.Point{X: 168, Y: 8}, driver.Modifiers{})
	if last := (*events)[len(*events)-1]; last.Kind != driver.EventPress || last.ID != first.id {
		t.Fatalf("the modal's control took no press: %+v", last)
	}

	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemDelete, ID: 11}, {Kind: driver.ItemDelete, ID: 12}, {Kind: driver.ItemDelete, ID: 10}}})
	if tr.focus != input {
		t.Fatalf("closing the modal left the focus on %v, want the page's field", tr.focus)
	}
	if last := (*events)[len(*events)-1]; last.Kind != driver.EventFocus || last.ID != input.id {
		t.Fatalf("restoring the focus reported %+v", last)
	}
	tr.mouseDown(driver.Point{X: 8, Y: 56}, driver.Modifiers{})
	if tr.pressed != button {
		t.Fatal("the page took no press once the modal closed")
	}
}
