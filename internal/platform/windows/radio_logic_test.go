//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// UI Automation's RadioButton has SelectionItem and no Toggle; a toggle button keeps Toggle.
func TestRadiosSelectAndToggleButtonsToggle(t *testing.T) {
	w := &window{scale: 1, animator: driver.NewAnimator(func(driver.Event) {}), drops: map[*view]bool{}, hosts: map[*component]bool{}}
	w.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
	}})
	v := w.view(2)
	e := w.element(2, 0)
	for _, c := range []struct {
		props              driver.ViewProps
		selected           bool
		selectable, toggle bool
	}{
		{driver.ViewProps{Role: driver.RoleRadio, Checked: true}, true, true, false},
		{driver.ViewProps{Role: driver.RoleRadio}, false, true, false},
		{driver.ViewProps{Role: driver.RoleButton, Pressed: true}, false, false, true},
		{driver.ViewProps{Role: driver.RoleCheckbox}, false, false, true},
	} {
		v.props = &c.props
		if s := e.spec(v); s.selected != c.selected || s.selectable != c.selectable || s.toggle >= 0 != c.toggle {
			t.Errorf("%+v: spec = %+v", c.props, s)
		}
	}
	w.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindCanvas},
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
		{Kind: driver.ItemCanvas, ID: 3, Drawing: &driver.Drawing{Nodes: []driver.CanvasNode{{ID: "r", Role: driver.RoleRadio, Checked: driver.CheckedTrue}}}},
	}})
	if s := w.element(3, 1).spec(w.view(3)); s.toggle >= 0 || !s.selected || !s.selectable {
		t.Errorf("canvas radio spec = %+v", s)
	}
}
