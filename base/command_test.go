package base

import (
	"fmt"
	"slices"
	"testing"
)

func TestFilterCommandsRanks(t *testing.T) {
	items := []CommandItem{
		{ID: "keyword", Label: "Preferences", Keywords: []string{"open"}},
		{ID: "holds", Label: "Reopen"},
		{ID: "prefix", Label: "Open file"},
		{ID: "exact", Label: "Open"},
		{ID: "both", Label: "Open recent file"},
	}
	ids := func(items []CommandItem) []string {
		out := make([]string, len(items))
		for i, item := range items {
			out[i] = item.ID
		}
		return out
	}
	if got := ids(FilterCommands(items, "OPEN")); !slices.Equal(got, []string{"exact", "prefix", "both", "holds", "keyword"}) {
		t.Fatalf("ranked %v", got)
	}
	if got := ids(FilterCommands(items, "  file open ")); !slices.Equal(got, []string{"prefix", "both"}) {
		t.Fatalf("every word must match: %v", got)
	}
	if got := ids(FilterCommands(items, " ")); !slices.Equal(got, []string{"keyword", "holds", "prefix", "exact", "both"}) {
		t.Fatalf("no words reorder: %v", got)
	}
}

func TestCommandGathersGroupsAsTheyRank(t *testing.T) {
	x := newCommandIndex([]CommandItem{
		{ID: "a", Label: "Alpha", Group: "One"},
		{ID: "b", Label: "Open", Group: "Two"},
		{ID: "c", Label: "Reopen", Group: "One"},
		{ID: "d", Label: "Open door", Group: "Two"},
	})
	shown := newCommandShown(x, x.matching("open", nil), true)
	var rows []string
	for _, r := range shown.rows {
		switch r.kind {
		case commandHeaderRow:
			rows = append(rows, "# "+r.heading)
		case commandSeparatorRow:
			rows = append(rows, "-")
		default:
			rows = append(rows, x.items[r.item].ID)
		}
	}
	if !slices.Equal(rows, []string{"# Two", "b", "d", "-", "# One", "c"}) {
		t.Fatalf("rows %v", rows)
	}
	if next := stepAmong(shown.enabled, shown.rowOf(3), listMove{kind: moveNext}); next != 2 {
		t.Fatalf("a move past the section went to %d", next)
	}
}

func TestCommandNewCommandShownEdgeCases(t *testing.T) {
	// Empty matches produce an empty shown table with safe lookups.
	xSmall := newCommandIndex([]CommandItem{
		{ID: "a", Label: "Alpha", Group: "G1"},
	})
	empty := newCommandShown(xSmall, nil, true)
	if len(empty.rows) != 0 || len(empty.keys) != 0 || len(empty.items) != 0 || len(empty.enabled) != 0 {
		t.Fatalf("empty shown not empty: %+v", empty)
	}
	if empty.rowOf(0) != -1 || empty.rowOf(-1) != -1 || empty.isEnabled(xSmall, 0) {
		t.Fatalf("empty shown lookups failed")
	}

	// Exercise > 32 groups (heap slab fallback), ungrouped items, disabled items,
	// and both separators=true and separators=false.
	const numGroups = 40
	var items []CommandItem
	for g := range numGroups {
		groupName := fmt.Sprintf("Group %02d", g)
		if g == 0 {
			groupName = "" // ungrouped section
		}
		items = append(items,
			CommandItem{ID: fmt.Sprintf("g%02d-0", g), Label: "First", Group: groupName, Disabled: g%3 == 0},
			CommandItem{ID: fmt.Sprintf("g%02d-1", g), Label: "Second", Group: groupName},
		)
	}
	x := newCommandIndex(items)
	// Match items in reverse group order so section ordering follows first-match rank.
	var matches []int
	for g := numGroups - 1; g >= 0; g-- {
		matches = append(matches, g*2+1, g*2)
	}
	for _, seps := range []bool{true, false} {
		shown := newCommandShown(x, matches, seps)
		wantHeaders := numGroups - 1 // g == 0 has empty Group
		wantSeps := 0
		if seps {
			wantSeps = numGroups - 1
		}
		wantRows := len(matches) + wantHeaders + wantSeps
		if len(shown.rows) != wantRows || len(shown.keys) != wantRows {
			t.Fatalf("seps=%v: rows=%d keys=%d, want %d", seps, len(shown.rows), len(shown.keys), wantRows)
		}
		if len(shown.items) != len(matches) {
			t.Fatalf("seps=%v: items=%d, want %d", seps, len(shown.items), len(matches))
		}
		for _, it := range shown.items {
			if got := shown.rowOf(it.item); got != it.row {
				t.Fatalf("seps=%v: rowOf(%d) = %d, want %d", seps, it.item, got, it.row)
			}
			if shown.keys[it.row] != items[it.item].ID {
				t.Fatalf("seps=%v: keys[%d] = %v, want %q", seps, it.row, shown.keys[it.row], items[it.item].ID)
			}
			wantEnabled := !items[it.item].Disabled
			if got := shown.isEnabled(x, it.item); got != wantEnabled {
				t.Fatalf("seps=%v: isEnabled(%d) = %v, want %v", seps, it.item, got, wantEnabled)
			}
		}
		// Check first item in each section matches reverse group order.
		if shown.rows[0].kind != commandHeaderRow || shown.rows[0].heading != "Group 39" {
			t.Fatalf("seps=%v: first row = %+v, want Group 39 header", seps, shown.rows[0])
		}
	}
}

func TestCommandIndexLazyFolding(t *testing.T) {
	items := []CommandItem{
		{ID: "a", Label: "Alpha", Keywords: []string{"First"}},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma", Keywords: []string{"Third", "Open"}},
	}
	x := newCommandIndex(items)
	if x.folded != nil || x.labels != nil {
		t.Fatal("newCommandIndex eagerly populated folded/labels before filtering")
	}
	// Empty query (NoFilter / initial state) and custom Filter picked path must not trigger folding.
	if got := x.matching("", nil); !slices.Equal(got, []int{0, 1, 2}) {
		t.Fatalf("empty query matches = %v, want [0 1 2]", got)
	}
	if got := x.picked([]CommandItem{items[2], items[0]}); !slices.Equal(got, []int{2, 0}) {
		t.Fatalf("picked = %v, want [2 0]", got)
	}
	if x.folded != nil || x.labels != nil {
		t.Fatal("empty query or picked() unexpectedly triggered folding")
	}

	// Non-empty query triggers lazy folding and matches both label-only and keyword items.
	if got := x.matching("beta", nil); !slices.Equal(got, []int{1}) {
		t.Fatalf("label match = %v, want [1]", got)
	}
	if x.folded == nil || x.labels == nil {
		t.Fatal("non-empty query did not populate folded/labels")
	}
	if got := x.matching("open", nil); !slices.Equal(got, []int{2}) {
		t.Fatalf("keyword match = %v, want [2]", got)
	}
}

func BenchmarkCommandIndexNoFilter(b *testing.B) {
	items := make([]CommandItem, 200)
	for i := range items {
		items[i] = CommandItem{
			ID:       "item-" + string(rune('a'+i%26)) + string(rune('0'+i%10)),
			Label:    "Open Workspace Document Settings Panel",
			Keywords: []string{"File", "Project", "Configuration", "Editor", "Preferences"},
			Group:    "Workspace",
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		x := newCommandIndex(items)
		_ = x.matching("", nil)
	}
}

var benchCommandShownSink *commandShown

func makeBenchCommandItems(n int) []CommandItem {
	groups := []string{"Navigation", "Files", "Editor", "Git", "View", "Preferences"}
	verbs := []string{"Open", "Close", "Toggle", "Switch", "Search", "Format"}
	nouns := []string{"File", "Panel", "Branch", "Terminal", "Setting", "Symbol"}
	items := make([]CommandItem, n)
	for i := range items {
		g := groups[i%len(groups)]
		v := verbs[(i/len(groups))%len(verbs)]
		noun := nouns[(i/36)%len(nouns)]
		items[i] = CommandItem{
			ID:       fmt.Sprintf("cmd-%04d", i),
			Label:    fmt.Sprintf("%s %s %d", v, noun, i),
			Keywords: []string{g, v, noun},
			Group:    g,
			Disabled: i%20 == 19,
		}
	}
	return items
}

func BenchmarkCommandNewCommandShown1200(b *testing.B) {
	items := makeBenchCommandItems(1200)
	x := newCommandIndex(items)
	all := x.matching("", nil)
	q1 := x.matching("open", nil)
	q2 := x.matching("file", nil)
	q3 := x.matching("open file", nil)
	stages := [][]int{all, q1, q2, q3, all}

	b.Run("Full1200", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchCommandShownSink = newCommandShown(x, all, true)
		}
	})

	b.Run("TypingCycle", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, matches := range stages {
				benchCommandShownSink = newCommandShown(x, matches, true)
			}
		}
	})
}
