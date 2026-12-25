package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A wrapping text sized by its content keeps its longest word whole in less
// room, while a text given its width keeps that width.
func TestFitContentTextKeepsItsLongestWord(t *testing.T) {
	const content = "aa bbbbbb cc"
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		narrow := func(id string, self Align, text Style) Node {
			return View{Style: Style{Width: Pt(20), AlignItems: self}, Children: []Node{
				Text{TestID: id, Content: content, Style: text},
			}}
		}
		return View{Style: Style{AlignItems: AlignStart}, Children: []Node{
			narrow("start", AlignStart, Style{}),
			narrow("stretched", AlignStretch, Style{}),
			narrow("sized", AlignStart, Style{Width: Pt(20)}),
			narrow("capped", AlignStart, Style{MaxWidth: Pt(30)}),
			narrow("indented", AlignStart, Style{TextIndent: 12}),
			View{Style: Style{Width: Pt(20), Height: Pt(40)}, Children: []Node{
				Text{TestID: "absolute", Content: content, Style: Style{Position: Absolute}},
			}},
			View{Style: Style{Width: Pt(300)}, Children: []Node{
				View{Style: Style{AlignItems: AlignStart}, Children: []Node{
					Text{TestID: "roomy", Content: content},
				}},
			}},
		}}
	})
	h.commit()
	measure := func(s string, indent Points) Points {
		st := new(textFields).textStyle()
		st.Indent = indent
		p := h.tree.text.Prepare(&driver.AttributedText{Text: s, Style: st})
		defer p.Release()
		return ceil(p.Measure(Auto).Width, 1)
	}
	word, whole := measure("bbbbbb", 0), measure(content, 0)
	if word <= 30 {
		t.Fatalf("the longest word is %v wide, too narrow for this test", word)
	}
	for _, c := range []struct {
		id   string
		want Points
	}{
		{"start", word},
		{"absolute", word},
		{"stretched", 20},
		{"sized", 20},
		{"capped", 30},
		{"indented", max(word, measure("aa", 12))},
		{"roomy", whole},
	} {
		if got := h.find(c.id).frame.Size.Width; got != c.want {
			t.Errorf("%s: width %v, want %v", c.id, got, c.want)
		}
	}
	// The longest word stands on a line of its own.
	if got, want := h.find("start").frame.Size.Height, h.find("roomy").frame.Size.Height*3; got != want {
		t.Errorf("start: height %v, want three lines' %v", got, want)
	}
}
