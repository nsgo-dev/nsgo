package base

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSelectedTitlesDuplicateFirstWinsAndBoundsWork(t *testing.T) {
	items := []SelectItem{
		{Value: "a", Title: "Alpha 1"},
		{Value: "b", Title: "Beta"},
		{Value: "a", Title: "Alpha 2"},
		{Value: "c", Title: "Gamma"},
	}
	if got := selectedTitles(items, []string{"c", "a", "missing", "b"}).Text; got != "Gamma, Alpha 1, Beta" {
		t.Fatalf("selectedTitles = %q, want %q", got, "Gamma, Alpha 1, Beta")
	}

	// Single-select fast path must not allocate a lookup map.
	bigItems := make([]SelectItem, 2000)
	for i := range bigItems {
		bigItems[i] = SelectItem{Value: fmt.Sprintf("v-%d", i), Title: fmt.Sprintf("Title %d", i)}
	}
	if a := testing.AllocsPerRun(20, func() {
		if got := selectedTitles(bigItems, []string{"v-1999"}).Text; got != "Title 1999" {
			t.Fatalf("single selectedTitles = %q", got)
		}
	}); a != 0 {
		t.Fatalf("single-select selectedTitles allocated %v times, want 0", a)
	}

	// Multi-select builds one map in O(N + S) rather than O(N * S).
	sel200 := make([]string, 200)
	for i := range sel200 {
		sel200[i] = fmt.Sprintf("v-%d", i*5)
	}
	got := selectedTitles(bigItems, sel200).Text
	if !strings.HasPrefix(got, "Title 0, Title 5,") || !strings.HasSuffix(got, "Title 995") {
		t.Fatalf("multi selectedTitles unexpected result: %q", got[:min(len(got), 40)])
	}
}

func TestComboboxMultiSelectHighlightUsesHashLookup(t *testing.T) {
	items := make([]SelectItem, 500)
	for i := range items {
		items[i] = SelectItem{Value: fmt.Sprintf("item-%d", i), Title: fmt.Sprintf("Item %d", i)}
	}
	selected := make([]string, 100)
	for i := range selected {
		selected[i] = fmt.Sprintf("item-%d", 300+i)
	}
	var open *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return Combobox{
			TestID:   "cb",
			Multiple: true,
			Items:    func() []SelectItem { return items },
			Value:    func() []string { return selected },
			Open:     open.Get,
		}
	})
	app.Settle()
	open.Set(true)
	app.Settle()
	// Opening focuses the first selected item ("Item 300") without O(N*S) scans.
	if node := app.Find("label:Item 300"); node == nil {
		t.Fatal("expected first selected item to be shown in opened Combobox")
	}
}
