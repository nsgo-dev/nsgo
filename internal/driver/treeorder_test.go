package driver

import (
	"slices"
	"testing"
)

func TestInTreeOrder(t *testing.T) {
	self := func(id NodeID) NodeID { return id }
	stacked := []NodeID{1, 3, 2}
	for _, c := range []struct {
		name  string
		order []NodeID
		want  []NodeID
	}{
		{"no order", nil, []NodeID{1, 3, 2}},
		{"tree order", []NodeID{1, 2, 3}, []NodeID{1, 2, 3}},
		{"stale length", []NodeID{1, 2}, []NodeID{1, 3, 2}},
		{"stale child", []NodeID{1, 2, 4}, []NodeID{1, 3, 2}},
		{"repeated child", []NodeID{1, 2, 2}, []NodeID{1, 3, 2}},
	} {
		if got := InTreeOrder(stacked, c.order, self); !slices.Equal(got, c.want) {
			t.Errorf("%s: InTreeOrder = %v, want %v", c.name, got, c.want)
		}
	}
}
