package editor

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

func filterCompletions(query string, items ...CompletionItem) ([]CompletionItem, [][]int) {
	e := ed{st: newState(query), comp: completion{id: 1, items: items}}
	e.st.setSels([]selection{caret(pos{0, len(query)})})
	return e.filtered()
}

func TestCompletionHighlightUsesLabelBytes(t *testing.T) {
	for _, tc := range []struct {
		query, label, filter string
		hits                 []int
		marked               string
	}{
		{"x", "İx", "", []int{2}, "İ[x]"},   // İ lowers to i (two bytes to one).
		{"x", "Ⱥx文", "", []int{2}, "Ⱥ[x]文"}, // Ⱥ lowers to ⱥ (two bytes to three).
		{"ⱥx", "İȺ文X!", "", []int{2, 7}, "İ[Ⱥ]文[X]!"},
		{"İx", "İx", "", []int{0, 2}, "[İ][x]"},
		{"x", "aİx!", "Ⱥx", []int{3}, "aİ[x]!"},
		{"x", "other", "İx", nil, "other"},
		{"ab", "a界b-a--b", "", []int{0, 4}, "[a]界[b]-a--b"},
	} {
		t.Run(tc.label+"/"+tc.query, func(t *testing.T) {
			items, hits := filterCompletions(tc.query, CompletionItem{Label: tc.label, FilterText: tc.filter})
			if len(items) != 1 || !slices.Equal(hits[0], tc.hits) {
				t.Fatalf("hits %v, want one item with hits %v", hits, tc.hits)
			}
			var joined, marked strings.Builder
			for _, span := range matchSpans(items[0].Label, hits[0], core.Style{}, "hit") {
				if !utf8.ValidString(span.Content) {
					t.Fatalf("invalid UTF-8 span %q", span.Content)
				}
				joined.WriteString(span.Content)
				if span.Class == "hit" {
					marked.WriteString("[" + span.Content + "]")
				} else {
					marked.WriteString(span.Content)
				}
			}
			if joined.String() != tc.label || marked.String() != tc.marked {
				t.Errorf("label %q, highlights %q; want %q, %q", joined.String(), marked.String(), tc.label, tc.marked)
			}
		})
	}
}

func TestCompletionCaseScoreUsesFilterBytes(t *testing.T) {
	for _, prefix := range []string{"İ", "Ⱥ"} {
		// Both sort text and the labels' case favor the wrong filter.
		items, _ := filterCompletions("x",
			CompletionItem{Label: "ax", FilterText: prefix + "X"},
			CompletionItem{Label: "zX", FilterText: prefix + "x"})
		if len(items) != 2 || items[0].Label != "zX" {
			t.Errorf("filter prefix %q: got %v, want zX before ax", prefix, items)
		}
	}
}

func TestCompletionASCIIRanking(t *testing.T) {
	items, _ := filterCompletions("rec",
		CompletionItem{Label: "r_ec"}, CompletionItem{Label: "direct"},
		CompletionItem{Label: "Receipt"}, CompletionItem{Label: "receipt"},
		CompletionItem{Label: "record", SortText: "A"}, CompletionItem{Label: "precise"},
		CompletionItem{Label: "reject"}, CompletionItem{Label: "read"})
	var labels []string
	for _, item := range items {
		labels = append(labels, item.Label)
	}
	want := []string{"record", "receipt", "Receipt", "precise", "direct", "r_ec", "reject"}
	if !slices.Equal(labels, want) {
		t.Errorf("got %v, want %v", labels, want)
	}
}
