package textview_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewStreamsTableRowsAndCellsInPlace(t *testing.T) {
	const initial = "Intro\n\n| Name | Role | Notes |\n| :--- | :---: | ---: |\n| Alpha | Lead | First row |\n| Beta | Dev | Growing"
	var md *core.Signal[string]
	var selection core.TextSelection
	var actionRows int
	var traceBuf bytes.Buffer
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			StreamingCaret:  core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
			RenderTableActions: func(_ *core.Scope, tbl textview.Table) core.Node {
				actionRows = len(tbl.Rows)
				return core.Text{TestID: "tbl-action", Content: fmt.Sprintf("rows:%d", len(tbl.Rows))}
			},
		}
	}, nsgotest.Offscreen(), nsgotest.Trace(&traceBuf))

	headCell := app.Find("text:Name")
	row1Cell := app.Find("text:Alpha")
	row1Note := app.Find("text:First row")
	row2Name := app.Find("text:Beta")
	row2Note := app.Find("text:/^Growing/")
	grid := row1Cell.Parent

	assertKept := func(label string, want *nsgotest.View, selector string) {
		t.Helper()
		got := app.Find(selector)
		if got != want || got.ID != want.ID {
			t.Fatalf("%s remounted: %p(id=%d) -> %p(id=%d)", label, want, want.ID, got, got.ID)
		}
	}
	assertCaretIn := func(cell *nsgotest.View) {
		t.Helper()
		carets := app.Query("id:caret")
		if len(carets) != 1 || carets[0].Parent.Parent != cell {
			t.Fatalf("want one caret in %q, got %d carets\n%s", cell.Text, len(carets), app.Dump())
		}
	}
	assertCaretIn(row2Note)
	if actionRows != 2 {
		t.Fatalf("initial action rows = %d, want 2", actionRows)
	}

	// Continue text in the active cell: no views created or removed, prior rows stay mounted.
	traceBuf.Reset()
	continued := initial + " text"
	app.Post(func() { md.Set(continued) })
	app.Settle()

	assertKept("head", headCell, "text:Name")
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row1 note", row1Note, "text:First row")
	assertKept("row2 name", row2Name, "text:Beta")
	assertKept("row2 note", row2Note, "text:/^Growing text/")
	if row1Cell.Parent != grid {
		t.Fatal("table grid remounted during cell continuation")
	}
	assertCaretIn(row2Note)

	// Append a new row: existing rows stay mounted, caret moves to the new last cell, actions update.
	appended := continued + " |\n| Gamma | QA | Third row"
	app.Post(func() { md.Set(appended) })
	app.Settle()

	assertKept("head", headCell, "text:Name")
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row1 note", row1Note, "text:First row")
	assertKept("row2 name", row2Name, "text:Beta")
	assertKept("row2 note", row2Note, "text:Growing text")
	row3Note := app.Find("text:/^Third row/")
	assertCaretIn(row3Note)
	if actionRows != 3 {
		t.Fatalf("updated action rows = %d, want 3", actionRows)
	}
	app.Find("text:rows:3")

	// Multi-cell text selection still serializes as a Markdown/HTML table with alignments.
	app.SelectTextRange("id:report", "text:Name", 0, "text:/^Third row/", len("Third row"))
	if !strings.Contains(selection.Markdown, "| Name | Role | Notes |") || !strings.Contains(selection.Markdown, "| Gamma | QA | Third row |") {
		t.Errorf("selection lost table structure: %q", selection.Markdown)
	}
	if !strings.Contains(selection.HTML, "<table>") || !strings.Contains(selection.HTML, "text-align:right") {
		t.Errorf("selection lost table HTML/alignment: %q", selection.HTML)
	}

	// Stream a paragraph after the table: table cells stay mounted and caret moves out.
	after := appended + " |\n\nAfter table"
	app.Post(func() { md.Set(after) })
	app.Settle()
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row3 note", row3Note, "text:Third row")
	assertCaretIn(app.Find("text:/^After table/"))

	// Shrink table back to 2 rows: removed row unmounts while remaining rows stay mounted.
	app.Post(func() { md.Set(continued) })
	app.Settle()
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row2 note", row2Note, "text:/^Growing text/")
	if app.Exists("text:Gamma") {
		t.Fatal("removed table row stayed mounted")
	}
	assertCaretIn(row2Note)
}

func TestTextViewTableStreamingTraceAndFade(t *testing.T) {
	// 7x10 table matching a large streaming report workload.
	var sb strings.Builder
	sb.WriteString("| C1 | C2 | C3 | C4 | C5 | C6 | C7 |\n")
	sb.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for r := 1; r <= 8; r++ {
		fmt.Fprintf(&sb, "| Row%d | Long cell content for column two %d | Medium col three %d | Detailed notes in column four %d | Score %d | Extra info six %d | Summary text for seventh column row %d |\n",
			r, r, r, r, r*10, r, r)
	}
	row9Base := "| Row9 | Long cell content for column two 9 | Medium col three 9 | Detailed notes in column four 9 | Score 90 | Extra info six 9 | Summary text for seventh column"
	initial := sb.String() + row9Base

	var traceBuf bytes.Buffer
	var md *core.Signal[string]
	clock := core.NewManualClock(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			MarkdownFunc: md.Get,
			Options:      textview.Options{Streaming: true},
			FadeIn:       200 * time.Millisecond,
		}
	}, nsgotest.Offscreen(), nsgotest.Clock(clock), nsgotest.Trace(&traceBuf))

	app.Advance(25 * time.Millisecond)
	row1 := app.Find("text:Row1")
	traceBuf.Reset()

	app.Post(func() { md.Set(initial + " tail") })
	app.Settle()

	if got := app.Find("text:Row1"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 remounted on row9 +4ch: %d -> %d", row1.ID, got.ID)
	}
	var creates, removes int
	for ln := range strings.SplitSeq(traceBuf.String(), "\n") {
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "create":
			creates++
		case "remove":
			removes++
		}
	}
	if creates != 0 || removes != 0 {
		t.Fatalf("streaming cell continuation recreated views: create=%d remove=%d\n%s", creates, removes, traceBuf.String())
	}
	// Advance fade frames to completion without remounting.
	for range 20 {
		app.Advance(25 * time.Millisecond)
	}
	if got := app.Find("text:Row1"); got != row1 {
		t.Fatal("fade frame remounted row1")
	}
}

func TestTextViewStreamsTableUpdatesColumnTracksOnFontSizeChange(t *testing.T) {
	const initial = "| ColOneHeader20Chars! | ColTwoHeader20Chars! |\n| --- | --- |\n| AlphaValueTwentyChar | BetaValueTwentyChars |"
	var md *core.Signal[string]
	var fontSize *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		fontSize = core.NewSignal(cx, core.Points(10))
		return core.View{
			Style: core.Style{Width: core.Pt(120)},
			Children: []core.Node{
				textview.TextView{
					MarkdownFunc: md.Get,
					Options:      textview.Options{Streaming: true},
					StyleOf: func(p textview.Part) core.Style {
						if p == textview.PartTableCell {
							return core.Style{FontSize: fontSize.Get()}
						}
						return core.Style{}
					},
				},
			},
		}
	}, nsgotest.Offscreen())

	head1 := app.Find("text:ColOneHeader20Chars!")
	row1 := app.Find("text:AlphaValueTwentyChar")
	grid := row1.Parent
	if got := grid.Frame.Size.Width; got != 200 {
		t.Fatalf("initial grid width at 10pt = %v, want 200", got)
	}

	// Grow PartTableCell font size from 10pt to 20pt and stream a short row:
	// column track floors must recompute (200pt -> 400pt) while mounted views stay in place.
	app.Post(func() {
		fontSize.Set(20)
		md.Set(initial + "\n| x | y |")
	})
	app.Settle()

	if got := app.Find("text:ColOneHeader20Chars!"); got != head1 || got.ID != head1.ID {
		t.Fatalf("header cell remounted on font size change: %d -> %d", head1.ID, got.ID)
	}
	if got := app.Find("text:AlphaValueTwentyChar"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 cell remounted on font size change: %d -> %d", row1.ID, got.ID)
	}
	if row1.Parent != grid {
		t.Fatal("table grid remounted on font size change")
	}
	if got := grid.Frame.Size.Width; got != 400 {
		t.Fatalf("updated grid width at 20pt = %v, want 400", got)
	}

	// Resetting font size to 0 falls back to core.DefaultFontSize without remounting.
	app.Post(func() { fontSize.Set(0) })
	app.Settle()
	if got := app.Find("text:AlphaValueTwentyChar"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 cell remounted on default font size fallback: %d -> %d", row1.ID, got.ID)
	}
	wantDefault := 20 * core.DefaultFontSize
	if got := grid.Frame.Size.Width; got != wantDefault {
		t.Fatalf("default font size grid width = %v, want %v", got, wantDefault)
	}
}

func TestTextViewStreamsTableInBlocksOfGrids(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("| Name | Type | Notes |\n| --- | --- | --- |\n")
	for n := range 40 {
		notes := "short"
		if n == 5 {
			notes = "a much longer note than the rest of the table"
		}
		fmt.Fprintf(&sb, "| n%d | t%d | %s %d |\n", n, n, notes, n)
	}
	initial := sb.String() + "| tail | tt | being writ"

	var md *core.Signal[string]
	var selection core.TextSelection
	var traceBuf bytes.Buffer
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "doc",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
		}
	}, nsgotest.Size(420, 2000), nsgotest.Offscreen(), nsgotest.Trace(&traceBuf))

	// Row n1 (global row 2) sits in grid block 0; row n38 (global row 39) sits in block 1.
	n1 := app.Find("text:/^n1$/")
	n38 := app.Find("text:/^n38$/")
	if n1.Parent == n38.Parent {
		t.Fatal("rows 1 and 38 share one grid view; want 32-row grid blocks")
	}

	// Columns align identically across blocks.
	for _, pair := range [][2]string{
		{"text:/^n1$/", "text:/^n38$/"},
		{"text:/^t1$/", "text:/^t38$/"},
		{"text:/^short 1$/", "text:/^short 38$/"},
		{"text:/^t30$/", "text:/^t31$/"},
	} {
		a := app.Find(pair[0]).Bounds()
		b := app.Find(pair[1]).Bounds()
		if a.Origin.X != b.Origin.X || a.Size.Width != b.Size.Width {
			t.Errorf("column mismatch %s (%v) vs %s (%v)", pair[0], a, pair[1], b)
		}
	}

	// Consecutive single-line row steps stay uniform across the 32-row block boundary.
	var lo, hi core.Points = 1e9, 0
	for n := 1; n < 39; n++ {
		if n == 5 {
			continue // wraps onto multiple lines
		}
		y0 := app.Find(fmt.Sprintf("text:/^n%d$/", n)).Bounds().Origin.Y
		y1 := app.Find(fmt.Sprintf("text:/^n%d$/", n+1)).Bounds().Origin.Y
		step := y1 - y0
		if step <= 0 {
			t.Fatalf("non-positive row step between n%d and n%d: %v", n, n+1, step)
		}
		lo = min(lo, step)
		hi = max(hi, step)
	}
	if hi-lo > 1 {
		t.Errorf("row steps vary across block edge: min=%v max=%v", lo, hi)
	}

	// Continuing the tail row in block 1 creates/removes no views and keeps block 0 mounted.
	traceBuf.Reset()
	app.Post(func() { md.Set(initial + "ten") })
	app.Settle()
	if got := app.Find("text:/^n1$/"); got != n1 || got.ID != n1.ID {
		t.Fatalf("block 0 row remounted during block 1 tail continuation")
	}
	for ln := range strings.SplitSeq(traceBuf.String(), "\n") {
		f := strings.Fields(ln)
		if len(f) > 0 && (f[0] == "create" || f[0] == "remove") {
			t.Fatalf("tail continuation recreated views: %s", ln)
		}
	}

	// Multi-cell text selection across block boundaries keeps one Markdown/HTML table.
	app.SelectTextRange("id:doc", "text:/^Name$/", 0, "text:/^n38$/", len("n38"))
	if !strings.Contains(selection.Markdown, "| Name | Type | Notes |") || !strings.Contains(selection.Markdown, "| n38 |") {
		t.Errorf("cross-block selection lost Markdown table: %q", selection.Markdown)
	}
	if !strings.Contains(selection.HTML, "<table>") || !strings.Contains(selection.HTML, "<td>n38</td>") {
		t.Errorf("cross-block selection lost HTML table: %q", selection.HTML)
	}
}

func TestTextViewTableColumnsShareWidthByEstimatedContent(t *testing.T) {
	const md = "| ID | Description |\n| --- | --- |\n| 1 | A much longer description column for testing flexible width shares |\n"
	measure := func(streaming bool) (idW, descW core.Points) {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return textview.TextView{
				Markdown: md,
				Options:  textview.Options{Streaming: streaming},
			}
		}, nsgotest.Size(640, 200))
		return app.Find("text:ID").Frame.Size.Width, app.Find("text:Description").Frame.Size.Width
	}
	staticID, staticDesc := measure(false)
	streamID, streamDesc := measure(true)
	if staticDesc <= staticID*2 {
		t.Errorf("wide description column (%v) did not get a larger share than narrow ID column (%v)", staticDesc, staticID)
	}
	if staticID != streamID || staticDesc != streamDesc {
		t.Errorf("streaming tracks (%v, %v) differ from static (%v, %v)", streamID, streamDesc, staticID, staticDesc)
	}
}
