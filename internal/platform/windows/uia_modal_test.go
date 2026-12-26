//go:build windows

package windows

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestModalHidesWhatItCoversFromUIA checks that the elements before a modal are out of the UI Automation tree while it shows, and those after it, such as a sheet the page opens over it, are not.
func TestModalHidesWhatItCoversFromUIA(t *testing.T) {
	w := &window{root: 1}
	add := func(id driver.NodeID, kind driver.ViewKind, parent *view, label string) *view {
		v := &view{id: id, kind: kind, window: w, style: &driver.ViewStyle{Opacity: 1}, parent: parent, props: &driver.ViewProps{Role: driver.RoleButton, Label: label}}
		if parent != nil {
			parent.children = append(parent.children, v)
		}
		for len(w.views) <= int(id) {
			w.views = append(w.views, nil)
		}
		w.views[id] = v
		return v
	}
	root := add(1, driver.KindView, nil, "")
	root.props = &driver.ViewProps{}
	add(2, driver.KindView, root, "under")
	modal := add(3, driver.KindModal, root, "dialog")
	add(4, driver.KindView, modal, "inside")
	sheet := add(5, driver.KindView, root, "sheet")
	add(6, driver.KindView, sheet, "in sheet")
	ids := func(of driver.NodeID) (out []driver.NodeID) {
		for _, e := range w.element(of, 0).children() {
			out = append(out, e.id)
		}
		return out
	}
	if got := ids(1); !slices.Equal(got, []driver.NodeID{3, 5}) {
		t.Errorf("with the modal the root holds %v, want [3 5]", got)
	}
	if got := ids(3); !slices.Equal(got, []driver.NodeID{4}) {
		t.Errorf("the modal holds %v, want [4]", got)
	}
	if got := ids(5); !slices.Equal(got, []driver.NodeID{6}) {
		t.Errorf("the sheet over the modal holds %v, want [6]", got)
	}
	modal.style = &driver.ViewStyle{Opacity: 1, Hidden: true}
	if got := ids(1); !slices.Equal(got, []driver.NodeID{2, 5}) {
		t.Errorf("with the modal hidden the root holds %v, want [2 5]", got)
	}
}
