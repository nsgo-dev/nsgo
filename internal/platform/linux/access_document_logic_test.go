package linux

import "testing"

func TestDocumentCharactersAndUnits(t *testing.T) {
	s := "a😀b"
	for units, chars := range []int{0, 1, 1, 2, 3} {
		if got := charsOfUnits(s, units); got != chars {
			t.Errorf("charsOfUnits(%d) = %d, want %d", units, got, chars)
		}
	}
	for chars, units := range []int{0, 1, 3, 4, 4} {
		if got := unitsOfChars(s, chars); got != units {
			t.Errorf("unitsOfChars(%d) = %d, want %d", chars, got, units)
		}
	}
	if got := charsSlice(s, 1, 3); got != "😀b" {
		t.Errorf("charsSlice(1, 3) = %q", got)
	}
	if got := charsSlice(s, 2, -1); got != "b" {
		t.Errorf("charsSlice(2, end) = %q", got)
	}
}

func TestDocumentTextAt(t *testing.T) {
	s := "Hi there. Next one.\n世界 ok\n"
	for _, c := range []struct {
		offset, granularity int
		want                string
	}{
		{0, granularityCharacter, "H"},
		{1, granularityWord, "Hi "},
		{2, granularityWord, "Hi "},
		{4, granularityWord, "there. "},
		{0, granularitySentence, "Hi there. "},
		{12, granularitySentence, "Next one.\n"},
		{3, granularityLine, "Hi there. Next one.\n"},
		{21, granularityParagraph, "世界 ok\n"},
	} {
		a, b := textAt(s, c.offset, c.granularity)
		if got := charsSlice(s, a, b); got != c.want {
			t.Errorf("textAt(%d, %d) = %q (%d-%d), want %q", c.offset, c.granularity, got, a, b, c.want)
		}
	}
}

func TestDocumentTextChange(t *testing.T) {
	for _, c := range []struct {
		old, new                 string
		start, removed, inserted int
	}{
		{"abc", "abXc", 2, 0, 1},
		{"abc", "ac", 1, 1, 0},
		{"a😀c", "a😁c", 1, 1, 1},
		{"", "new", 0, 0, 3},
		{"same", "same", 4, 0, 0},
	} {
		s, r, i := textChange(c.old, c.new)
		if s != c.start || r != c.removed || i != c.inserted {
			t.Errorf("textChange(%q, %q) = %d, %d, %d; want %d, %d, %d", c.old, c.new, s, r, i, c.start, c.removed, c.inserted)
		}
	}
}
