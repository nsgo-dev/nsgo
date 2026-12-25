package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The input stacks below the button but follows it in the tree, as when
// a ZIndex raises the input: Tab takes the tree's order.
func TestTabFollowsTheTreesOrder(t *testing.T) {
	tr, _ := fixture()
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemTreeOrder, ID: 1, Payload: []driver.NodeID{3, 2}}}})
	tr.tab(false)
	if tr.focus != tr.views[3] {
		t.Fatal("first Tab did not focus the button, first in the tree")
	}
	tr.tab(false)
	if tr.focus != tr.views[2] {
		t.Fatal("second Tab did not focus the input")
	}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemTreeOrder, ID: 1}}})
	tr.tab(false)
	if tr.focus != tr.views[3] {
		t.Fatal("Tab after the order cleared did not follow the stacking order")
	}
	tr.tab(false)
	if tr.focus != tr.views[2] {
		t.Fatal("Tab after the order cleared did not wrap to the input")
	}
}
