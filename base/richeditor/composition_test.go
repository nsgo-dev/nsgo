package richeditor

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCompositionPieces(t *testing.T) {
	t.Run("empty clauses fallback", func(t *testing.T) {
		got := compositionPieces("zhongwen", nil)
		if len(got) != 1 || got[0].text != "zhongwen" || !got[0].composition || got[0].hasClause {
			t.Fatalf("fallback pieces = %+v", got)
		}
	})

	t.Run("multi-clause split with gaps and UTF-16 surrogate pairs", func(t *testing.T) {
		// "😀ab中文" has UTF-16 length 2 + 1 + 1 + 1 + 1 = 6.
		clauses := []core.CompositionClause{
			{Range: core.TextRange{Start: 2, End: 4}, Underline: core.CompositionUnderlineSolid, Thick: true},
			{Range: core.TextRange{Start: 5, End: 6}, Underline: core.CompositionUnderlineDotted},
		}
		got := compositionPieces("😀ab中文", clauses)
		if len(got) != 4 {
			t.Fatalf("got %d pieces, want 4: %+v", len(got), got)
		}
		if got[0].text != "😀" || got[0].hasClause {
			t.Fatalf("piece 0 = %+v, want unstyled emoji gap", got[0])
		}
		if got[1].text != "ab" || !got[1].hasClause || !got[1].clause.Thick {
			t.Fatalf("piece 1 = %+v, want thick clause on 'ab'", got[1])
		}
		if got[2].text != "中" || got[2].hasClause {
			t.Fatalf("piece 2 = %+v, want unstyled gap '中'", got[2])
		}
		if got[3].text != "文" || !got[3].hasClause || got[3].clause.Underline != core.CompositionUnderlineDotted {
			t.Fatalf("piece 3 = %+v, want dotted clause on '文'", got[3])
		}
	})

	t.Run("out-of-range clauses fall back to full composition", func(t *testing.T) {
		got := compositionPieces("ni", []core.CompositionClause{
			{Range: core.TextRange{Start: 5, End: 9}, Thick: true},
		})
		if len(got) != 1 || got[0].text != "ni" || got[0].hasClause {
			t.Fatalf("out-of-range fallback = %+v", got)
		}
	})
}

func TestCompositionInnerCaretAndClauses(t *testing.T) {
	s, err := NewSession(SessionConfig{
		Extensions: StarterKit(StarterOptions{}),
		Markdown:   "ab",
	})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Editor:    s,
			Ref:       &ref,
			Label:     "Editor",
			AutoFocus: true,
			Styles: Styles{
				Composition: core.Style{TextDecoration: core.TextDecorationUnderline},
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	}, nsgotest.Size(400, 200))
	app.Settle()

	// Place caret at end of "ab" (pos 3).
	app.Post(func() {
		st := s.State()
		s.Dispatch(st.Tr().SetSelection(TextSelectionAt(st.Doc, 3, 3)))
	})
	app.Settle()

	clauses := []core.CompositionClause{
		{Range: core.TextRange{Start: 0, End: 5}, Underline: core.CompositionUnderlineSolid, Thick: true, LineColor: core.RGB(0x0066cc)},
		{Range: core.TextRange{Start: 5, End: 8}, Underline: core.CompositionUnderlineSolid},
	}

	// 1. Start composition with caret at end (8) and two distinct clauses.
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{Start: 8, End: 8}, true, clauses)
	})
	app.Settle()

	b := ref.v.textblockAt(3)
	if b == nil {
		t.Fatal("missing textblock at pos 3")
	}
	spans := ref.v.spans(b)
	// Expect 3 spans: "ab", "zhong" (thick 2pt), "wen" (thin 1pt).
	if len(spans) != 3 {
		t.Fatalf("got %d spans, want 3: %+v", len(spans), spans)
	}
	if spans[1].Content != "zhong" || spans[1].Style.TextDecoration != core.TextDecorationUnderline ||
		spans[1].Style.TextDecorationThickness != core.Pt(2) || spans[1].Style.TextDecorationColor != core.RGB(0x0066cc) {
		t.Fatalf("active clause span = %+v", spans[1])
	}
	if spans[2].Content != "wen" || spans[2].Style.TextDecoration != core.TextDecorationUnderline ||
		spans[2].Style.TextDecorationThickness != core.Pt(1) {
		t.Fatalf("inactive clause span = %+v", spans[2])
	}

	caretEnd := app.Find("id:rich-editor-caret").Bounds()
	sinkEnd := app.Find("role:textbox").Bounds()

	// 2. Move in-composition caret left to offset 5 (simulating Left x3).
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{Start: 5, End: 5}, true, clauses)
	})
	app.Settle()

	caretMid := app.Find("id:rich-editor-caret").Bounds()
	sinkMid := app.Find("role:textbox").Bounds()
	if !(caretMid.Origin.X < caretEnd.Origin.X) {
		t.Fatalf("caret at offset 5 (X=%v) did not move left of end (X=%v)", caretMid.Origin.X, caretEnd.Origin.X)
	}
	if sinkMid.Origin.X < caretMid.Origin.X-2 || sinkMid.Origin.X > caretMid.Origin.X+2 {
		t.Fatalf("sink X=%v did not follow caret X=%v", sinkMid.Origin.X, caretMid.Origin.X)
	}

	// 3. Move in-composition caret to offset 0 (start of marked text, distinct from unset).
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{Start: 0, End: 0}, true, clauses)
	})
	app.Settle()

	caretStart := app.Find("id:rich-editor-caret").Bounds()
	if !(caretStart.Origin.X < caretMid.Origin.X) {
		t.Fatalf("caret at offset 0 (X=%v) did not move left of offset 5 (X=%v)", caretStart.Origin.X, caretMid.Origin.X)
	}

	// 4. When HasSelection is false, caret defaults back to the end of the composition.
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{}, false, clauses)
	})
	app.Settle()

	caretUnset := app.Find("id:rich-editor-caret").Bounds()
	if caretUnset.Origin.X != caretEnd.Origin.X {
		t.Fatalf("unset inner selection caret X=%v, want end X=%v (sinkEnd=%v)", caretUnset.Origin.X, caretEnd.Origin.X, sinkEnd.Origin.X)
	}

	// 5. Updating only clauses (same text) rebuilds spans with new underline styles.
	revBefore := b.textRev.GetUntracked()
	switched := []core.CompositionClause{
		{Range: core.TextRange{Start: 0, End: 5}, Underline: core.CompositionUnderlineDotted},
		{Range: core.TextRange{Start: 5, End: 8}, Underline: core.CompositionUnderlineNone, Background: core.RGBA(0x0066cc, 0.2)},
	}
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{Start: 5, End: 5}, true, switched)
	})
	app.Settle()
	if b.textRev.GetUntracked() <= revBefore {
		t.Fatal("clause-only update did not rebuild textblock spans")
	}
	spans = ref.v.spans(b)
	if len(spans) != 3 {
		t.Fatalf("switched spans count = %d, want 3", len(spans))
	}
	if spans[1].Style.TextDecorationStyle != core.DecorationDotted || spans[1].Style.TextDecorationThickness != core.Pt(1) {
		t.Fatalf("dotted clause span = %+v", spans[1])
	}
	if spans[2].Style.TextDecoration != core.TextDecorationNone || spans[2].Style.Background != core.RGBA(0x0066cc, 0.2) {
		t.Fatalf("none-underline clause span = %+v", spans[2])
	}

	// 6. Reconcile detects clause-only updates even when composition text is unchanged.
	app.Post(func() {
		ref.v.compClauses = clauses
		ref.v.sync(s.State())
	})
	app.Settle()
	spans = ref.v.spans(b)
	if len(spans) != 3 || spans[1].Style.TextDecorationThickness != core.Pt(2) || spans[2].Style.TextDecorationThickness != core.Pt(1) {
		t.Fatalf("spans after reconcile clause update = %+v", spans)
	}

	// 7. endCompositionForApp clears inner selection and clauses cleanly.
	app.Post(func() {
		ref.v.endCompositionForApp()
	})
	app.Settle()
	if ref.v.compHasSel || len(ref.v.compClauses) != 0 {
		t.Fatalf("after endCompositionForApp: hasSel=%v clauses=%+v", ref.v.compHasSel, ref.v.compClauses)
	}

	// 8. Ending composition via setComposition clears state and restores plain spans.
	app.Post(func() {
		ref.v.setComposition("zhongwen", core.TextRange{Start: 4, End: 4}, true, clauses)
		ref.v.setComposition("", core.TextRange{}, false, nil)
	})
	app.Settle()
	if ref.v.compHasSel || len(ref.v.compClauses) != 0 {
		t.Fatalf("after ending composition: hasSel=%v clauses=%+v", ref.v.compHasSel, ref.v.compClauses)
	}
	spans = ref.v.spans(b)
	if len(spans) != 1 || spans[0].Content != "ab" {
		t.Fatalf("spans after composition end = %+v", spans)
	}
}

// composedEditor is an editor of n one-line paragraphs, 20 points a line, and
// what composes at its caret.
func composedEditor(t *testing.T, n int, style func() core.Style) (*Session, *Ref, View) {
	t.Helper()
	s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: strings.Repeat("Row\n\n", n)})
	if err != nil {
		t.Fatal(err)
	}
	ref := new(Ref)
	return s, ref, View{Editor: s, Ref: ref, TestID: "rich", AutoFocus: true, StyleFunc: style,
		Styles: Styles{Nodes: map[string]core.Style{"paragraph": {FontSize: 14, LineHeight: 20}}}}
}

// TestComposingKeepsTheInnerCaretInView composes several lines of text and
// moves the input method's own caret in it, as its arrow keys do.
func TestComposingKeepsTheInnerCaretInView(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("zhongwen ", 60))
	for _, c := range []struct {
		name, box string
		style     core.Style
		node      func(core.Node) core.Node
	}{
		{"capped", "id:rich", core.Style{Width: core.Pt(300), MaxHeight: core.Pt(60)}, func(n core.Node) core.Node { return n }},
		{"in a page", "id:page", core.Style{}, func(n core.Node) core.Node {
			pad := core.View{Style: core.Style{Height: core.Pt(60)}}
			return core.Scroll{TestID: "page", Style: core.Style{Width: core.Pt(300), Height: core.Pt(120)}, Children: []core.Node{pad, n, pad}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, ref, view := composedEditor(t, 2, func() core.Style { return c.style })
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{c.node(view)}}
			}, nsgotest.Size(400, 400))
			app.Settle()
			app.Post(func() {
				end := s.State().Doc.Content.Size - 1
				s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, end, end)).ScrollIntoView())
			})
			app.Settle()
			compose := func(text string, at int, clauses ...core.CompositionClause) {
				app.Post(func() { ref.v.setComposition(text, core.TextRange{Start: at, End: at}, true, clauses) })
				app.Settle()
			}
			inView := func(when string) core.Bounds {
				t.Helper()
				box, caret := app.FindMounted(c.box).Bounds(), app.FindMounted("id:rich-editor-caret").Bounds()
				if caret.Origin.Y < box.Origin.Y || caret.Origin.Y+caret.Size.Height > box.Origin.Y+box.Size.Height {
					t.Fatalf("%s: the caret %v is outside %v", when, caret, box)
				}
				if sink := app.FindMounted("role:textbox").Bounds(); math.Abs(float64(sink.Origin.Y-caret.Origin.Y)) > 1 || math.Abs(float64(sink.Origin.X-caret.Origin.X)) > 1 {
					t.Fatalf("%s: the sink is at %v, the caret at %v", when, sink.Origin, caret.Origin)
				}
				return caret
			}
			before := app.FindMounted("id:rich-editor-content").Bounds().Size.Height
			compose(long, len(long))
			inView("at the composition's end")
			tall := app.FindMounted("id:rich-editor-content").Bounds().Size.Height
			if tall < before+120 {
				t.Fatalf("the composition's lines took the content from %v to %v", before, tall)
			}
			if h := app.FindMounted("id:rich").Bounds().Size.Height; c.style.MaxHeight == (core.Length{}) && h != tall {
				t.Fatalf("the editor is %v tall, its content %v", h, tall)
			}
			compose(long, 0)
			inView("at the composition's start")
			compose(long, len(long)/2)
			inView("in the composition's middle")

			// The user looks elsewhere: only a caret that moves comes back.
			scroll := "id:rich-editor-scroll"
			if c.box == "id:page" {
				scroll = "id:page"
			}
			app.ScrollTo(scroll, core.Point{})
			app.Settle()
			compose(long, len(long)/2, core.CompositionClause{Range: core.TextRange{End: len(long)}, Thick: true})
			if at := app.FindMounted(scroll).Offset.Y; at != 0 {
				t.Fatalf("restyled clauses scrolled to %v", at)
			}
			compose(long, len(long)/2+1)
			inView("moved after a scroll")

			compose("", 0)
			inView("cancelled")
			if h := app.FindMounted("id:rich-editor-content").Bounds().Size.Height; h != before {
				t.Fatalf("cancelled, the content is %v tall, want %v", h, before)
			}
		})
	}
}

func TestShorterBoxKeepsTheInnerCaretInView(t *testing.T) {
	var height *core.Signal[core.Points]
	s, ref, view := composedEditor(t, 1, func() core.Style { return core.Style{Width: core.Pt(300), Height: core.Pt(height.Get())} })
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		height = core.NewSignal(cx, core.Points(400))
		return view
	}, nsgotest.Size(400, 400))
	app.Settle()
	long := strings.TrimSpace(strings.Repeat("zhongwen ", 60))
	at := len(long) / 2
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 1, 1)))
		ref.v.setComposition(long, core.TextRange{Start: at, End: at}, true, nil)
	})
	app.Settle()
	caret := app.FindMounted("id:rich-editor-caret").Bounds()
	if caret.Origin.Y < 80 {
		t.Fatalf("the inner caret %v is not low enough to be covered", caret)
	}
	app.Post(func() { height.Set(60) })
	app.Settle()
	caret = app.FindMounted("id:rich-editor-caret").Bounds()
	if caret.Origin.Y < 0 || caret.Origin.Y+caret.Size.Height > 60 {
		t.Fatalf("the inner caret %v is outside the shorter box", caret)
	}
}
