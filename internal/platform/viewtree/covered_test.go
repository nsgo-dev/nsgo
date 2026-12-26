package viewtree

import (
	"slices"
	"testing"
)

func TestCovered(t *testing.T) {
	children := map[string][]string{"root": {"page", "holder", "sheet"}, "page": {"link"}, "holder": {"beside", "modal", "popup"}, "modal": {"button"}, "sheet": {"field"}}
	parents := map[string]string{}
	views := []string{"root"}
	for p, kids := range children {
		for _, k := range kids {
			parents[k] = p
			views = append(views, k)
		}
	}
	parent, kids := func(v string) string { return parents[v] }, func(v string) []string { return children[v] }
	in := func(v, of string) bool {
		for ; v != ""; v = parents[v] {
			if v == of {
				return true
			}
		}
		return false
	}
	for modal, want := range map[string][]string{"modal": {"beside", "page"}, "sheet": {"page", "holder"}, "page": nil, "root": nil, "": nil} {
		var got []string
		Covered(modal, parent, kids, func(v string) { got = append(got, v) })
		if !slices.Equal(got, want) {
			t.Errorf("%q covers %q, want %q", modal, got, want)
		}
		if modal == "" {
			continue
		}
		// Each view is in the modal, around it, above it or covered, and only one of these.
		for _, v := range views {
			covered := slices.ContainsFunc(got, func(c string) bool { return in(v, c) })
			if other := in(v, modal) || in(modal, v) || Above(v, modal, parent, kids); covered == other {
				t.Errorf("%q: %q is covered %t, and in, around or above it %t", modal, v, covered, other)
			}
		}
	}
	for modal, want := range map[string]bool{"page": true, "modal": true, "sheet": false, "root": false} {
		if got := Topped(modal, parent, kids, func(v string) bool { return v != "popup" }); got != want {
			t.Errorf("something shows above %q: %t, want %t", modal, got, want)
		}
	}
	if Topped("modal", parent, kids, func(v string) bool { return v == "beside" || v == "page" }) {
		t.Error("what the modal covers is above it")
	}
}
