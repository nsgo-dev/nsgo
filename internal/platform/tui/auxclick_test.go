package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAuxClickFollowsRightAndMiddleButtons(t *testing.T) {
	tr, events := contentTree(driver.KindView, driver.Size{Width: 160, Height: 64},
		driver.MountItem{Kind: driver.ItemEvents, ID: 1, Events: 1 << driver.EventAuxClick})
	at := driver.Point{X: 40, Y: 40}
	auxes := func() (out []driver.Event) {
		for _, e := range *events {
			if e.Kind == driver.EventAuxClick {
				out = append(out, e)
			}
		}
		*events = nil
		return out
	}
	tr.auxDown(driver.MouseButtonMiddle, at)
	tr.auxUp(driver.MouseButtonMiddle, driver.Point{X: 44, Y: 40}, driver.Modifiers{})
	if got := auxes(); len(got) != 1 || got[0].ID != 2 || got[0].Index != 2 || got[0].Button != driver.MouseButtonMiddle {
		t.Fatalf("middle click = %+v, want one aux click from view 2", got)
	}
	tr.auxDown(driver.MouseButtonRight, at)
	tr.aux.Move(driver.Point{X: 60, Y: 40})
	tr.auxUp(driver.MouseButtonRight, at, driver.Modifiers{})
	if got := auxes(); len(got) != 0 {
		t.Fatalf("a right drag clicked: %+v", got)
	}
	// A view hearing context menus takes the secondary button.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventContextMenu}}})
	tr.auxDown(driver.MouseButtonRight, at)
	tr.auxUp(driver.MouseButtonRight, at, driver.Modifiers{})
	if got := auxes(); len(got) != 0 {
		t.Fatalf("a context menu's click was an aux click: %+v", got)
	}
}
