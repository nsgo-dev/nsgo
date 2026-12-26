package driver

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestArcToTouchesBothLines(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().MoveTo(0, 0).ArcTo(100, 0, 100, 100, 20)
	arc := d.Ops[len(d.Ops)-1]
	if arc.Kind != DrawArc || !close(float64(arc.X), 80) || !close(float64(arc.Y), 20) || arc.R() != 20 || arc.CCW() {
		t.Fatalf("arc = %+v, want clockwise around (80, 20)", arc)
	}
	if !close(float64(arc.A0()), -math.Pi/2) || !close(float64(arc.A1()), 0) {
		t.Fatalf("arc runs from %v to %v, want -π/2 to 0", arc.A0(), arc.A1())
	}
	// Without a current point it only starts a subpath; collinear points
	// draw a line.
	d = &Drawing{}
	d.BeginPath().ArcTo(10, 10, 20, 20, 5)
	if op := d.Ops[len(d.Ops)-1]; op.Kind != DrawMoveTo || op.X != 10 {
		t.Fatalf("op = %+v, want a move to the first point", op)
	}
	d.ArcTo(20, 20, 30, 30, 5)
	if op := d.Ops[len(d.Ops)-1]; op.Kind != DrawLineTo || op.X != 20 {
		t.Fatalf("op = %+v, want a line to the corner", op)
	}
}

func TestArcToReadsTheCurrentPointUnderTheTransform(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().MoveTo(0, 0).Translate(50, 0).ArcTo(50, 0, 50, 100, 10)
	// (0, 0) was recorded before the translation: it is (-50, 0) now.
	arc := d.Ops[len(d.Ops)-1]
	if arc.Kind != DrawArc || !close(float64(arc.X), 40) || !close(float64(arc.Y), 10) {
		t.Fatalf("arc = %+v, want around (40, 10)", arc)
	}
}

func TestEllipseArcsAreRotatedCubics(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().EllipseArc(0, 0, 20, 10, math.Pi/2, 0, math.Pi, false)
	if d.Ops[1].Kind != DrawMoveTo || !close(float64(d.Ops[1].X), 0) || !close(float64(d.Ops[1].Y), 20) {
		t.Fatalf("start = %+v, want the rotated x radius at (0, 20)", d.Ops[1])
	}
	last := d.Ops[len(d.Ops)-1]
	if last.Kind != DrawCubicTo || !close(float64(last.X), 0) || !close(float64(last.Y), -20) {
		t.Fatalf("end = %+v, want (0, -20)", last)
	}
	if n := len(d.Ops) - 2; n != 2 {
		t.Fatalf("%d curves for a half turn, want 2", n)
	}
}

func TestRoundRectCornersScaleTogether(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().RoundRectCorners(0, 0, 100, 50, 80, 0, 0, 20)
	// The left side needs 80 + 20 of 50: every radius halves.
	if op := d.Ops[1]; op.Kind != DrawMoveTo || op.X != 40 {
		t.Fatalf("start = %+v, want at x 40", op)
	}
	if !d.IsPointInPath(50, 25, NonZero) || d.IsPointInPath(2, 2, NonZero) {
		t.Fatal("the rounded corner should cut the top left")
	}
}

func TestPathsKeepTheCurrentPath(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().Scale(2, 2).MoveTo(1, 1).LineTo(5, 1).ResetTransform().
		FillRect(0, 0, 10, 10).LineTo(10, 10).Stroke()
	// The current path is built again under the scale it was built in.
	var set []DrawOp
	for _, op := range d.Ops {
		if op.Kind == DrawSetTransform {
			set = append(set, op)
		}
	}
	// The app's reset, then the scale the path was built in.
	if len(set) != 2 || set[1].X1 != 2 || set[1].Y2 != 2 {
		t.Fatalf("set transforms = %+v, want the reset and the scale", set)
	}
	if !d.IsPointInStroke(10, 2) || !d.IsPointInStroke(10, 6) {
		t.Fatal("the stroke should run from (2, 2) to (10, 2) and on to (10, 10)")
	}
}

func countOps(d *Drawing, kind DrawKind) int {
	n := 0
	for _, op := range d.Ops {
		if op.Kind == kind {
			n++
		}
	}
	return n
}

func TestFillRectsLeaveTheCurrentPathAside(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().MoveTo(0, 0)
	for i := 1; i <= 100; i++ {
		d.LineTo(float32(i), 0)
	}
	for i := range 100 {
		d.FillRect(float32(i), 10, 1, 1)
	}
	// Each rectangle on its own: a path begun, the rectangle, the fill
	// and a path begun again.
	const want = 102 + 100*4
	if n := len(d.Ops); n != want {
		t.Fatalf("%d ops, want %d", n, want)
	}
	if !d.IsPointInStroke(50, 0) || len(d.Ops) != want {
		t.Fatal("a query should see the line as the current path and record nothing")
	}
	d.LineTo(100, 50).Stroke()
	// The line is recorded again once, before the line that extends it.
	if n := countOps(d, DrawLineTo); n != 100+100+1 {
		t.Fatalf("%d lines, want the line twice and the new one", n)
	}
	if !d.IsPointInStroke(50, 0) || !d.IsPointInStroke(100, 25) {
		t.Fatal("the stroke should follow the line and its extension")
	}
}

func TestBeginPathDropsAPathLeftAside(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().MoveTo(0, 0).LineTo(10, 0).FillRect(0, 10, 5, 5).
		BeginPath().MoveTo(0, 20).LineTo(10, 20).Stroke()
	if n := countOps(d, DrawLineTo); n != 2 {
		t.Fatalf("%d lines, want each line once", n)
	}
	if d.IsPointInStroke(5, 0) || !d.IsPointInStroke(5, 20) {
		t.Fatal("the first line should be gone from the current path")
	}
}

func TestArcsJoinAPathLeftAside(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().MoveTo(0, 0).LineTo(50, 0).FillRect(0, 10, 5, 5)
	n := len(d.Ops)
	d.ArcTo(100, 0, 100, 50, 20)
	if d.Ops[n].Kind != DrawSave || d.Ops[n+2].Kind != DrawLineTo {
		t.Fatalf("ops after the rectangle = %v, want the line recorded again before the arc", d.Ops[n:n+3])
	}
	if !d.IsPointInStroke(25, 0) {
		t.Fatal("the line should still be part of the current path")
	}
}

func TestPointInPathRulesAndStrokes(t *testing.T) {
	d := &Drawing{}
	d.BeginPath().Rect(0, 0, 100, 100).Rect(25, 25, 50, 50)
	if !d.IsPointInPath(50, 50, NonZero) || d.IsPointInPath(50, 50, EvenOdd) {
		t.Fatal("the inner square is a hole by the even-odd rule only")
	}
	if !d.IsPointInPath(10, 10, EvenOdd) || d.IsPointInPath(150, 50, NonZero) {
		t.Fatal("wrong outside the hole")
	}
	d.SetLineWidth(10).SetLineCap(CapButt).BeginPath().MoveTo(0, 200).LineTo(100, 200)
	if !d.IsPointInStroke(50, 204) || d.IsPointInStroke(50, 206) || d.IsPointInStroke(-3, 200) {
		t.Fatal("a butt stroke is 10 wide and ends at its points")
	}
	d.SetLineCap(CapSquare)
	if !d.IsPointInStroke(-3, 200) {
		t.Fatal("a square cap reaches half the width past the end")
	}
	// Strokes follow the transform: a scaled line width is wider.
	d.Scale(2, 2).SetLineWidth(10)
	if !d.IsPointInStroke(50, 209) {
		t.Fatal("the scaled stroke should be 20 wide")
	}
	p := MustParsePath("M 0 0 h 10 v 10 h -10 z")
	if !d.PathContains(p, 15, 15, NonZero) || d.PathContains(p, 25, 15, NonZero) {
		t.Fatal("the path should be filled under the scale")
	}
}

func TestTextsArePlacedByAlignAndBaseline(t *testing.T) {
	d := &Drawing{}
	font := Font{Size: 10}
	d.SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineTop).FillText("abcd", 100, 50, font)
	op := d.Ops[len(d.Ops)-1]
	// Approximated: 4 characters of 6 points, an ascent of 8.
	if op.X != 100 || op.X1 != -12 || op.Y1 != 8 {
		t.Fatalf("text = %+v, want 12 left of 100 and 8 down", op)
	}
	d.Save().SetTextAlign(TextAlignEnd).Restore().FillText("ab", 0, 0, font)
	if op := d.Ops[len(d.Ops)-1]; op.X1 != -6 {
		t.Fatalf("restore lost the alignment: %+v", op)
	}
	// Right is end and left is start, whatever the text's direction.
	d.SetTextAlign(TextAlignRight).FillText("ab", 0, 0, font)
	if op := d.Ops[len(d.Ops)-1]; op.X1 != -12 {
		t.Fatalf("right-aligned text = %+v, want 12 left of 0", op)
	}
	d.SetTextAlign(TextAlignLeft).StrokeText("שלום", 0, 0, font)
	if op := d.Ops[len(d.Ops)-1]; op.X1 != 0 {
		t.Fatalf("left-aligned right-to-left text = %+v, want at 0", op)
	}
	if w := d.MeasureText("abc", font); w != 18 {
		t.Fatalf("width = %v, want 18", w)
	}
}

func TestDrawTextDoesNotCreateTrackAndPreservesState(t *testing.T) {
	d := &Drawing{}
	font := Font{Size: 10}

	// Default align/baseline after a RoundRect must not allocate drawTrack.
	d.BeginPath().RoundRect(0, 0, 80, 24, 6).Fill()
	d.FillText("abcd", 10, 20, font)
	if d.track != nil {
		t.Fatal("FillText unexpectedly initialized drawTrack")
	}
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignStart || op.TextBaseline() != BaselineAlphabetic || op.X1 != 0 || op.Y1 != 0 {
		t.Fatalf("default FillText = %+v", op)
	}

	// Save / SetTextAlign / SetTextBaseline / FillText / Restore / StrokeText.
	d.Save().SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineTop).FillText("abcd", 100, 50, font)
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignCenter || op.TextBaseline() != BaselineTop || op.X1 != -12 || op.Y1 != 8 {
		t.Fatalf("saved FillText = %+v, want center/top (-12, 8)", op)
	}
	d.Restore().StrokeText("abcd", 100, 50, font)
	if d.track != nil {
		t.Fatal("Save/Restore/StrokeText unexpectedly initialized drawTrack")
	}
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignStart || op.TextBaseline() != BaselineAlphabetic || op.X1 != 0 || op.Y1 != 0 {
		t.Fatalf("restored StrokeText = %+v, want start/alphabetic (0, 0)", op)
	}

	// Mismatched Restore leaves current align/baseline untouched.
	d.SetTextAlign(TextAlignEnd).SetTextBaseline(BaselineBottom).Restore().FillText("ab", 0, 0, font)
	if d.track != nil {
		t.Fatal("mismatched Restore unexpectedly initialized drawTrack")
	}
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignEnd || op.TextBaseline() != BaselineBottom || op.X1 != -12 || op.Y1 != -2 {
		t.Fatalf("after mismatched Restore = %+v, want end/bottom (-12, -2)", op)
	}

	// FillTextBox and StrokeTextBox also avoid drawTrack.
	d.FillTextBox("aaaa bb", 10, 20, 30, font)
	d.StrokeTextBox("ab", 0, 0, 30, font)
	if d.track != nil {
		t.Fatal("FillTextBox/StrokeTextBox unexpectedly initialized drawTrack")
	}

	// AppendDrawing propagates align/baseline state without triggering drawTrack.
	src := (&Drawing{}).SetTextAlign(TextAlignCenter).SetTextBaseline(BaselineMiddle)
	d.AppendDrawing(src)
	d.FillText("ab", 0, 0, font)
	if d.track != nil {
		t.Fatal("AppendDrawing + FillText unexpectedly initialized drawTrack")
	}
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignCenter || op.TextBaseline() != BaselineMiddle || op.X1 != -6 || op.Y1 != 3 {
		t.Fatalf("after AppendDrawing = %+v, want center/middle (-6, 3)", op)
	}

	// Calling tracked() later sees the exact same align/baseline state.
	tr := d.tracked()
	if tr.st.align != TextAlignCenter || tr.st.baseline != BaselineMiddle {
		t.Fatalf("tracked state = (%v, %v), want (%v, %v)", tr.st.align, tr.st.baseline, TextAlignCenter, BaselineMiddle)
	}

	// Reset restores default align/baseline and clears saved stack.
	d.Save().SetTextAlign(TextAlignRight).SetTextBaseline(BaselineTop)
	d.Reset()
	d.FillText("ab", 0, 0, font)
	if op := d.Ops[len(d.Ops)-1]; op.TextAlign() != TextAlignStart || op.TextBaseline() != BaselineAlphabetic || op.X1 != 0 || op.Y1 != 0 {
		t.Fatalf("after Reset = %+v, want start/alphabetic (0, 0)", op)
	}
}

type testNode uint32

func (n testNode) AnimatedNodeID() uint32 { return uint32(n) }

func TestBoundArgumentsPlayWithTheirValues(t *testing.T) {
	a := NewAnimator(func(Event) {})
	a.Apply([]AnimationOp{{Kind: AnimCreateValue, Node: 1, Value: 30},
		{Kind: AnimCreateValue, Node: 2},
		{Kind: AnimCreateInterpolate, Node: 3, Input: 2,
			Interpolation: &Interpolation{Input: []float64{0, 1}, Colors: []Color{RGB(0xff0000), RGB(0x0000ff)}}}})
	d := &Drawing{}
	d.SetFillColor(RGB(0)).Bind(ArgColor, testNode(3)).BeginPath().Arc(50, 50, 10, 0, 6, false).Bind(ArgR, testNode(1)).Fill()
	a.BindCanvas(7, d.Slots)
	reported := 0
	a.ChangedCanvases(func(NodeID) { reported++ })
	ops := a.CanvasOps(7, d)
	if reported != 1 || ops[2].R() != 30 || ops[0].Color != RGB(0xff0000) {
		t.Fatalf("ops = %+v after %d reports", ops, reported)
	}
	if d.Ops[2].R() != 10 {
		t.Fatal("the recording changed")
	}
	a.Apply([]AnimationOp{{Kind: AnimSet, Node: 2, Value: 1}})
	a.ChangedCanvases(func(NodeID) { reported++ })
	if ops := a.CanvasOps(7, d); reported != 2 || ops[0].Color != RGB(0x0000ff) {
		t.Fatalf("color = %v after %d reports", ops[0].Color, reported)
	}
	a.ChangedCanvases(func(NodeID) { reported++ })
	if reported != 2 {
		t.Fatal("an unchanged canvas was reported")
	}
}

func TestLineDashesRepeatOddLists(t *testing.T) {
	d := &Drawing{}
	d.SetLineDash(4, 2, 1)
	if dash := *d.OpDash(&d.Ops[0]); len(dash) != 6 || dash[3] != 4 {
		t.Fatalf("dash = %v", dash)
	}
	if d.SetLineDash(1, -1); len(d.Ops) != 1 {
		t.Fatal("a negative length should drop the call")
	}
}

func TestCompositeOps(t *testing.T) {
	if CompositeMultiply.Name() != "multiply" || CompositeDestinationAtop.Name() != "destination-atop" {
		t.Fatal("wrong names")
	}
	if b, ok := CompositeLuminosity.Blend(); !ok || b != BlendLuminosity {
		t.Fatal("luminosity is a blend")
	}
	if !CompositeCopy.Unbounded() || CompositeSourceAtop.Unbounded() {
		t.Fatal("wrong bounds")
	}
}

func close(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestCutRestCutsTheLastLine(t *testing.T) {
	text := "one two three ￼ four five six ￼"
	at := AttributedText{Text: text, MaxLines: 2, Ellipsize: EllipsizeMiddle,
		Spans:       []TextSpan{{Start: 0, End: len(text), Style: TextStyle{Color: RGB(0x123456)}}},
		Attachments: []TextAttachment{{Offset: 16}, {Offset: len(text) - 3}}}
	start := len("one two three ")
	fits := func(c *AttributedText) bool { return utf8.RuneCountInString(c.Text) <= 9 }
	cut := at.CutRest(start, fits)
	// Four characters on each side of the ellipsis, as the middle keeps.
	want := "one two three \n￼ fo…ix ￼"
	if cut.Text != want {
		t.Fatalf("cut = %q, want %q", cut.Text, want)
	}
	if cut.MaxLines != 2 || cut.Ellipsize != EllipsizeClip || len(cut.Origin) != 2 || cut.Origin[1] != 1 {
		t.Fatalf("cut = %+v", cut)
	}
	if a := cut.Attachments[1]; cut.Text[a.Offset:a.Offset+3] != "￼" {
		t.Fatalf("the last attachment moved to %d", a.Offset)
	}
	if len(cut.Spans) != 2 || cut.Spans[1].End != len(cut.Text) {
		t.Fatalf("spans = %+v", cut.Spans)
	}
}

// hangingEngine lays texts out 6 points a character, without the white
// space ending their line, as engines do.
type hangingEngine struct{}

type hangingText struct{ text string }

func (hangingEngine) Prepare(t *AttributedText) PreparedText { return hangingText{t.Text} }

func (p hangingText) Measure(Points) Size {
	return Size{Width: Points(6 * len(strings.TrimRight(p.text, " \n"))), Height: 12}
}

func (p hangingText) Layout(Size) TextLayout { return p }
func (hangingText) Release()                 {}

func TestMeasuredTextCountsTrailingWhiteSpace(t *testing.T) {
	d := NewDrawing(hangingEngine{})
	font := Font{Size: 10}
	for text, want := range map[string]float32{"ab": 12, "ab ": 18, "  ": 12, "": 0, "ab\n": 12} {
		if w := d.MeasureText(text, font); w != want {
			t.Errorf("width of %q = %v, want %v", text, w, want)
		}
	}
	if m := d.TextMetrics("", font); m.LineHeight != 12 {
		t.Errorf("an empty text's line = %v, want the font's 12", m.LineHeight)
	}
}

// countingEngine counts the texts a drawing prepares.
type countingEngine struct{ prepares int }

func (e *countingEngine) Prepare(t *AttributedText) PreparedText {
	e.prepares++
	return hangingText{t.Text}
}

// TestMeasurementPreparesTextOnce holds a measurement to one preparation of
// the text it measures: the metrics and the width are both the first line's,
// so reading the width again would lay the text out a second time, which each
// backend pays for in full, and Windows in a DirectWrite layout.
func TestMeasurementPreparesTextOnce(t *testing.T) {
	e := &countingEngine{}
	d := NewDrawing(e)
	font := Font{Size: 10}

	if w := d.MeasureText("ab", font); w != 12 {
		t.Fatalf("width of %q = %v, want 12", "ab", w)
	}
	if e.prepares != 1 {
		t.Errorf("measuring one text prepared it %d times, want 1", e.prepares)
	}

	// A text ending in white space is measured with a mark after it, and the
	// mark itself only the first time: it is the same in every such text.
	e.prepares = 0
	if w := d.MeasureText("cd ", font); w != 18 {
		t.Fatalf("width of %q = %v, want 18", "cd ", w)
	}
	first := e.prepares
	e.prepares = 0
	if w := d.MeasureText("ef ", font); w != 18 {
		t.Fatalf("width of %q = %v, want 18", "ef ", w)
	}
	if e.prepares >= first {
		t.Errorf("a second text ending in white space prepared %d texts, the first %d: the mark is measured again",
			e.prepares, first)
	}
}

func TestTextRenderingIsSavedAndStampedOnTexts(t *testing.T) {
	texts := func(d *Drawing) string {
		var got string
		for i := range d.Ops {
			op := &d.Ops[i]
			if op.Kind == DrawFillText || op.Kind == DrawStrokeText {
				got += d.OpText(op) + string("-+"[op.TextRendering()])
			}
		}
		return got
	}
	d := NewDrawing(nil)
	d.FillText("a", 0, 0, Font{})
	d.Save().SetTextRendering(TextRenderingGeometricPrecision)
	d.FillText("b", 0, 0, Font{}).StrokeText("c", 0, 0, Font{}).FillTextBox("d", 0, 0, 100, Font{})
	d.Save().SetTextRendering(TextRenderingAuto).Restore()
	d.FillText("e", 0, 0, Font{})
	d.Restore().FillText("f", 0, 0, Font{})
	if got, want := texts(d), "a-b+c+d+e+f-"; got != want {
		t.Errorf("texts = %q, want %q", got, want)
	}
	d.Save().SetTextRendering(TextRenderingGeometricPrecision)
	d.Reset()
	d.FillText("g", 0, 0, Font{})
	if got := texts(d); got != "g-" {
		t.Errorf("after Reset, texts = %q, want g-", got)
	}
}

func TestDitherIsSavedAndStampedOnPaintingOps(t *testing.T) {
	marks := func(d *Drawing) string {
		var got string
		for i := range d.Ops {
			op := &d.Ops[i]
			if op.Kind.Paints() {
				got += string("-+"[btoi(op.Dither())])
			} else if op.Dither() {
				t.Errorf("op %d of kind %d does not paint and is dithered", i, op.Kind)
			}
		}
		return got
	}
	svg, err := ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8"/><circle cx="4" cy="4" r="2" fill="red"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img := ImageSource{URI: "a"}
	d := NewDrawing(nil)
	d.FillRect(0, 0, 1, 1)
	d.Save().SetDither(true)
	d.Rect(0, 0, 1, 1).Fill().StrokeRect(0, 0, 1, 1).FillText("a", 0, 0, Font{}).DrawImage(img, 0, 0)
	d.Save().SetDither(false).FillRect(0, 0, 1, 1).Restore()
	d.DrawSVG(svg, 0, 0)
	d.Restore().FillRect(0, 0, 1, 1).DrawSVG(svg, 0, 0)
	if got, want := marks(d), "-++++-++---"; got != want {
		t.Errorf("dithered ops = %q, want %q", got, want)
	}
	d.Save().SetDither(true)
	d.Reset()
	if got := marks(d.FillRect(0, 0, 1, 1)); got != "-" {
		t.Errorf("after Reset, dithered ops = %q, want -", got)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestTextMetricsZeroAlloc(t *testing.T) {
	e := &countingEngine{}
	d := NewDrawing(e)
	font := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	// Warm up both a normal HUD label and one with trailing whitespace.
	_ = d.TextMetrics("AMMO 30/90", font)
	_ = d.TextMetrics("HP ", font)
	before := e.prepares

	allocs := testing.AllocsPerRun(100, func() {
		_ = d.TextMetrics("AMMO 30/90", font)
		_ = d.TextMetrics("HP ", font)
	})
	if allocs != 0 {
		t.Fatalf("repeated TextMetrics allocated %.2f times per run, want 0", allocs)
	}
	if e.prepares != before {
		t.Fatalf("repeated TextMetrics prepared %d extra times, want 0", e.prepares-before)
	}

	// Reusing the drawing across frames (Reset) keeps the bounded metrics cache warm.
	allocs = testing.AllocsPerRun(100, func() {
		d.Reset()
		_ = d.TextMetrics("AMMO 30/90", font)
		_ = d.TextMetrics("HP ", font)
	})
	if allocs != 0 {
		t.Fatalf("TextMetrics across Reset allocated %.2f times per run, want 0", allocs)
	}
	if e.prepares != before {
		t.Fatalf("TextMetrics across Reset prepared %d extra times, want 0", e.prepares-before)
	}
}

func TestTextMetricsCacheIsBounded(t *testing.T) {
	e := &countingEngine{}
	var cache TextMetricsCache
	d := NewDrawingWithMetrics(e, &cache)
	font := Font{Size: 12}

	_ = d.TextMetrics("hot", font)
	for i := range textMetricsCacheLimit {
		_ = d.TextMetrics(strconv.Itoa(i), font)
	}
	// "hot" rotated into old; reading it promotes it back to now before the next rotation.
	before := e.prepares
	_ = d.TextMetrics("hot", font)
	if e.prepares != before {
		t.Fatalf("hot entry was not served from old generation")
	}
	for i := textMetricsCacheLimit; i < textMetricsCacheLimit*3; i++ {
		_ = d.TextMetrics(strconv.Itoa(i), font)
	}
	if n := len(cache.now) + len(cache.old); n > 2*textMetricsCacheLimit {
		t.Fatalf("cache grew to %d entries, limit is %d", n, 2*textMetricsCacheLimit)
	}

	// Reset invalidates cached metrics so a subsequent measurement queries the engine again.
	before = e.prepares
	cache.Reset()
	_ = d.TextMetrics("hot", font)
	if e.prepares == before {
		t.Fatal("cache.Reset did not invalidate cached metrics")
	}
}

func BenchmarkDrawingTextMetrics(b *testing.B) {
	font := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	b.Run("Cached", func(b *testing.B) {
		d := NewDrawing(hangingEngine{})
		_ = d.TextMetrics("AMMO 30/90", font)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			_ = d.TextMetrics("AMMO 30/90", font)
		}
	})
	b.Run("AfterReset", func(b *testing.B) {
		d := NewDrawing(hangingEngine{})
		_ = d.TextMetrics("AMMO 30/90", font)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			d.Reset()
			_ = d.TextMetrics("AMMO 30/90", font)
		}
	})
}

type testCanvasPalette struct {
	roles  map[uint8]Color
	custom map[string]Color
}

func (p *testCanvasPalette) LookupColorRole(role uint8, name string) Color {
	if p == nil {
		return 0
	}
	if role != 0 {
		return p.roles[role]
	}
	return p.custom[name]
}

func TestDrawingPaintedResolvesDeferredColors(t *testing.T) {
	light := testCanvasPalette{
		roles: map[uint8]Color{
			PaletteRoleText:    RGB(0x222222),
			PaletteRoleAccent:  RGB(0x007aff),
			PaletteRoleDanger:  RGB(0xcc2233),
			PaletteRoleSuccess: RGB(0x059669),
		},
		custom: map[string]Color{"inset": RGB(0xf1f1f1)},
	}
	dark := testCanvasPalette{
		roles: map[uint8]Color{
			PaletteRoleText:    RGB(0xeeeeee),
			PaletteRoleAccent:  RGB(0x0a84ff),
			PaletteRoleDanger:  RGB(0xff6467),
			PaletteRoleSuccess: RGB(0x79bea1),
		},
		custom: map[string]Color{"inset": RGB(0x282828)},
	}

	img := ImageSource{URI: "asset:tile.png"}
	grad := CanvasLinear(0, 0, 10, 10,
		GradientStop{Offset: 0, Color: ColorAccent},
		GradientStop{Offset: 1, Color: CurrentColor},
	)
	mixed := ColorAccent.Mix(CurrentColor, 0.5)
	d := NewDrawing(nil)
	d.SetFillColor(ColorAccent)
	d.SetStrokeColor(ThemeColor("inset"))
	d.SetShadow(ColorText.Faded(0.25), 1, 2, 3)
	d.SetFillGradient(grad)
	d.SetStrokeGradient(grad)
	d.DrawTintedImage(img, ColorDanger, 0, 0)
	d.DrawAtlas(img, []AtlasSprite{
		{Rect: Bounds{Size: Size{Width: 4, Height: 4}}, Transform: AtlasTransform{A: 1, D: 1}, Color: ColorSuccess},
		{Rect: Bounds{Size: Size{Width: 4, Height: 4}}, Transform: AtlasTransform{A: 1, D: 1}, Color: RGB(0x112233)},
	})
	d.DrawVertices(img, []CanvasVertex{
		{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}, Color: mixed},
		{Position: Point{X: 10, Y: 0}, TexCoord: Point{X: 10, Y: 0}},
		{Position: Point{X: 0, Y: 10}, TexCoord: Point{X: 0, Y: 10}, Color: CurrentColor.Faded(0.5)},
	})
	d.FillFromView(PaintColor(ColorAccent))

	if !DrawingHasDeferredColors(d) || !DrawingUsesPalette(d) || !DrawingUsesCurrentColor(d) {
		t.Fatalf("flags = (deferred=%v, pal=%v, current=%v), want all true", DrawingHasDeferredColors(d), DrawingUsesPalette(d), DrawingUsesCurrentColor(d))
	}

	check := func(name string, current Color, pal *testCanvasPalette) {
		t.Helper()
		out := PaintDrawing(d, &PaintStyle{}, current, pal)
		if out == d {
			t.Fatalf("%s: Painted returned original drawing", name)
		}
		if DrawingHasDeferredColors(out) || DrawingUsesPalette(out) || DrawingUsesCurrentColor(out) {
			t.Fatalf("%s: resolved drawing kept deferred flags", name)
		}
		if out.Ops[0].Color != pal.roles[PaletteRoleAccent] {
			t.Errorf("%s: fill = %#x, want %#x", name, out.Ops[0].Color, pal.roles[PaletteRoleAccent])
		}
		if out.Ops[1].Color != pal.custom["inset"] {
			t.Errorf("%s: stroke = %#x, want %#x", name, out.Ops[1].Color, pal.custom["inset"])
		}
		if want := pal.roles[PaletteRoleText].Faded(0.25); out.Ops[2].Color != want {
			t.Errorf("%s: shadow = %#x, want %#x", name, out.Ops[2].Color, want)
		}
		// SetFillGradient emits DrawFillColor then DrawFillGradient; SetStrokeGradient emits DrawStrokeColor then DrawStrokeGradient.
		if out.Ops[3].Color != pal.roles[PaletteRoleAccent] {
			t.Errorf("%s: fill grad fallback = %#x, want %#x", name, out.Ops[3].Color, pal.roles[PaletteRoleAccent])
		}
		fg := out.OpGradient(&out.Ops[4])
		if fg == grad || fg.Stops[0].Color != pal.roles[PaletteRoleAccent] || fg.Stops[1].Color != current {
			t.Errorf("%s: fill grad stops = %#x, %#x", name, fg.Stops[0].Color, fg.Stops[1].Color)
		}
		// Consecutive ops sharing grad reuse the same resolved *CanvasGradient.
		if out.OpGradient(&out.Ops[6]) != fg {
			t.Errorf("%s: shared gradient was not deduplicated across ops", name)
		}
		if out.Ops[7].Color != pal.roles[PaletteRoleDanger] {
			t.Errorf("%s: tinted image = %#x, want %#x", name, out.Ops[7].Color, pal.roles[PaletteRoleDanger])
		}
		if out.Sprites[0].Color != pal.roles[PaletteRoleSuccess] || out.Sprites[1].Color != RGB(0x112233) {
			t.Errorf("%s: sprites = %#x, %#x", name, out.Sprites[0].Color, out.Sprites[1].Color)
		}
		wantMixed := pal.roles[PaletteRoleAccent].Mix(current, 0.5)
		if out.Vertices[0].Color != wantMixed || out.Vertices[1].Color != 0 || out.Vertices[2].Color != current.Faded(0.5) {
			t.Errorf("%s: vertices = %#x, %#x, %#x", name, out.Vertices[0].Color, out.Vertices[1].Color, out.Vertices[2].Color)
		}
		if last := out.Ops[len(out.Ops)-1].Color; last != pal.roles[PaletteRoleAccent] {
			t.Errorf("%s: FillFromView deferred initial = %#x, want %#x", name, last, pal.roles[PaletteRoleAccent])
		}
	}

	check("light", RGB(0x111111), &light)
	check("dark", RGB(0xabcdef), &dark)
	// Original recording and user gradient stay untouched.
	if !d.Ops[0].Color.IsDeferred() || !grad.Stops[0].Color.IsDeferred() || !d.Sprites[0].Color.IsDeferred() || !d.Vertices[0].Color.IsDeferred() {
		t.Fatal("Painted mutated the original recording or gradient")
	}

	// Reset clears deferred flags.
	d.Reset()
	if DrawingHasDeferredColors(d) || DrawingUsesPalette(d) || DrawingUsesCurrentColor(d) {
		t.Fatal("Reset did not clear deferred color flags")
	}
	// Pure CurrentColor only sets DrawingUsesCurrentColor, not DrawingUsesPalette.
	d.SetFillColor(CurrentColor.Faded(0.5))
	if !DrawingUsesCurrentColor(d) || DrawingUsesPalette(d) || !DrawingHasDeferredColors(d) {
		t.Fatalf("CurrentColor-only flags = (current=%v, pal=%v)", DrawingUsesCurrentColor(d), DrawingUsesPalette(d))
	}
	// Pure palette role only sets DrawingUsesPalette, not DrawingUsesCurrentColor.
	d.Reset()
	d.SetFillColor(ColorAccent)
	if DrawingUsesCurrentColor(d) || !DrawingUsesPalette(d) || !DrawingHasDeferredColors(d) {
		t.Fatalf("palette-only flags = (current=%v, pal=%v)", DrawingUsesCurrentColor(d), DrawingUsesPalette(d))
	}
}

func TestDrawingPaintedLiteralZeroAlloc(t *testing.T) {
	img := ImageSource{URI: "asset:tile.png"}
	grad := CanvasLinear(0, 0, 10, 10,
		GradientStop{Offset: 0, Color: RGB(0xff0000)},
		GradientStop{Offset: 1, Color: RGB(0x0000ff)},
	)
	d := NewDrawing(nil)
	d.SetFillColor(RGB(0x123456)).SetStrokeColor(RGB(0x654321)).SetShadow(RGBA(0, 0.2), 1, 1, 2)
	d.SetFillGradient(grad).DrawTintedImage(img, RGB(0xffffff), 0, 0)
	d.DrawAtlas(img, []AtlasSprite{{Rect: Bounds{Size: Size{Width: 4, Height: 4}}, Transform: AtlasTransform{A: 1, D: 1}, Color: RGB(0x00ff00)}})
	d.DrawVertices(img, []CanvasVertex{
		{Position: Point{X: 0, Y: 0}, TexCoord: Point{X: 0, Y: 0}, Color: RGB(0xffffff)},
		{Position: Point{X: 4, Y: 0}, TexCoord: Point{X: 4, Y: 0}},
		{Position: Point{X: 0, Y: 4}, TexCoord: Point{X: 0, Y: 4}},
	})
	if DrawingHasDeferredColors(d) {
		t.Fatal("literal drawing reported DrawingHasDeferredColors == true")
	}
	paint := &PaintStyle{}
	pal := &testCanvasPalette{}
	if out := PaintDrawing(d, paint, RGB(0x333333), pal); out != d {
		t.Fatal("PaintDrawing cloned a literal-color drawing")
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if out := PaintDrawing(d, paint, RGB(0x333333), pal); out != d {
			t.Fatal("PaintDrawing cloned a literal-color drawing")
		}
	}); allocs != 0 {
		t.Fatalf("PaintDrawing on literal-color drawing allocated %.2f times per run, want 0", allocs)
	}
}

func TestDrawingPathFastPathSemantics(t *testing.T) {
	// Verify every pure path op preserves pathAside restoration, dither flags,
	// EvenOdd/CCW flags, and clears noBind.
	p := (&Path{}).Rect(100, 100, 10, 10)

	cases := []struct {
		name     string
		call     func(*Drawing)
		kind     DrawKind
		paints   bool
		evenOdd  bool
		ccw      bool
		restores bool
	}{
		{"BeginPath", func(d *Drawing) { d.BeginPath() }, DrawBeginPath, false, false, false, false},
		{"MoveTo", func(d *Drawing) { d.MoveTo(10, 20) }, DrawMoveTo, false, false, false, true},
		{"LineTo", func(d *Drawing) { d.LineTo(30, 40) }, DrawLineTo, false, false, false, true},
		{"QuadTo", func(d *Drawing) { d.QuadTo(10, 20, 30, 40) }, DrawQuadTo, false, false, false, true},
		{"CubicTo", func(d *Drawing) { d.CubicTo(1, 2, 3, 4, 5, 6) }, DrawCubicTo, false, false, false, true},
		{"ClosePath", func(d *Drawing) { d.ClosePath() }, DrawClosePath, false, false, false, true},
		{"Rect", func(d *Drawing) { d.Rect(1, 2, 3, 4) }, DrawRect, false, false, false, true},
		{"RoundRect", func(d *Drawing) { d.RoundRect(1, 2, 30, 40, 5) }, DrawRoundRect, false, false, false, true},
		{"Ellipse", func(d *Drawing) { d.Ellipse(10, 10, 5, 3) }, DrawEllipse, false, false, false, true},
		{"Arc", func(d *Drawing) { d.Arc(10, 10, 5, 0, 1.5, true) }, DrawArc, false, false, true, true},
		{"Fill", func(d *Drawing) { d.Fill() }, DrawFill, true, false, false, true},
		{"FillEvenOdd", func(d *Drawing) { d.FillEvenOdd() }, DrawFill, true, true, false, true},
		{"Stroke", func(d *Drawing) { d.Stroke() }, DrawStroke, true, false, false, true},
		{"Clip", func(d *Drawing) { d.Clip() }, DrawClip, false, false, false, true},
		{"ClipEvenOdd", func(d *Drawing) { d.ClipEvenOdd() }, DrawClip, false, true, false, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, dither := range []bool{false, true} {
				d := NewDrawing(nil)
				d.SetDither(dither)
				d.MoveTo(0, 0).LineTo(20, 0)
				// FillPath puts the current path aside without clearing it.
				d.FillPath(p, NonZero)
				if !d.pathAside {
					t.Fatalf("expected pathAside=true after FillPath")
				}
				// Trigger noBind via negative radius, then ensure the path op clears it.
				d.Arc(0, 0, -1, 0, 1, false)
				if !d.noBind {
					t.Fatalf("expected noBind=true after negative-radius Arc")
				}
				before := len(d.Ops)
				tc.call(d)
				if d.pathAside {
					t.Fatalf("dither=%v: pathAside remained true", dither)
				}
				if d.noBind {
					t.Fatalf("dither=%v: noBind remained true", dither)
				}
				if tc.restores && len(d.Ops) <= before+1 {
					t.Fatalf("dither=%v: expected restorePath ops before %s, got %d new ops", dither, tc.name, len(d.Ops)-before)
				}
				if !tc.restores && len(d.Ops) != before+1 {
					t.Fatalf("dither=%v: BeginPath should not restore pathAside, got %d new ops", dither, len(d.Ops)-before)
				}
				last := d.Ops[len(d.Ops)-1]
				if last.Kind != tc.kind {
					t.Fatalf("last op kind = %v, want %v", last.Kind, tc.kind)
				}
				wantDither := dither && tc.paints
				if last.Dither() != wantDither {
					t.Fatalf("dither=%v: last.Dither() = %v, want %v", dither, last.Dither(), wantDither)
				}
				if (tc.kind == DrawFill || tc.kind == DrawClip) && last.EvenOdd() != tc.evenOdd {
					t.Fatalf("last.EvenOdd() = %v, want %v", last.EvenOdd(), tc.evenOdd)
				}
				if tc.kind == DrawArc && last.CCW() != tc.ccw {
					t.Fatalf("last.CCW() = %v, want %v", last.CCW(), tc.ccw)
				}
			}
		})
	}
}
