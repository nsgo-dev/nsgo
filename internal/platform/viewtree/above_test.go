package viewtree

import "testing"

func TestAbove(t *testing.T) {
	parents := map[string]string{
		"page": "root", "button": "page", "dialog": "root", "in dialog": "dialog",
		"nested": "dialog", "over nested": "dialog", "sheet": "root", "in sheet": "sheet",
	}
	children := map[string][]string{
		"root": {"page", "dialog", "sheet"}, "page": {"button"}, "sheet": {"in sheet"},
		"dialog": {"in dialog", "nested", "over nested"},
	}
	for _, c := range []struct {
		v, m string
		want bool
	}{
		{"button", "dialog", false}, {"in dialog", "dialog", false}, {"dialog", "dialog", false},
		{"root", "dialog", false}, {"sheet", "dialog", true}, {"in sheet", "dialog", true},
		{"in dialog", "nested", false}, {"over nested", "nested", true}, {"in sheet", "nested", true},
		{"button", "nested", false}, {"in sheet", "root", false},
	} {
		if got := Above(c.v, c.m, func(v string) string { return parents[v] }, func(v string) []string { return children[v] }); got != c.want {
			t.Errorf("Above(%s, %s) = %t", c.v, c.m, got)
		}
	}
}
