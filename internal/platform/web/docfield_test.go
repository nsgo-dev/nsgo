package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func shownDoc(text string, value driver.TextRange) *fieldDoc {
	f := &fieldDoc{latest: &driver.AccessibilityDocument{Text: text, Value: value}}
	f.show()
	return f
}

// Edits in a field showing a document reach its value where the value stands for the document one for one, or replaces a selection.
func TestFieldDocumentMapsEditsToTheValue(t *testing.T) {
	for _, c := range []struct {
		name, text  string
		span        driver.TextRange
		known, now  string
		want        string
		ok          bool
		wantSpanEnd int
	}{
		// "first\nsecond 😀\nthird", the value the last two lines with a sink's paragraph separator.
		{"typed", "first\nsecond 😀\nthird", driver.TextRange{Start: 6, End: 21}, "second 😀\u2029third", "first\nsecond 😀!\nthird", "second 😀!\u2029third", true, 22},
		{"deleted an emoji", "first\nsecond 😀\nthird", driver.TextRange{Start: 6, End: 21}, "second 😀\u2029third", "first\nsecond \nthird", "second \u2029third", true, 19},
		{"typed what follows the value", "ab\ncd", driver.TextRange{Start: 0, End: 2}, "ab", "ab\n\ncd", "ab\n", true, 3},
		{"typed at the value's end, as the text after it", "abc", driver.TextRange{Start: 0, End: 2}, "ab", "abcc", "abc", true, 3},
		{"typed at the value's start, as the text before it", "aab", driver.TextRange{Start: 1, End: 3}, "ab", "aaab", "aab", true, 4},
		{"edited before the value", "first\nsecond", driver.TextRange{Start: 6, End: 12}, "second", "fist\nsecond", "", false, 0},
		{"replaced a selection", "one two three", driver.TextRange{Start: 4, End: 7}, "", "one 2 three", "2", true, 5},
		{"composed in a selection's part", "one two three", driver.TextRange{Start: 4, End: 7}, "", "one tXo three", "", false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := shownDoc(c.text, c.span)
			got, ok := f.edited(c.known, c.now)
			if ok != c.ok || got != c.want {
				t.Fatalf("edited = %q, %v, want %q, %v", got, ok, c.want, c.ok)
			}
			if !ok {
				if f.shown != c.text || f.span != c.span {
					t.Fatalf("an edit not the value's moved the field to %q %+v", f.shown, f.span)
				}
				return
			}
			if f.shown != c.now || f.span != (driver.TextRange{Start: c.span.Start, End: c.wantSpanEnd}) {
				t.Fatalf("shows %q with the value at %+v", f.shown, f.span)
			}
		})
	}
}

// Selections map between the element and the value, and a document comes into the field once the value it goes with has.
func TestFieldDocumentMapsSelectionsAndWaitsForItsValue(t *testing.T) {
	f := shownDoc("first\nsecond", driver.TextRange{Start: 6, End: 12})
	if r, ok := f.toValue(driver.TextRange{Start: 8, End: 10}, "second"); !ok || r != (driver.TextRange{Start: 2, End: 4}) {
		t.Fatalf("toValue = %+v, %v", r, ok)
	}
	if _, ok := f.toValue(driver.TextRange{Start: 2, End: 2}, "second"); ok {
		t.Fatal("a selection outside the value mapped to it")
	}
	if r := f.toField(driver.TextRange{Start: 3, End: 3}, "second"); r != (driver.TextRange{Start: 9, End: 9}) {
		t.Fatalf("toField = %+v", r)
	}
	// An empty value replaces the selection it stands for.
	g := shownDoc("one two", driver.TextRange{Start: 4, End: 7})
	if r := g.toField(driver.TextRange{}, ""); r != (driver.TextRange{Start: 4, End: 7}) {
		t.Fatalf("toField of an empty value = %+v", r)
	}
	if r, ok := g.toValue(driver.TextRange{Start: 4, End: 7}, ""); !ok || r != (driver.TextRange{}) {
		t.Fatalf("toValue of the replaced selection = %+v, %v", r, ok)
	}
	// A document for a longer value than the field reports waits for it.
	f.latest = &driver.AccessibilityDocument{Text: "first\nsecond!", Value: driver.TextRange{Start: 6, End: 13}}
	if f.current("second") {
		t.Fatal("a document ahead of its value is current")
	}
	if !f.current("second!") || !f.current("") {
		t.Fatal("a document with its value is not current")
	}
}
