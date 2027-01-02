package harmonyos

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func shownHarmonyDoc(text string, value driver.TextRange) *fieldDoc {
	f := &fieldDoc{latest: &driver.AccessibilityDocument{Text: text, Value: value}}
	f.show()
	return f
}

func TestFieldDocumentMapsEditsToTheValue(t *testing.T) {
	for _, c := range []struct {
		name, text  string
		span        driver.TextRange
		known, now  string
		want        string
		ok          bool
		wantSpanEnd int
	}{
		{"typed", "first\nsecond 😀\nthird", driver.TextRange{Start: 6, End: 21}, "second 😀\u2029third", "first\nsecond 😀!\nthird", "second 😀!\u2029third", true, 22},
		{"deleted emoji", "first\nsecond 😀\nthird", driver.TextRange{Start: 6, End: 21}, "second 😀\u2029third", "first\nsecond \nthird", "second \u2029third", true, 19},
		{"typed what follows value", "ab\ncd", driver.TextRange{Start: 0, End: 2}, "ab", "ab\n\ncd", "ab\n", true, 3},
		{"typed at value end matching next char", "abc", driver.TextRange{Start: 0, End: 2}, "ab", "abcc", "abc", true, 3},
		{"typed at value start matching prev char", "aab", driver.TextRange{Start: 1, End: 3}, "ab", "aaab", "aab", true, 4},
		{"edited before value", "first\nsecond", driver.TextRange{Start: 6, End: 12}, "second", "fist\nsecond", "", false, 0},
		{"edited after value", "first\nsecond", driver.TextRange{Start: 0, End: 5}, "first", "first\nsecond!", "", false, 0},
		{"replaced selection", "one two three", driver.TextRange{Start: 4, End: 7}, "", "one 2 three", "2", true, 5},
		{"composed inside selection part", "one two three", driver.TextRange{Start: 4, End: 7}, "", "one tXo three", "", false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := shownHarmonyDoc(c.text, c.span)
			got, ok := f.edited(c.known, c.now)
			if ok != c.ok || got != c.want {
				t.Fatalf("edited = %q, %v; want %q, %v", got, ok, c.want, c.ok)
			}
			if !ok {
				if f.shown != c.text || f.span != c.span {
					t.Fatalf("rejected edit mutated fieldDoc to %q %+v", f.shown, f.span)
				}
				return
			}
			if f.shown != c.now || f.span != (driver.TextRange{Start: c.span.Start, End: c.wantSpanEnd}) {
				t.Fatalf("fieldDoc = %q %+v; want %q end=%d", f.shown, f.span, c.now, c.wantSpanEnd)
			}
		})
	}
}

func TestFieldDocumentMapsSelectionsAndWaitsForValue(t *testing.T) {
	f := shownHarmonyDoc("first\nsecond", driver.TextRange{Start: 6, End: 12})
	if r, ok := f.toValue(driver.TextRange{Start: 8, End: 10}, "second"); !ok || r != (driver.TextRange{Start: 2, End: 4}) {
		t.Fatalf("toValue = %+v, %v", r, ok)
	}
	if r, ok := f.toValue(driver.TextRange{Start: 10, End: 8}, "second"); !ok || r != (driver.TextRange{Start: 2, End: 4}) {
		t.Fatalf("reversed toValue = %+v, %v", r, ok)
	}
	if _, ok := f.toValue(driver.TextRange{Start: 2, End: 2}, "second"); ok {
		t.Fatal("selection outside value span should not map")
	}
	if r := f.toField(driver.TextRange{Start: 3, End: 3}, "second"); r != (driver.TextRange{Start: 9, End: 9}) {
		t.Fatalf("toField = %+v", r)
	}

	g := shownHarmonyDoc("one two", driver.TextRange{Start: 4, End: 7})
	if r := g.toField(driver.TextRange{}, ""); r != (driver.TextRange{Start: 4, End: 7}) {
		t.Fatalf("toField(empty value) = %+v", r)
	}
	if r, ok := g.toValue(driver.TextRange{Start: 4, End: 7}, ""); !ok || r != (driver.TextRange{}) {
		t.Fatalf("toValue(empty value) = %+v, %v", r, ok)
	}

	f.latest = &driver.AccessibilityDocument{Text: "first\nsecond!", Value: driver.TextRange{Start: 6, End: 13}}
	if f.current("second") {
		t.Fatal("document ahead of value should wait")
	}
	if !f.current("second!") || !f.current("") {
		t.Fatal("document matching value (or empty sink) should be current")
	}

	if got := f.replaceValue("SECOND!"); got != "first\nSECOND!" {
		t.Fatalf("replaceValue = %q, want %q", got, "first\nSECOND!")
	}
}

func TestEncodeDocumentOpClampsAndFlattensRuns(t *testing.T) {
	if got := encodeDocumentOp(nil); got != "" {
		t.Fatalf("encodeDocumentOp(nil) = %q, want empty", got)
	}

	raw := encodeDocumentOp(&driver.AccessibilityDocument{
		Text:      "🚲 @Alice\nnow",
		Selection: driver.TextRange{Start: 99, End: 3},
		Runs: []driver.AccessibilityRun{
			{Start: 0, End: 9, View: 10, From: 0, To: 9},
			{Start: 10, End: 13, View: 11, From: 0, To: 3},
		},
	})
	var got harmonyDocOp
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal %q: %v", raw, err)
	}
	// UTF-16 length of "🚲 @Alice\nnow" is 2+1+6+1+3 = 13.
	if got.Text != "🚲 @Alice\nnow" || got.Start != 3 || got.End != 13 {
		t.Fatalf("decoded doc = %+v, want text='🚲 @Alice\\nnow' s=3 e=13", got)
	}
	wantRuns := []int{0, 9, 10, 0, 9, 10, 13, 11, 0, 3}
	if !slices.Equal(got.Runs, wantRuns) {
		t.Fatalf("runs = %v, want %v", got.Runs, wantRuns)
	}

	// Empty runs omit the "r" key cleanly.
	emptyRuns := encodeDocumentOp(&driver.AccessibilityDocument{
		Text:      "abc",
		Selection: driver.TextRange{Start: -5, End: -1},
	})
	var plain map[string]any
	if err := json.Unmarshal([]byte(emptyRuns), &plain); err != nil {
		t.Fatalf("unmarshal %q: %v", emptyRuns, err)
	}
	if _, hasR := plain["r"]; hasR {
		t.Fatalf("empty runs should omit r key: %s", emptyRuns)
	}
	if plain["s"] != float64(0) || plain["e"] != float64(0) {
		t.Fatalf("negative selection not clamped to 0: %s", emptyRuns)
	}
}
