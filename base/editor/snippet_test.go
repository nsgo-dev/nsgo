package editor

import (
	"reflect"
	"testing"
)

func TestSnippetExpandsPlaceholdersAndEscapes(t *testing.T) {
	for _, tc := range []struct{ source, text string }{
		{`a $1 b ${2:two} c ${3} d \$ e \\ f \} g`, `a  b two c  d $ e \ f } g`},
		{`${1|one,two|} ${VAR:seen} $VAR ${2:outer ${3:inner}}`, "one seen  outer inner"},
		{"x\r\ny\rz", "x\ny\nz"},
		{`${x ${ $ \q ${1:a`, `${x ${ $ \q a`},
		{`${1|a\,b,c\|d|}é`, "a,bé"},
		{`${1|a\|b,c|}`, "a|b"},
	} {
		if got := parseSnippet(tc.source).text; got != tc.text {
			t.Errorf("%q expanded to %q, want %q", tc.source, got, tc.text)
		}
	}
	got := parseSnippet(`a ${2:two} $1`).placeholders
	want := []placeholder{{2, 2, 5}, {1, 6, 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("placeholders %v, want %v", got, want)
	}
}

func TestSnippetStopsGoByNumberAndEndAtZero(t *testing.T) {
	for _, tc := range []struct {
		source string
		stops  [][][2]int
	}{
		{`$2 ${1:a} ${1:b}`, [][][2]int{{{1, 2}, {3, 4}}, {{0, 0}}, {{4, 4}}}},
		{`$1 x $0`, [][][2]int{{{0, 0}}, {{3, 3}}}},
		{`$0 $10 $2`, [][][2]int{{{2, 2}}, {{1, 1}}, {{0, 0}}}},
		{"plain", nil},
	} {
		if got := parseSnippet(tc.source).stops(); !reflect.DeepEqual(got, tc.stops) {
			t.Errorf("%q stops %v, want %v", tc.source, got, tc.stops)
		}
	}
}

func TestSnippetPlaceholdersFollowEdits(t *testing.T) {
	// "f(ab, cd)" with $1 = ab, $2 = cd and the final stop at the end.
	w := &snippetWalk{stops: [][]span{
		{{pos{0, 2}, pos{0, 4}}},
		{{pos{0, 6}, pos{0, 8}}},
		{{pos{0, 9}, pos{0, 9}}},
	}, text: span{pos{0, 0}, pos{0, 9}}, implicitFinal: true}
	// Replacing ab with a longer word moves the later ones.
	if !w.apply([]change{{from: pos{0, 2}, oldEnd: pos{0, 4}, newEnd: pos{0, 7}, old: "ab", text: "xyz"}}) {
		t.Fatal("an edit inside $1 ended the walk")
	}
	want := [][]span{{{pos{0, 2}, pos{0, 7}}}, {{pos{0, 9}, pos{0, 11}}}, {{pos{0, 12}, pos{0, 12}}}}
	if !reflect.DeepEqual(w.stops, want) {
		t.Fatalf("stops %v, want %v", w.stops, want)
	}
	// Typing at $1's end grows $1, not the text after it.
	w.apply([]change{{from: pos{0, 7}, oldEnd: pos{0, 7}, newEnd: pos{0, 8}, text: "!"}})
	if w.stops[0][0].to != (pos{0, 8}) || w.stops[1][0].from != (pos{0, 10}) {
		t.Fatalf("stops after typing at $1's end: %v", w.stops)
	}
	// An edit before the snippet moves it along.
	if !w.apply([]change{{from: pos{0, 0}, oldEnd: pos{0, 0}, newEnd: pos{1, 0}, text: "\n"}}) {
		t.Fatal("an edit before the snippet ended the walk")
	}
	if w.text != (span{pos{1, 0}, pos{1, 13}}) || w.stops[0][0] != (span{pos{1, 2}, pos{1, 8}}) || w.stops[2][0] != (span{pos{1, 13}, pos{1, 13}}) {
		t.Fatalf("after an edit before it: text %v, stops %v", w.text, w.stops)
	}
	// An edit in the snippet's text outside every placeholder ends the walk.
	if w.apply([]change{{from: pos{1, 0}, oldEnd: pos{1, 1}, newEnd: pos{1, 0}, old: "f"}}) {
		t.Fatal("an edit of the snippet's own text kept the walk")
	}
}

func TestPosIn(t *testing.T) {
	at := pos{3, 4}
	for _, tc := range []struct {
		off  int
		want pos
	}{{0, pos{3, 4}}, {2, pos{3, 6}}, {3, pos{4, 0}}, {5, pos{4, 2}}, {6, pos{5, 0}}} {
		if got := posIn(at, "ab\ncd\n", tc.off); got != tc.want {
			t.Errorf("posIn(%d) = %v, want %v", tc.off, got, tc.want)
		}
	}
}
