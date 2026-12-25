package base

import (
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
