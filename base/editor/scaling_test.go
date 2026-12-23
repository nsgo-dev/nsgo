package editor

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestChangeMapperMatchesMapThroughAcrossRandomPlans(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	for seed := range 300 {
		var lines []string
		nLines := 1 + rng.IntN(20)
		for range nLines {
			var lb strings.Builder
			nChars := rng.IntN(16)
			for range nChars {
				switch rng.IntN(5) {
				case 0:
					lb.WriteString("中")
				case 1:
					lb.WriteString("😀")
				default:
					lb.WriteByte(byte('a' + rng.IntN(26)))
				}
			}
			lines = append(lines, lb.String())
		}
		doc := strings.Join(lines, "\n")
		buf := newBuffer(doc)

		// Collect valid rune positions in doc.
		var positions []pos
		for l, s := range lines {
			for i := range s {
				positions = append(positions, pos{l, i})
			}
			positions = append(positions, pos{l, len(s)})
		}

		// Build 5..25 edits including adjacent replacements and pure insertions.
		nEdits := 5 + rng.IntN(21)
		edits := make([]edit, 0, nEdits)
		for range nEdits {
			a := positions[rng.IntN(len(positions))]
			b := a
			if rng.IntN(3) != 0 {
				b = positions[rng.IntN(len(positions))]
				if b.less(a) {
					a, b = b, a
				}
			}
			var rep string
			switch rng.IntN(4) {
			case 0:
				rep = ""
			case 1:
				rep = "XY"
			case 2:
				rep = "line1\nline2"
			case 3:
				rep = "中文\n😀"
			}
			edits = append(edits, edit{from: a, to: b, text: rep})
		}

		changes := buf.apply(edits)
		cm := newChangeMapper(changes)

		for _, p := range positions {
			for _, before := range []bool{false, true} {
				want := mapThrough(changes, p, before)
				got := cm.mapPos(p, before)
				if got != want {
					t.Fatalf("seed %d: pos %v before=%v: got %v, want %v (changes=%v)", seed, p, before, got, want, changes)
				}
			}
		}
	}
}

func TestRowSpansRunsSlicesTokensLinearlyOnWrappedLongLine(t *testing.T) {
	buildEditor := func(tokenCount int) (*ed, int) {
		var b strings.Builder
		toks := make([]tok, 0, tokenCount)
		for i := range tokenCount {
			start := b.Len()
			b.WriteString("ident")
			toks = append(toks, tok{Start: start, End: b.Len(), Kind: syntax.Kind(1 + i%6)})
			b.WriteByte(' ')
		}
		text := b.String()
		var ref Ref
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
				Children: []core.Node{Editor{
					Ref:          &ref,
					DefaultValue: text,
					SoftWrap:     true,
					LineSpans: func(line int, s string) []StyledSpan {
						return []StyledSpan{
							{Start: 0, End: len(s), Class: "whole"},
							{Start: len(s) / 2, End: min(len(s)/2+20, len(s)), Class: "mid"},
						}
					},
				}},
			}
		})
		app.Settle()
		e := ref.e
		e.hl = newHighlighterWith(nil, nil, 1)
		e.hl.chunks[0].ensure()
		e.hl.chunks[0].tokens[0] = toks
		e.hl.chunks[0].fresh[0] = true
		midRow := e.st.disp.count() / 2
		return e, midRow
	}

	e1, mid1 := buildEditor(500)
	e2, mid2 := buildEditor(4000) // 8x tokens on the logical line

	spans1 := e1.rowSpans(mid1)
	spans2 := e2.rowSpans(mid2)
	if len(spans1) == 0 || len(spans2) == 0 {
		t.Fatalf("expected non-empty spans: len1=%d len2=%d", len(spans1), len(spans2))
	}

	allocs1 := testing.AllocsPerRun(20, func() { _ = e1.rowSpans(mid1) })
	allocs2 := testing.AllocsPerRun(20, func() { _ = e2.rowSpans(mid2) })
	// Because rowSpans slices toks to [d.start, d.end), a single middle row's
	// allocations stay bounded regardless of how many tokens are on the full line.
	if allocs2 > allocs1*2+8 {
		t.Fatalf("rowSpans(midRow) allocs grew with full-line tokens: 500=%v, 4000=%v", allocs1, allocs2)
	}
}

func TestMeasureChangedSkipsFullScanUnlessWidestLineShrinks(t *testing.T) {
	var b strings.Builder
	for i := range 2000 {
		if i == 1000 {
			b.WriteString(strings.Repeat("W", 120) + "\n")
		} else {
			fmt.Fprintf(&b, "line %04d short\n", i)
		}
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style:    core.Style{Width: core.Pt(600), Height: core.Pt(300)},
			Children: []core.Node{Editor{Ref: &ref, DefaultValue: b.String()}},
		}
	})
	app.Settle()
	e := ref.e
	if e.widest != 120 {
		t.Fatalf("initial widest = %d, want 120", e.widest)
	}
	before := e.fullMeasureCount

	// Editing a non-widest line must not trigger a full O(N) measure scan.
	ref.Edit([]Edit{{Range: Range{Start: Position{Line: 5, Column: 0}, End: Position{Line: 5, Column: 4}}, Text: "LINE"}})
	app.Settle()
	if e.fullMeasureCount != before {
		t.Fatalf("non-widest edit triggered full measure scan: %d -> %d", before, e.fullMeasureCount)
	}
	if e.widest != 120 {
		t.Fatalf("widest changed unexpectedly: %d", e.widest)
	}

	// Growing the widest line updates widest without a full scan.
	ref.Edit([]Edit{{Range: Range{Start: Position{Line: 1000, Column: 120}, End: Position{Line: 1000, Column: 120}}, Text: "EXTRA"}})
	app.Settle()
	if e.fullMeasureCount != before {
		t.Fatalf("widening widest line triggered full measure scan: %d -> %d", before, e.fullMeasureCount)
	}
	if e.widest != 125 {
		t.Fatalf("widest = %d, want 125", e.widest)
	}

	// Shrinking the widest line triggers a rescan and finds the new maximum.
	ref.Edit([]Edit{{Range: Range{Start: Position{Line: 1000, Column: 0}, End: Position{Line: 1000, Column: 125}}, Text: "short"}})
	app.Settle()
	if e.fullMeasureCount != before+1 {
		t.Fatalf("shrinking widest line should rescan once: %d -> %d", before, e.fullMeasureCount)
	}
	if e.widest >= 120 {
		t.Fatalf("widest = %d, expected < 120 after shrinking widest line", e.widest)
	}
}

func TestLocalIndentFoldMatchesFullScanAndAvoidsFullComputation(t *testing.T) {
	sample := strings.Join([]string{
		"func a() {",
		"    if x {",
		"        y()",
		"",
		"        z()",
		"    }",
		"",
		"    w()",
		"}",
		"",
		"func b() {",
		"    p()",
		"}",
	}, "\n")
	r := newRope(sample)
	full := indentFolds(r, 4)

	for line := range r.lines() {
		var want *foldRange
		for i, f := range full {
			if f.start == line {
				want = &full[i]
				break
			}
			if f.start < line && line <= f.end && (want == nil || f.start > want.start) {
				want = &full[i]
			}
		}
		got, ok := indentFoldFor(r, 4, line)
		if (want != nil) != ok || (ok && got != *want) {
			t.Fatalf("line %d: indentFoldFor = (%v, %v), want %v", line, got, ok, want)
		}
	}

	// Folding a single block in a large file must not compute full-file candidates.
	var big strings.Builder
	for i := range 500 {
		fmt.Fprintf(&big, "func f%d() {\n    body()\n}\n", i)
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style:    core.Style{Width: core.Pt(600), Height: core.Pt(300)},
			Children: []core.Node{Editor{Ref: &ref, DefaultValue: big.String()}},
		}
	})
	app.Settle()
	ref.e.fold(300, true)
	app.Settle()
	if ref.e.st.candOK {
		t.Fatal("single-line fold populated full-file fold candidates")
	}
	if !slices.Contains(ref.e.st.folded, foldRange{300, 301}) {
		t.Fatalf("expected fold {300, 301}, got %v", ref.e.st.folded)
	}
}
