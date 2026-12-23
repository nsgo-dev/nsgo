package richeditor

import (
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
