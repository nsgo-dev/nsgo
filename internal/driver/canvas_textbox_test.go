package driver

import (
	"slices"
	"testing"
)

func TestWrapTextApproximatesAtSpacesAndBreaks(t *testing.T) {
	d := &Drawing{}
	font := Font{Size: 10}
	// Characters of 6 points: "aaaa bb" is 42 wide, so 30 breaks it.
	var got []string
	for _, l := range d.WrapText("aaaa bb cc\ndd", 30, font) {
		got = append(got, l.Text)
	}
	if want := []string{"aaaa ", "bb cc\n", "dd"}; !slices.Equal(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	lines := d.WrapText("a\nb", 0, font)
	if len(lines) != 2 || lines[1].Bounds.Origin.Y != 12 || lines[1].Bounds.Size.Height != 12 {
		t.Fatalf("lines = %+v, want two lines 12 points apart", lines)
	}
	if lines := d.WrapText("longword x", 12, font); len(lines) != 2 || lines[0].Text != "longword " {
		t.Fatalf("an overflowing word should take its own line: %+v", lines)
	}
	if d.WrapText("", 30, font) != nil {
		t.Fatal("empty text has no lines")
	}
}

func TestFillTextBoxAlignsEachLine(t *testing.T) {
	d := &Drawing{}
	font := Font{Size: 10}
	d.SetTextAlign(TextAlignCenter).FillTextBox("aaaa bb", 10, 20, 30, font)
	var texts []DrawOp
	for _, op := range d.Ops {
		if op.Kind == DrawFillText {
			texts = append(texts, op)
		}
	}
	if len(texts) != 2 {
		t.Fatalf("ops = %+v, want a text a line", texts)
	}
	// Centered in 10–40, trailing spaces dropped; baselines 8 below each
	// 12-point line's top, its leading split around it.
	a, b := texts[0], texts[1]
	if d.OpText(&a) != "aaaa" || a.X != 25 || a.X1 != -12 || a.Y != 28 {
		t.Fatalf("first line = %+v", a)
	}
	if d.OpText(&b) != "bb" || b.X1 != -6 || b.Y != 40 {
		t.Fatalf("second line = %+v", b)
	}
	d = &Drawing{}
	d.SetTextAlign(TextAlignEnd).StrokeTextBox("ab", 0, 0, 30, font)
	if op := d.Ops[len(d.Ops)-1]; op.Kind != DrawStrokeText || op.X != 30 || op.X1 != -12 {
		t.Fatalf("end-aligned = %+v", op)
	}
}
