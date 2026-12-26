package main

import "testing"

// TestNoEmptyGroups checks that a target omitting every demo of a group
// leaves neither an empty group nor an empty tab, and that Root renders in
// both layouts.
func TestNoEmptyGroups(t *testing.T) {
	for _, tab := range tabs {
		if len(tab.groups) == 0 {
			t.Fatalf("tab %q has no groups; empty tabs must be omitted", tab.id)
		}
		for _, g := range tab.groups {
			if len(g.demos) == 0 {
				t.Fatalf("group %q in tab %q has no demos", g.name, tab.id)
			}
		}
	}

	t.Run("desktop", func(t *testing.T) {
		app := startDesktop(t)
		demos := allDemos()
		if len(demos) > 0 && app.Find("id:demo-"+demos[0].name) == nil {
			t.Fatalf("initial demo %q did not mount", demos[0].name)
		}
	})

	t.Run("phone", func(t *testing.T) {
		app := startPhone(t)
		if len(tabs) > 0 && app.Find("id:index") == nil {
			t.Fatal("phone index did not mount")
		}
	})
}
