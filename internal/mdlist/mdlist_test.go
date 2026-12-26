package mdlist

import (
	"strings"
	"testing"
)

func TestBreak(t *testing.T) {
	// | is the caret, and two of them hold the selection.
	for _, tc := range []struct{ name, text, want string }{
		{"bullet", "- one|", "- one\n- |"},
		{"star", "* one|", "* one\n* |"},
		{"plus", "+ one|", "+ one\n+ |"},
		{"number", "9. one|", "9. one\n10. |"},
		{"number with a bracket", "1) one|", "1) one\n2) |"},
		{"done task", "- [x] one|", "- [x] one\n- [ ] |"},
		{"numbered task", "1. [ ] one|", "1. [ ] one\n2. [ ] |"},
		{"indented", "- one\n\t- two|", "- one\n\t- two\n\t- |"},
		{"wide marker", "-   one|", "-   one\n-   |"},
		{"in the middle", "- one| two\n- three", "- one\n- | two\n- three"},
		{"before the words", "- |one", "- \n- |one"},
		{"selection", "- one| and |two", "- one\n- |two"},
		{"later line", "see\n- one|\n\nend", "see\n- one\n- |\n\nend"},
		{"other scripts", "- 一つ目 😀|", "- 一つ目 😀\n- |"},
		{"empty bullet", "- one\n- |", "- one\n|"},
		{"empty number", "1. one\n2. |\nend", "1. one\n|\nend"},
		{"empty task", "- [ ] |", "|"},
		{"empty item with spaces after the caret", "- one\n- |  \nend", "- one\n|\nend"},
		{"selection in an empty item", "- |  |", "- \n- |"},
		{"plain", "one|", ""},
		{"empty", "|", ""},
		{"before the marker", "|- one", ""},
		{"no space after the sign", "-one|", ""},
		{"rule", "---|", ""},
		{"date", "2026-12-27|", ""},
		{"long number", "1234567890. one|", ""},
		{"line after a list", "- one\ntwo|", ""},
		{"link in brackets", "- [a] one|", "- [a] one\n- |"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, selected, _ := strings.Cut(tc.text, "|")
			selected, after, ok := strings.Cut(selected, "|")
			if !ok {
				selected, after = "", selected
			}
			text := before + selected + after
			from, to, insert, ok := Break(text, len(before), len(before)+len(selected))
			got := ""
			if ok {
				got = text[:from] + insert + "|" + text[to:]
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
