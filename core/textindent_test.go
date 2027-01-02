package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestTextIndentStartsEachParagraphIn lays the first line of every
// paragraph out from the indent, which its width breaks after, as CSS's
// text-indent does; texts inherit it.
func TestTextIndentStartsEachParagraphIn(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 200}, func(cx *Scope) Node {
		return View{Style: Style{TextIndent: 12, AlignItems: AlignStart}, Children: []Node{
			Text{Content: "aa bb\ncc dd", TestID: "text", Style: Style{FontSize: 10, Width: Pt(40)}},
			Text{Content: "aa", TestID: "none", Style: Style{FontSize: 10, TextIndent: -4}},
		}}
	})
	b := h.commit()
	if got := h.find("text").text.text.Style.Indent; got != 12 {
		t.Fatalf("inherited indent = %v, want 12", got)
	}
	if got := h.find("none").text.text.Style.Indent; got != 0 {
		t.Errorf("a negative indent = %v, want none", got)
	}
	var content *driver.TextContent
	for _, it := range b.Items {
		if it.Kind == driver.ItemText && it.ID == h.find("text").id {
			content = it.Text
		}
	}
	if content == nil {
		t.Fatal("no text item")
	}
	// Characters are 6 points wide: "aa" after the indent is 24, and " bb" would pass 40.
	lines := content.Layout.(LineLayout).TextLines()
	if len(lines) != 4 {
		t.Fatalf("lines = %d, want 4", len(lines))
	}
	for i, x := range []Points{12, 0, 12, 0} {
		if got := lines[i].Bounds.Origin.X; got != x {
			t.Errorf("line %d starts at %v, want %v", i, got, x)
		}
	}
	if r, ok := driver.CaretRect(content.Layout, driver.Caret{}); !ok || r.Origin.X != 12 {
		t.Errorf("the first caret = %v, %v; want it at the indent", r, ok)
	}
	if got := content.Content.Size.Height; got != 48 {
		t.Errorf("height = %v, want four lines of 12", got)
	}
}

func TestTextIndentWidensTheFirstWordsMinContent(t *testing.T) {
	for _, c := range []struct {
		text string
		want Points
	}{
		{"aa bbbb", 24},     // bbbb is wider than the indent and aa
		{"aaaa bb", 36},     // aaaa after the indent
		{"bb\naaaa", 36},    // the second paragraph's first word
		{"bb aaaa\ncc", 24}, // aaaa is in no first place
		{"  aaaa", 36},      // leading spaces do not move it
	} {
		p := ApproxTextEngine{}.Prepare(&driver.AttributedText{Text: c.text, Style: driver.TextStyle{Font: Font{Size: 10}, Indent: 12}})
		tn := &textNode{text: driver.AttributedText{Text: c.text, Style: driver.TextStyle{Font: Font{Size: 10}, Indent: 12}},
			engine: ApproxTextEngine{}, minWidth: -1, ratio: 1}
		if got := tn.minContent(); got != c.want {
			t.Errorf("%q: min-content = %v, want %v", c.text, got, c.want)
		}
		// The whole text unwrapped is as wide as its widest line, the indent included.
		if got := p.Measure(Auto).Width; got < c.want {
			t.Errorf("%q: unwrapped width %v under its min-content %v", c.text, got, c.want)
		}
		p.Release()
	}
}

// Inputs ignore an inherited first-line indent, as native fields have none.
func TestInputsIgnoreTextIndent(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 200}, func(cx *Scope) Node {
		return View{Style: Style{TextIndent: 12}, Children: []Node{
			Text{Content: "indented", TestID: "text"},
			Input{TestID: "inherited"},
			Input{TestID: "own", Style: Style{TextIndent: 12}},
		}}
	})
	b := h.commit()
	if got := h.find("text").text.text.Style.Indent; got != 12 {
		t.Fatalf("text indent = %v, want 12", got)
	}
	seen := 0
	for _, it := range b.Items {
		if it.Kind == driver.ItemInput {
			seen++
			if got := it.Input().Style.Indent; got != 0 {
				t.Errorf("input %d indent = %v, want 0", it.ID, got)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("inputs = %d, want 2", seen)
	}
}
