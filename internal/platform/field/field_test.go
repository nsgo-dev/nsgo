package field

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func newState(events ...driver.EventKind) (*State, *[]driver.Event) {
	var got []driver.Event
	s := &State{ID: 7, Dispatch: func(ev driver.Event) { got = append(got, ev) }}
	for _, k := range events {
		s.Events |= 1 << k
	}
	return s, &got
}

func TestEditsAndStaleValues(t *testing.T) {
	s, got := newState()
	if !s.Edited("a") || s.Edited("a") {
		t.Fatal("an edit to the known text was reported")
	}
	if len(*got) != 1 || (*got)[0].Kind != driver.EventChangeText || (*got)[0].Count != 1 {
		t.Fatalf("events %+v", *got)
	}
	if s.Value("x", 0) {
		t.Fatal("a value older than the edit was applied")
	}
	if !s.Value("A", 1) || s.Known() != "A" || s.Edited("A") {
		t.Fatal("the app's value was not applied and known")
	}
}

func TestCompositionClauses(t *testing.T) {
	s, got := newState(driver.EventCompositionChange)
	dotted := []driver.CompositionClause{{Range: driver.TextRange{End: 2}, Underline: driver.CompositionUnderlineDotted}}
	s.Compose(true, "ni", dotted, "")
	// The same text restyled is a change; the same clauses again are not.
	thick := []driver.CompositionClause{{Range: driver.TextRange{End: 2}, Thick: true}}
	s.Compose(true, "ni", thick, "")
	s.Compose(true, "ni", thick, "")
	s.Compose(false, "", nil, "你")
	if len(*got) != 3 {
		t.Fatalf("events %+v, want 3", *got)
	}
	if c := (*got)[0].Clauses; len(c) != 1 || c[0].Underline != driver.CompositionUnderlineDotted {
		t.Fatalf("first clauses %+v", c)
	}
	if c := (*got)[1].Clauses; len(c) != 1 || !c[0].Thick {
		t.Fatalf("second clauses %+v", c)
	}
	if ev := (*got)[2]; !ev.Finished || ev.Clauses != nil {
		t.Fatalf("end %+v", ev)
	}
	// The event keeps its own copy.
	thick[0].Thick = false
	if !(*got)[1].Clauses[0].Thick {
		t.Fatal("the reported clauses alias the caller's")
	}
}
func TestValueHeldDuringComposition(t *testing.T) {
	s, got := newState(driver.EventCompositionChange)
	s.Compose(true, "ni", nil, "")
	if s.Value("X", 0) {
		t.Fatal("a value was applied during a composition")
	}
	s.Edited("你")
	// The committed text was reported after the value: it is dropped.
	if _, apply := s.Compose(false, "", nil, "你"); apply {
		t.Fatal("a stale held value was applied")
	}
	s.Compose(true, "hao", nil, "你")
	s.Value("你!", 1)
	if v, apply := s.Compose(false, "", nil, "你"); !apply || v != "你!" {
		t.Fatalf("held value %q %v", v, apply)
	}
	n := 0
	for _, ev := range *got {
		if ev.Kind == driver.EventCompositionChange {
			n++
		}
	}
	if n != 4 {
		t.Fatalf("%d composition events, want 4", n)
	}
}

func TestHoldsAFreshValue(t *testing.T) {
	s, _ := newState()
	s.Compose(true, "ni", nil, "")
	if s.Holds() {
		t.Fatal("holds with no value set")
	}
	s.Value("", 0)
	if !s.Holds() {
		t.Fatal("does not hold the value set during the composition")
	}
	s.Edited("n")
	if s.Holds() {
		t.Fatal("holds a value an edit made stale")
	}
	s.Compose(false, "", nil, "n")
	s.Compose(true, "hao", nil, "n")
	s.Value("", 1)
	if v, apply := s.Compose(false, "", nil, "n"); !apply || v != "" || s.Holds() {
		t.Fatalf("held value %q %v, still holds %v", v, apply, s.Holds())
	}
}

func TestInsertAndReturn(t *testing.T) {
	s, got := newState(driver.EventKeyPress, driver.EventSubmitEditing)
	s.Config.MaxLength = 3
	if kept, ok, whole := s.Insert("ab", 0, "c\nd"); kept != "c" || !ok || whole {
		t.Fatalf("kept %q %v %v", kept, ok, whole)
	}
	if _, ok, _ := s.Insert("abc", 0, "d"); ok {
		t.Fatal("a full field took more")
	}
	if insert, blur := s.Return("abc", false); insert || !blur {
		t.Fatal("a single line's return did not blur and submit")
	}
	s.Config.Multiline = true
	if insert, _ := s.Return("abc", false); !insert {
		t.Fatal("a multiline return did not break the line")
	}
	s.Config.SubmitBehavior = driver.SubmitBehaviorSubmit
	if insert, _ := s.Return("abc", true); !insert {
		t.Fatal("shift-return did not break the line")
	}
	if insert, blur := s.Return("abc", false); insert || blur {
		t.Fatal("submit blurred")
	}
	var keys []string
	for _, ev := range *got {
		if ev.Kind == driver.EventKeyPress {
			keys = append(keys, ev.Text)
		}
	}
	if len(keys) != 3 || keys[0] != "c" || keys[1] != "Enter" {
		t.Fatalf("keys %q", keys)
	}
}

// TestReplaced checks the range a backend replaces to turn one text into another, in UTF-16 units, as an accepted suggestion replaces its trigger and query.
func TestReplaced(t *testing.T) {
	for _, c := range []struct {
		old, text  string
		start, end int
		insert     string
	}{
		{"@re", "README.md", 0, 3, "README.md"},
		{"hi @re there", "hi README.md there", 3, 6, "README.md"},
		{"see @al", "see @alice ", 7, 7, "ice "},
		{"same", "same", 4, 4, ""},
		{"", "new", 0, 0, "new"},
		{"draft", "", 0, 5, ""},
		{"aaa", "aaaa", 3, 3, "a"},
		// Offsets past an emoji count its two units.
		{"😀 @b", "😀 @bob", 5, 5, "ob"},
		// Emoji that share a high surrogate are replaced whole.
		{"x😀y", "x😁y", 1, 3, "😁"},
		{"😀", "😀😁", 2, 2, "😁"},
		{"a😀😁", "a😁", 1, 3, ""},
	} {
		start, end, insert := Replaced(c.old, c.text)
		if start != c.start || end != c.end || insert != c.insert {
			t.Errorf("Replaced(%q, %q) = %d, %d, %q, want %d, %d, %q", c.old, c.text, start, end, insert, c.start, c.end, c.insert)
		}
	}
}
