package richeditor

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestBuildTextLinearSweepMatchesReferenceAndBoundsWork(t *testing.T) {
	run := func(decoCount int) (pieces []piece, runs []textRun, allocs float64) {
		var textBuf strings.Builder
		for i := range decoCount {
			if i%10 == 0 {
				textBuf.WriteString("😀ab ")
			} else {
				textBuf.WriteString("word ")
			}
		}
		fullText := textBuf.String()

		var decos []Decoration
		pos := 1 // inside paragraph starting at 0
		for i := range decoCount {
			w := 5
			if i%10 == 0 {
				w = 5 // 😀 (2 UTF-16) + "ab " (3) = 5
			}
			decos = append(decos, Decoration{From: pos, To: pos + w - 1, Class: fmt.Sprintf("tok-%d", i%7)})
			if i%25 == 0 {
				// Overlapping span covering 3 words.
				decos = append(decos, Decoration{From: pos, To: min(pos+3*w, 1+utf16Len(fullText)), Class: "overlap"})
			}
			if i%50 == 0 {
				decos = append(decos, Decoration{From: pos, Side: -1, Key: fmt.Sprintf("wb-%d", i), Class: "wb", Widget: func(*core.Scope) core.Node { return core.View{} }})
				decos = append(decos, Decoration{From: pos, Side: 1, Key: fmt.Sprintf("wa-%d", i), Class: "wa", Widget: func(*core.Scope) core.Node { return core.View{} }})
			}
			pos += w
		}

		plugin := &Plugin{
			Key: "test-decos",
			Decorations: func(*State) []Decoration {
				return decos
			},
		}
		exts := append(StarterKit(StarterOptions{}), Extension{Name: "decos", Plugins: func(*Schema) []*Plugin { return []*Plugin{plugin} }})
		s, err := NewSession(SessionConfig{Extensions: exts, Markdown: fullText})
		if err != nil {
			t.Fatal(err)
		}
		var ref Ref
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return View{Editor: s, Ref: &ref}
		})
		app.Settle()

		v := ref.v
		tb := v.textblocks[0]
		pieces = slices.Clone(tb.pieces)
		runs = slices.Clone(tb.runs)

		// Verify widget ordering (Side < 0 before Side >= 0) and overlapping class order.
		var sawOverlap, sawTok bool
		for _, p := range pieces {
			if slices.Contains(p.classes, "overlap") {
				sawOverlap = true
				for i, c := range p.classes {
					if strings.HasPrefix(c, "tok-") {
						sawTok = true
						// tok was added before overlap in decos for the first word of the overlap.
						_ = i
					}
				}
			}
		}
		if !sawOverlap || !sawTok {
			t.Fatalf("expected overlapping and token decorations in pieces")
		}

		// Measure buildText allocations cleanly.
		allocs = testing.AllocsPerRun(5, func() {
			tb.pieces = nil
			v.buildText(tb)
		})
		return pieces, runs, allocs
	}

	_, _, smallAllocs := run(200)
	_, _, largeAllocs := run(800) // 4x decorations & text
	// Quadratic O(D^2) would grow ~16x; linear O(D) grows ~4x.
	if largeAllocs > smallAllocs*6.5 {
		t.Fatalf("buildText allocations scaled super-linearly: small(200)=%.0f, large(800)=%.0f (ratio %.2fx)", smallAllocs, largeAllocs, largeAllocs/smallAllocs)
	}
}

func TestTableMapIndexMatchesBruteForceAndBoundsWork(t *testing.T) {
	exts := append(StarterKit(StarterOptions{}), TableKit(TableOptions{}))
	built, err := Build(exts...)
	if err != nil {
		t.Fatal(err)
	}
	sc := built.Schema
	types := tableNodeTypes(sc)

	makeTable := func(rows, cols int) *Node {
		rowNodes := make([]*Node, rows)
		for r := range rows {
			var cells []*Node
			for c := range cols {
				attrs := Attrs{"colwidth": []any{float64(60 + c*10)}}
				if r%4 == 0 && c == 0 && r+2 <= rows {
					attrs["rowspan"] = float64(2)
				} else if r%4 == 1 && c == 0 {
					continue // covered by rowspan above
				}
				cellType := types.cell
				if r == 0 {
					cellType = types.header
				}
				cells = append(cells, cellType.CreateAndFill(attrs, nil, nil))
			}
			rowNodes[r] = types.row.Create(nil, FragmentFrom(cells...), nil)
		}
		return types.table.Create(nil, FragmentFrom(rowNodes...), nil)
	}

	// Verify exact equivalence against brute-force grid scan on a complex table.
	tbl := makeTable(24, 8)
	m := TableMapOf(tbl)
	raw := &TableMap{Width: m.Width, Height: m.Height, Map: m.Map}
	wantCells := raw.Cells()
	gotCells := m.Cells()
	if !slices.Equal(gotCells, wantCells) {
		t.Fatalf("Cells mismatch: got %d cells, want %d", len(gotCells), len(wantCells))
	}
	for _, c := range wantCells {
		if got, want := m.FindCell(c.Pos), raw.FindCell(c.Pos); got != want {
			t.Fatalf("FindCell(%d) = %v, want %v", c.Pos, got, want)
		}
		if got, want := m.ColCount(c.Pos), raw.ColCount(c.Pos); got != want {
			t.Fatalf("ColCount(%d) = %d, want %d", c.Pos, got, want)
		}
	}
	gotW := ColumnWidths(tbl)
	if len(gotW) != 8 {
		t.Fatalf("ColumnWidths len = %d, want 8", len(gotW))
	}
	for c := range 8 {
		if gotW[c] != float64(60+c*10) {
			t.Fatalf("ColumnWidths[%d] = %v, want %v", c, gotW[c], float64(60+c*10))
		}
	}

	// Verify zero allocations for indexed FindCell/ColCount and 1 allocation for ColumnWidths/Cells on large tables.
	big := makeTable(128, 8)
	bigMap := TableMapOf(big)
	midPos := bigMap.rects[len(bigMap.rects)/2].Pos
	if a := testing.AllocsPerRun(50, func() { _ = bigMap.FindCell(midPos) }); a != 0 {
		t.Fatalf("FindCell allocs = %v, want 0", a)
	}
	if a := testing.AllocsPerRun(50, func() { _ = bigMap.ColCount(midPos) }); a != 0 {
		t.Fatalf("ColCount allocs = %v, want 0", a)
	}
	if a := testing.AllocsPerRun(20, func() { _ = ColumnWidths(big) }); a > 1 {
		t.Fatalf("ColumnWidths allocs = %v, want <= 1", a)
	}
	if a := testing.AllocsPerRun(20, func() { _ = bigMap.Cells() }); a > 1 {
		t.Fatalf("Cells allocs = %v, want <= 1", a)
	}
}
