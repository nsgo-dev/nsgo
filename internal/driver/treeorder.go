package driver

// InTreeOrder returns children, a view's native children in stacking
// order, in the tree's order that ItemTreeOrder last gave as order, by
// each child's id. When order no longer names exactly those children, as
// after a change that a new order has yet to follow, it returns children.
func InTreeOrder[T any](children []T, order []NodeID, id func(T) NodeID) []T {
	if len(order) == 0 || len(order) != len(children) {
		return children
	}
	at := make(map[NodeID]int, len(children))
	for i, c := range children {
		at[id(c)] = i
	}
	out := make([]T, 0, len(children))
	for _, o := range order {
		i, ok := at[o]
		if !ok {
			return children
		}
		delete(at, o)
		out = append(out, children[i])
	}
	return out
}
