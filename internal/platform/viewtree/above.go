package viewtree

import "slices"

// Above reports whether v shows above modal m though it is not in it: where their paths to the root part, v's branch comes after m's, as a sheet the page opens over a dialog does.
func Above[V comparable](v, m V, parent func(V) V, children func(V) []V) bool {
	var none V
	for n := m; n != none; n = parent(n) {
		up := parent(n)
		if up == none {
			return false
		}
		for p := v; p != none; p = parent(p) {
			if p == n {
				return false
			}
			if parent(p) == up {
				siblings := children(up)
				return slices.Index(siblings, p) > slices.Index(siblings, n)
			}
		}
	}
	return false
}
