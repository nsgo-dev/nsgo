package diff

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type countingHighlighter struct {
	mu    sync.Mutex
	calls map[string]int
	lines map[string]int
}

func newCountingHighlighter() *countingHighlighter {
	return &countingHighlighter{
		calls: map[string]int{},
		lines: map[string]int{},
	}
}

func (c *countingHighlighter) forLang(lang string) Highlighter {
	return funcHighlighter(func(lines []string, from, to int) [][]Token {
		c.mu.Lock()
		c.calls[lang]++
		c.lines[lang] += to - from
		c.mu.Unlock()
		out := make([][]Token, to-from)
		for i := from; i < to; i++ {
			if len(lines[i]) > 0 {
				out[i-from] = []Token{{Start: 0, End: min(len(lines[i]), 3), Kind: "keyword"}}
			}
		}
		return out
	})
}

func (c *countingHighlighter) count(lang string) (calls, lines int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls[lang], c.lines[lang]
}

func (c *countingHighlighter) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.calls)
	clear(c.lines)
}

type funcHighlighter func(lines []string, from, to int) [][]Token

func (f funcHighlighter) Highlight(lines []string, from, to int) [][]Token {
	return f(lines, from, to)
}

func TestDiffViewDecorationsPerSideAndLineStyle(t *testing.T) {
	red := core.RGB(0xff0000)
	blue := core.RGB(0x0000ff)
	green := core.RGB(0x00aa00)
	tint := core.RGBA(0x336699, 0.25)

	var decos *core.Signal[[]Decoration]
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		decos = core.NewSignalFunc(cx, []Decoration{
			{
				Side:  Old,
				Range: Range{Start: Position{0, 0}, End: Position{0, 5}},
				Style: core.Style{Color: red},
			},
			{
				Side:      New,
				Range:     Range{Start: Position{0, 0}, End: Position{0, 5}},
				Style:     core.Style{Color: blue},
				LineStyle: core.Style{Background: tint},
			},
			// Non-ASCII / emoji UTF-16 column mapping: "😀" is 2 UTF-16 units.
			{
				Side:  New,
				Range: Range{Start: Position{1, 2}, End: Position{1, 6}},
				Style: core.Style{Color: green},
			},
		}, nil)
		return DiffView{
			Ref:            ref,
			TestID:         "diff",
			OldValue:       func() string { return "alpha one\n😀keep\n" },
			NewValue:       func() string { return "alpha two\n😀beta\n" },
			NoHighlighting: true,
			Decorations:    decos.Get,
			Style:          core.Style{Width: core.Pt(700), Height: core.Pt(300)},
		}
	}, nsgotest.Size(700, 300))
	app.Settle()

	oldText := app.Find("text:alpha one")
	if len(oldText.Spans) < 2 || oldText.Spans[0].Style.Color != red {
		t.Fatalf("old side spans = %+v, want leading span colored red", oldText.Spans)
	}
	newText := app.Find("text:alpha two")
	if len(newText.Spans) < 2 || newText.Spans[0].Style.Color != blue {
		t.Fatalf("new side spans = %+v, want leading span colored blue", newText.Spans)
	}
	// Row decoration overlay sits inside the row container behind the text.
	newRow := newText.Parent
	if newRow.Parent != nil && newRow.Parent.Kind == nsgotest.KindView && newRow.Style.Background != tint {
		// When wordBoxes wraps text, row is newText.Parent.Parent.
		if len(newRow.Parent.Children) == 0 || newRow.Parent.Children[0].Style.Background != tint {
			t.Fatalf("new row missing line decoration background %#x\n%s", tint, app.Dump())
		}
	}

	// Emoji surrogate pair (2 UTF-16 code units -> 4 UTF-8 bytes) maps "beta" cleanly.
	emojiLine := app.Find("text:😀beta")
	foundGreen := false
	for _, sp := range emojiLine.Spans {
		if emojiLine.Text[sp.Start:sp.End] == "beta" && sp.Style.Color == green {
			foundGreen = true
		}
	}
	if !foundGreen {
		t.Fatalf("emoji line spans = %+v (text=%q), want green span on \"beta\"", emojiLine.Spans, emojiLine.Text)
	}

	// Updating Decorations recolors in place without recreating the text node.
	textID := newText.ID
	purple := core.RGB(0x8800aa)
	app.Post(func() {
		decos.Set([]Decoration{
			{
				Side:  New,
				Range: Range{Start: Position{0, 0}, End: Position{0, 5}},
				Style: core.Style{Color: purple},
			},
		})
	})
	app.Settle()
	updated := app.Find("text:alpha two")
	if updated.ID != textID {
		t.Fatalf("decoration update recreated text node: got %d, want %d", updated.ID, textID)
	}
	if len(updated.Spans) < 2 || updated.Spans[0].Style.Color != purple {
		t.Fatalf("updated spans = %+v, want purple", updated.Spans)
	}
}

func TestDiffViewNestedMultilineDecorationsAcrossLineBreaks(t *testing.T) {
	red := core.RGB(0xff0000)
	green := core.RGB(0x00ff00)

	// Reversed inner red range BEFORE outer green range across 3 lines.
	// On line 1, both clip to [0, len(line1)), so inner red must still win over outer green.
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			TestID:         "diff",
			Unified:        true,
			NoHighlighting: true,
			OldValue:       func() string { return "01234567\nabcdefgh\nijklmnop\n" },
			NewValue:       func() string { return "01234567\nabcdefgh\nijklmnop\n" },
			ExpandAll:      true,
			Decorations: func() []Decoration {
				return []Decoration{
					{
						Side:  New,
						Range: Range{Start: Position{2, 4}, End: Position{0, 4}}, // reversed inner
						Style: core.Style{Color: red},
					},
					{
						Side:  New,
						Range: Range{Start: Position{0, 0}, End: Position{3, 0}}, // outer
						Style: core.Style{Color: green},
					},
				}
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(300)},
		}
	}, nsgotest.Size(600, 300))
	app.Settle()

	line0 := app.Find("text:01234567")
	if len(line0.Spans) != 2 || line0.Spans[0].Style.Color != green || line0.Spans[1].Style.Color != red {
		t.Fatalf("line 0 spans = %+v, want [green, red]", line0.Spans)
	}
	line1 := app.Find("text:abcdefgh")
	if len(line1.Spans) != 1 || line1.Spans[0].Style.Color != red {
		t.Fatalf("line 1 spans = %+v, want single inner red span across line break", line1.Spans)
	}
	line2 := app.Find("text:ijklmnop")
	if len(line2.Spans) != 2 || line2.Spans[0].Style.Color != red || line2.Spans[1].Style.Color != green {
		t.Fatalf("line 2 spans = %+v, want [red, green]", line2.Spans)
	}
}

func TestDiffViewDecorationsInPatch(t *testing.T) {
	orange := core.RGB(0xff8800)
	cyan := core.RGB(0x00aaaa)
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			Ref:            ref,
			TestID:         "diff",
			Unified:        true,
			NoHighlighting: true,
			Patch:          func() string { return twoFiles },
			Decorations: func() []Decoration {
				return []Decoration{
					// Line 11 (1-based) in a.go is 0-based line 10: "z" on New, "y" on Old.
					{
						Side:  New,
						File:  "a.go",
						Range: Range{Start: Position{10, 0}, End: Position{10, 1}},
						Style: core.Style{Color: orange},
					},
					// Line 1 (1-based) in b.go is 0-based line 0: "q" on New.
					{
						Side:  New,
						File:  "b.go",
						Range: Range{Start: Position{0, 0}, End: Position{0, 1}},
						Style: core.Style{Color: cyan},
					},
					// Missing File in patch must style nothing.
					{
						Side:  New,
						Range: Range{Start: Position{0, 0}, End: Position{100, 0}},
						Style: core.Style{Color: core.RGB(0x111111)},
					},
				}
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)},
		}
	}, nsgotest.Size(600, 400))
	app.Settle()

	z := app.Find(`text:"z"`)
	if len(z.Spans) != 1 || z.Spans[0].Style.Color != orange {
		t.Fatalf("a.go z spans = %+v, want orange", z.Spans)
	}
	q := app.Find(`text:"q"`)
	if len(q.Spans) != 1 || q.Spans[0].Style.Color != cyan {
		t.Fatalf("b.go q spans = %+v, want cyan", q.Spans)
	}
	// Collapsing and expanding keeps decorations.
	ref.CollapseFile("b.go")
	app.Settle()
	ref.ExpandFile("b.go")
	app.Settle()
	q = app.Find(`text:"q"`)
	if len(q.Spans) != 1 || q.Spans[0].Style.Color != cyan {
		t.Fatalf("after expand b.go q spans = %+v, want cyan", q.Spans)
	}
}

func TestDiffViewNoHighlightingAndReactiveToggle(t *testing.T) {
	hl := newCountingHighlighter()
	var noHL *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		noHL = core.NewSignal(cx, true)
		return DiffView{
			TestID:             "diff",
			Unified:            true,
			Language:           "go",
			Highlighter:        hl.forLang,
			NoHighlightingFunc: noHL.Get,
			OldValue:           func() string { return "func main() {}\n" },
			NewValue:           func() string { return "func work() {}\n" },
			Decorations: func() []Decoration {
				return []Decoration{
					{
						Side:  New,
						Range: Range{Start: Position{0, 5}, End: Position{0, 9}},
						Token: "string",
					},
				}
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(200)},
		}
	}, nsgotest.Size(600, 200))
	app.Settle()

	if calls, _ := hl.count("go"); calls != 0 {
		t.Fatalf("Highlighter called %d times while NoHighlighting is true, want 0", calls)
	}
	work := app.Find("text:func work() {}")
	// "func" is uncolored while NoHighlighting is on, while decoration Token("string") colors "work".
	kwColor := syntax.Light[syntax.Keyword].Color
	strColor := syntax.Light[syntax.String].Color
	if len(work.Spans) < 2 || work.Spans[0].Style.Color == kwColor || work.Spans[1].Style.Color != strColor {
		t.Fatalf("with NoHighlighting: spans = %+v", work.Spans)
	}

	// Turning highlighting on runs the highlighter and colors "fun".
	app.Post(func() { noHL.Set(false) })
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		app.Settle()
		if calls, _ := hl.count("go"); calls > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	app.Settle()
	if calls, _ := hl.count("go"); calls == 0 {
		t.Fatal("Highlighter did not run after NoHighlightingFunc switched to false")
	}
	work = app.Find("text:func work() {}")
	if len(work.Spans) == 0 || work.Spans[0].Style.Color != syntax.Light[syntax.Keyword].Color {
		t.Fatalf("after enabling highlighting: spans = %+v, want keyword color on leading token", work.Spans)
	}

	// Turning it back off drops built-in tokens while keeping decoration Token.
	app.Post(func() { noHL.Set(true) })
	app.Settle()
	work = app.Find("text:func work() {}")
	if len(work.Spans) < 2 || work.Spans[0].Style.Color == kwColor || work.Spans[1].Style.Color != strColor {
		t.Fatalf("after disabling highlighting again: spans = %+v", work.Spans)
	}
}

func TestStatsOfMatchesMountedViewAndIgnoreWhitespace(t *testing.T) {
	cases := []struct {
		name     string
		old, new string
		ignoreWS bool
		want     Stats
	}{
		{"identical", "a\nb\n", "a\nb\n", false, Stats{}},
		{"changed", oldGo, newGo, false, Stats{Added: 4, Deleted: 3, Hunks: 1}},
		{"whitespace counted", "  a\tb\n", "a b\n", false, Stats{Added: 1, Deleted: 1, Hunks: 1}},
		{"whitespace ignored", "  a\tb\r\n", "a b\n", true, Stats{}},
		{"missing final newline still counts", "a\nb\n", "a\nb", true, Stats{Added: 1, Deleted: 1, Hunks: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StatsOf(tc.old, tc.new, StatsOptions{IgnoreWhitespace: tc.ignoreWS})
			if got != tc.want {
				t.Fatalf("StatsOf = %+v, want %+v", got, tc.want)
			}
			ref := &Ref{}
			var reported Stats
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return DiffView{
					Ref:              ref,
					OldValue:         func() string { return tc.old },
					NewValue:         func() string { return tc.new },
					IgnoreWhitespace: tc.ignoreWS,
					OnStatsChange:    func(s Stats) { reported = s },
					Style:            core.Style{Width: core.Pt(400), Height: core.Pt(200)},
				}
			}, nsgotest.Size(400, 200))
			app.Settle()
			if ref.Stats() != got || reported != got {
				t.Fatalf("mounted Ref.Stats()=%+v OnStatsChange=%+v, want StatsOf=%+v", ref.Stats(), reported, got)
			}
		})
	}

	// Patch with IgnoreWhitespace ignores whitespace-only changes.
	wsPatch := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ a/a.go\n@@ -1,2 +1,2 @@\n-\tx := 1\n+    x := 1\n y := 2\n"
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			Ref:              ref,
			Patch:            func() string { return wsPatch },
			IgnoreWhitespace: true,
			Style:            core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	}, nsgotest.Size(400, 200))
	app.Settle()
	if got := ref.Stats(); got != (Stats{}) {
		t.Fatalf("whitespace-only patch with IgnoreWhitespace gave %+v, want zero", got)
	}
}

func TestDiffViewRootElementIsVerticalScrollAndSupportsEdgeBar(t *testing.T) {
	ref := &Ref{}
	var laidOut core.Bounds
	root := core.NewRoot(core.RootOptions{
		Post:         func(func()) {},
		Clock:        core.NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.Resize(core.Size{Width: 500, Height: 300}, core.Geometry{})

	var oldBuf, newBuf strings.Builder
	for i := range 50 {
		oldBuf.WriteString("line\n")
		newBuf.WriteString("line\n")
		if i == 25 {
			newBuf.WriteString("added\n")
		}
	}
	tree.Mount(func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1, Background: core.RGB(0x112233)},
			Children: []core.Node{
				// EdgeBar targets ref.Scroll() before DiffView even mounts.
				core.View{
					TestID:  "top-bar",
					EdgeBar: core.EdgeBar{Scroll: ref.Scroll(), Side: core.SideTop},
					Style:   core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Height: core.Pt(36)},
				},
				DiffView{
					Ref:         ref,
					TestID:      "diff",
					OldValue:    func() string { return oldBuf.String() },
					NewValue:    func() string { return newBuf.String() },
					ExpandAll:   true,
					EdgeEffects: core.EdgeEffects{Top: core.EdgeEffectSoft},
					OnLayout:    func(b core.Bounds) { laidOut = b },
					Style:       core.Style{FlexGrow: 1},
				},
			},
		}
	})
	b := tree.Commit()
	var diffID, barID driver.NodeID
	var diffKind driver.ViewKind
	var topEdge driver.ScrollEdge
	kinds := map[driver.NodeID]driver.ViewKind{}
	for _, it := range b.Items {
		switch it.Kind {
		case driver.ItemCreate:
			kinds[it.ID] = it.View
		case driver.ItemViewProps:
			if it.ViewProps != nil {
				switch it.ViewProps.TestID {
				case "diff":
					diffID = it.ID
					diffKind = kinds[it.ID]
				case "top-bar":
					barID = it.ID
				}
			}
		case driver.ItemScrollConfig:
			if it.ID == diffID && diffID != 0 {
				topEdge = it.Scroll().Edges[driver.SideTop]
			}
		}
	}
	// ItemScrollConfig can appear in the same batch before or after ItemViewProps; check again.
	for _, it := range b.Items {
		if it.Kind == driver.ItemScrollConfig && it.ID == diffID {
			topEdge = it.Scroll().Edges[driver.SideTop]
		}
	}
	if diffID == 0 || diffKind != driver.KindScroll {
		t.Fatalf("root diff node id=%d kind=%v, want KindScroll", diffID, diffKind)
	}
	if topEdge.Effect != driver.EdgeEffectSoft || topEdge.Extent != 36 || !slices.Equal(topEdge.Bars, []driver.NodeID{barID}) {
		t.Fatalf("root scroll top edge = %+v, want Soft extent 36 with bar %d", topEdge, barID)
	}
	if laidOut.Size.Width != 500 || laidOut.Size.Height != 300 {
		t.Fatalf("DiffView OnLayout = %+v, want 500x300", laidOut)
	}
}

func TestDiffViewSkipsCollapsedFilesWhenSchedulingHighlighting(t *testing.T) {
	makePatch := func(ver string) string {
		return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n-oldA" + ver + "\n+newA" + ver + "\n ctxA\n" +
			"diff --git a/b.py b/b.py\n--- a/b.py\n+++ b/b.py\n@@ -1,2 +1,2 @@\n-oldB" + ver + "\n+newB" + ver + "\n ctxB\n" +
			"diff --git a/c.rs b/c.rs\n--- a/c.rs\n+++ b/c.rs\n@@ -1,2 +1,2 @@\n-oldC" + ver + "\n+newC" + ver + "\n ctxC\n"
	}

	hl := newCountingHighlighter()
	var patchSig *core.Signal[string]
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		patchSig = core.NewSignal(cx, makePatch("1"))
		return DiffView{
			Ref:         ref,
			TestID:      "diff",
			Unified:     true,
			Patch:       patchSig.Get,
			Highlighter: hl.forLang,
			Style:       core.Style{Width: core.Pt(600), Height: core.Pt(400)},
		}
	}, nsgotest.Size(600, 400))

	waitFor := func(lang string, wantCalls int) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			app.Settle()
			if c, _ := hl.count(lang); c >= wantCalls {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		c, _ := hl.count(lang)
		t.Fatalf("timed out waiting for %s highlight calls >= %d (got %d)", lang, wantCalls, c)
	}

	waitFor("a.go", 1)
	waitFor("b.py", 1)
	waitFor("c.rs", 1)

	// Collapse b.py, reset counters, and reload a new patch where b.py stays collapsed.
	ref.CollapseFile("b.py")
	app.Settle()
	hl.reset()
	app.Post(func() { patchSig.Set(makePatch("2")) })
	waitFor("a.go", 1)
	waitFor("c.rs", 1)
	// Give workers a brief moment to make sure nothing was queued for b.py.
	time.Sleep(30 * time.Millisecond)
	app.Settle()
	if calls, lines := hl.count("b.py"); calls != 0 || lines != 0 {
		t.Fatalf("collapsed b.py was highlighted: calls=%d lines=%d, want 0", calls, lines)
	}
	aBefore, _ := hl.count("a.go")
	cBefore, _ := hl.count("c.rs")

	// Expanding b.py highlights b.py on demand without re-highlighting a.go or c.rs.
	ref.ExpandFile("b.py")
	waitFor("b.py", 1)
	app.Settle()
	if aAfter, _ := hl.count("a.go"); aAfter != aBefore {
		t.Errorf("expanding b.py re-highlighted a.go: %d -> %d", aBefore, aAfter)
	}
	if cAfter, _ := hl.count("c.rs"); cAfter != cBefore {
		t.Errorf("expanding b.py re-highlighted c.rs: %d -> %d", cBefore, cAfter)
	}
}

func TestDiffViewSoftWrapContinuesTextPreservesSpace(t *testing.T) {
	line := "timestamp with time zone DEFAULT now()"
	var selected core.TextSelection
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			TestID:     "diff",
			Unified:    true,
			SoftWrap:   true,
			Selectable: true,
			OldValue:   func() string { return line + "\n" },
			NewValue:   func() string { return line + "\n" },
			ExpandAll:  true,
			Style:      core.Style{Width: core.Pt(240), Height: core.Pt(200)},
		}
	}, nsgotest.Size(240, 200))
	app.Settle()

	rows := app.Find("id:diff >> id:diff-rows")
	var lineTexts []*nsgotest.View
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Kind == nsgotest.KindText {
			lineTexts = append(lineTexts, v)
			return
		}
		for _, c := range v.Children {
			walk(c)
		}
	}
	walk(rows)
	if len(lineTexts) < 2 {
		t.Fatalf("expected wrapped line to split into >= 2 texts, got %d (%+v)", len(lineTexts), lineTexts)
	}
	if lineTexts[0].Props.ContinuesText {
		t.Errorf("first wrapped part should not have ContinuesText set")
	}
	if !strings.HasSuffix(lineTexts[0].Text, " ") {
		t.Errorf("first wrapped part %q should end with the space it wrapped at", lineTexts[0].Text)
	}
	for i := 1; i < len(lineTexts); i++ {
		if !lineTexts[i].Props.ContinuesText {
			t.Errorf("wrapped part %d (%q) missing ContinuesText", i, lineTexts[i].Text)
		}
	}

	// Selecting across all wrapped parts in a Selectable view joins them with no newline and keeps the space.
	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			TestID:          "area",
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selected = s },
			Children: []core.Node{
				core.Text{Content: lineTexts[0].Text, Style: core.Style{Height: core.Pt(20)}},
				core.Text{Content: lineTexts[1].Text, ContinuesText: true, Style: core.Style{Height: core.Pt(20)}},
			},
		}
	}, nsgotest.Size(300, 100))
	app2.SelectText("id:area", core.Bounds{Size: core.Size{Width: 300, Height: 60}})
	wantJoined := lineTexts[0].Text + lineTexts[1].Text
	if selected.Text != wantJoined {
		t.Fatalf("joined soft-wrapped selection = %q, want %q", selected.Text, wantJoined)
	}
}
