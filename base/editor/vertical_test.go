package editor

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func startVerticalEditor(t *testing.T, text string, height core.Points, decorations func() []Decoration) *Ref {
	t.Helper()
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return Editor{
			Ref:          ref,
			TestID:       "editor",
			DefaultValue: text,
			LineHeight:   20,
			Style:        core.Style{Width: core.Pt(400), Height: core.Pt(height)},
			Decorations:  decorations,
		}
	})
	app.Settle()
	return ref
}

func repeatedVerticalLines(count int) string {
	lines := make([]string, count)
	for i := range lines {
		lines[i] = "0123456789"
	}
	return strings.Join(lines, "\n")
}

func variableHeightDecorations() func() []Decoration {
	return func() []Decoration {
		return []Decoration{{
			Range:     Range{Start: Position{Line: 15}, End: Position{Line: 15}},
			LineStyle: core.Style{LineHeight: 100},
		}}
	}
}

func checkVerticalCaret(t *testing.T, label string, ref *Ref, want pos, wantGoal int) {
	t.Helper()
	if sels := ref.e.st.sels; len(sels) != 1 {
		t.Fatalf("%s: got %d selections (%v), want one caret", label, len(sels), sels)
	}
	got := ref.e.st.primary()
	if got.anchor != want || got.head != want || got.goal != wantGoal {
		t.Fatalf("%s: got selection %+v, want caret at %v with goal %d", label, got, want, wantGoal)
	}
}

func TestVerticalMoveCollapsesSelectionFromTravelEdge(t *testing.T) {
	ref := startVerticalEditor(t, "0123456789\nabcdefghij\nABCDEFGHIJ\nklmnopqrst\nvwxyzVWXYZ", 220, nil)
	cases := []struct {
		name     string
		anchor   pos
		head     pos
		cmd      Command
		want     pos
		wantGoal int
	}{
		{"forward multiline up", pos{1, 2}, pos{3, 6}, MoveUp, pos{0, 2}, 2},
		{"forward multiline down", pos{1, 2}, pos{3, 6}, MoveDown, pos{4, 6}, 6},
		{"backward multiline up", pos{3, 6}, pos{1, 2}, MoveUp, pos{0, 2}, 2},
		{"backward multiline down", pos{3, 6}, pos{1, 2}, MoveDown, pos{4, 6}, 6},
		{"forward same-line up", pos{2, 2}, pos{2, 6}, MoveUp, pos{1, 2}, 2},
		{"forward same-line down", pos{2, 2}, pos{2, 6}, MoveDown, pos{3, 6}, 6},
		{"backward same-line up", pos{2, 6}, pos{2, 2}, MoveUp, pos{1, 2}, 2},
		{"backward same-line down", pos{2, 6}, pos{2, 2}, MoveDown, pos{3, 6}, 6},
	}
	for _, tc := range cases {
		ref.e.st.setSels([]selection{{anchor: tc.anchor, head: tc.head, goal: -1}})
		ref.Run(tc.cmd)
		checkVerticalCaret(t, tc.name, ref, tc.want, tc.wantGoal)
	}
}

func TestVerticalMoveRecomputesGoalFromCollapsedEdge(t *testing.T) {
	ref := startVerticalEditor(t, "0123456789\nx\n0123456789\n0123456789", 220, nil)
	ref.SetSelections([]Selection{{Anchor: Position{Line: 2, Column: 8}, Head: Position{Line: 2, Column: 8}}})
	ref.Run(MoveUp)
	checkVerticalCaret(t, "MoveUp onto a short line", ref, pos{1, 1}, 8)

	ref.Run(SelectDown)
	got := ref.e.st.primary()
	if got.anchor != (pos{1, 1}) || got.head != (pos{2, 8}) || got.goal != 8 {
		t.Fatalf("after SelectDown got %+v, want anchor {1 1}, head {2 8}, goal 8", got)
	}

	ref.Run(MoveUp)
	checkVerticalCaret(t, "MoveUp from a selection with an old goal", ref, pos{0, 1}, 1)
}

func TestVerticalMoveClampsSelectionAtDocumentEdges(t *testing.T) {
	ref := startVerticalEditor(t, "aaaa\nbbbb\ncccc\ndddd\neeee", 220, nil)
	cases := []struct {
		name     string
		anchor   pos
		head     pos
		cmd      Command
		want     pos
		wantGoal int
	}{
		{"first line forward up", pos{0, 2}, pos{2, 3}, MoveUp, pos{0, 0}, 2},
		{"first line backward up", pos{2, 3}, pos{0, 2}, MoveUp, pos{0, 0}, 2},
		{"last line forward down", pos{2, 3}, pos{4, 2}, MoveDown, pos{4, 4}, 2},
		{"last line backward down", pos{4, 2}, pos{2, 3}, MoveDown, pos{4, 4}, 2},
	}
	for _, tc := range cases {
		ref.e.st.setSels([]selection{{anchor: tc.anchor, head: tc.head, goal: -1}})
		ref.Run(tc.cmd)
		checkVerticalCaret(t, tc.name, ref, tc.want, tc.wantGoal)
	}
}

func TestVerticalMoveMultiCursorCollapsesEachSelection(t *testing.T) {
	t.Run("collapses from each edge", func(t *testing.T) {
		ref := startVerticalEditor(t, repeatedVerticalLines(5), 220, nil)
		set := func() {
			ref.e.st.setSels([]selection{
				{anchor: pos{1, 2}, head: pos{2, 4}, goal: -1},
				{anchor: pos{3, 8}, head: pos{2, 6}, goal: -1},
			})
		}

		set()
		ref.Run(MoveUp)
		wantUp := []selection{
			{anchor: pos{0, 2}, head: pos{0, 2}, goal: 2},
			{anchor: pos{1, 6}, head: pos{1, 6}, goal: 6},
		}
		if !slices.Equal(ref.e.st.sels, wantUp) {
			t.Fatalf("MoveUp got %+v, want %+v", ref.e.st.sels, wantUp)
		}

		set()
		ref.Run(MoveDown)
		wantDown := []selection{
			{anchor: pos{3, 4}, head: pos{3, 4}, goal: 4},
			{anchor: pos{4, 8}, head: pos{4, 8}, goal: 8},
		}
		if !slices.Equal(ref.e.st.sels, wantDown) {
			t.Fatalf("MoveDown got %+v, want %+v", ref.e.st.sels, wantDown)
		}
	})

	t.Run("keeps distinct edges", func(t *testing.T) {
		ref := startVerticalEditor(t, "abc\n0123456789", 220, nil)
		ref.e.st.setSels([]selection{
			{anchor: pos{1, 2}, head: pos{1, 3}, goal: -1},
			{anchor: pos{1, 4}, head: pos{1, 5}, goal: -1},
		})
		ref.Run(MoveUp)
		want := []selection{
			{anchor: pos{0, 2}, head: pos{0, 2}, goal: 2},
			{anchor: pos{0, 3}, head: pos{0, 3}, goal: 4},
		}
		if !slices.Equal(ref.e.st.sels, want) {
			t.Fatalf("got %+v, want %+v", ref.e.st.sels, want)
		}
	})

	t.Run("merges overlapping results", func(t *testing.T) {
		ref := startVerticalEditor(t, "ab\n0123456789", 220, nil)
		ref.e.st.setSels([]selection{
			{anchor: pos{1, 2}, head: pos{1, 3}, goal: -1},
			{anchor: pos{1, 4}, head: pos{1, 5}, goal: -1},
		})
		ref.Run(MoveUp)
		sels := ref.e.st.sels
		if len(sels) != 1 || sels[0].anchor != (pos{0, 2}) || sels[0].head != (pos{0, 2}) {
			t.Fatalf("got %+v, want one caret at {0 2}", sels)
		}
	})
}

func TestVerticalExtendUsesHeadAndPreservesGoal(t *testing.T) {
	ref := startVerticalEditor(t, "0123456789\nx\n0123456789\n0123456789", 220, nil)
	ref.e.st.setSels([]selection{{anchor: pos{0, 2}, head: pos{2, 8}, goal: 5}})
	ref.Run(SelectUp)
	got := ref.e.st.primary()
	if got.anchor != (pos{0, 2}) || got.head != (pos{1, 1}) || got.goal != 5 {
		t.Fatalf("SelectUp got %+v, want anchor {0 2}, head {1 1}, goal 5", got)
	}

	ref.Run(SelectDown)
	got = ref.e.st.primary()
	if got.anchor != (pos{0, 2}) || got.head != (pos{2, 5}) || got.goal != 5 {
		t.Fatalf("SelectDown got %+v, want anchor {0 2}, head {2 5}, goal 5", got)
	}

	ref.e.st.setSels([]selection{{anchor: pos{3, 8}, head: pos{1, 1}, goal: 5}})
	ref.Run(SelectDown)
	got = ref.e.st.primary()
	if got.anchor != (pos{3, 8}) || got.head != (pos{2, 5}) || got.goal != 5 {
		t.Fatalf("SelectDown from backward selection got %+v, want anchor {3 8}, head {2 5}, goal 5", got)
	}
}

func TestPageMoveCollapsesSelectionFromTravelEdge(t *testing.T) {
	ref := startVerticalEditor(t, repeatedVerticalLines(40), 220, variableHeightDecorations())
	if ref.e.uniform {
		t.Fatal("expected variable row heights")
	}
	cases := []struct {
		name     string
		anchor   pos
		head     pos
		cmd      Command
		want     pos
		wantGoal int
	}{
		{"forward multiline page up", pos{10, 2}, pos{20, 6}, MovePageUp, pos{0, 2}, 2},
		{"forward multiline page down", pos{10, 2}, pos{20, 6}, MovePageDown, pos{30, 6}, 6},
		{"backward multiline page up", pos{20, 6}, pos{10, 2}, MovePageUp, pos{0, 2}, 2},
		{"backward multiline page down", pos{20, 6}, pos{10, 2}, MovePageDown, pos{30, 6}, 6},
		{"forward same-line page up", pos{20, 2}, pos{20, 6}, MovePageUp, pos{14, 2}, 2},
		{"forward same-line page down", pos{20, 2}, pos{20, 6}, MovePageDown, pos{30, 6}, 6},
		{"backward same-line page up", pos{20, 6}, pos{20, 2}, MovePageUp, pos{14, 2}, 2},
		{"backward same-line page down", pos{20, 6}, pos{20, 2}, MovePageDown, pos{30, 6}, 6},
	}
	for _, tc := range cases {
		ref.e.st.setSels([]selection{{anchor: tc.anchor, head: tc.head, goal: -1}})
		ref.Run(tc.cmd)
		checkVerticalCaret(t, tc.name, ref, tc.want, tc.wantGoal)
	}

	ref.e.st.setSels([]selection{
		{anchor: pos{10, 2}, head: pos{11, 4}, goal: -1},
		{anchor: pos{20, 7}, head: pos{18, 5}, goal: -1},
	})
	ref.Run(MovePageDown)
	want := []selection{
		{anchor: pos{17, 4}, head: pos{17, 4}, goal: 4},
		{anchor: pos{30, 7}, head: pos{30, 7}, goal: 7},
	}
	if !slices.Equal(ref.e.st.sels, want) {
		t.Fatalf("multi-cursor page down: got %+v, want %+v", ref.e.st.sels, want)
	}
}

func TestPageExtendUsesHeadAndPreservesGoal(t *testing.T) {
	ref := startVerticalEditor(t, repeatedVerticalLines(40), 220, variableHeightDecorations())
	if ref.e.uniform {
		t.Fatal("expected variable row heights")
	}

	ref.e.st.setSels([]selection{{anchor: pos{10, 2}, head: pos{20, 8}, goal: 5}})
	ref.Run(SelectPageUp)
	got := ref.e.st.primary()
	if got.anchor != (pos{10, 2}) || got.head != (pos{14, 5}) || got.goal != 5 {
		t.Fatalf("SelectPageUp got %+v, want anchor {10 2}, head {14 5}, goal 5", got)
	}

	ref.e.st.setSels([]selection{{anchor: pos{20, 8}, head: pos{10, 2}, goal: 5}})
	ref.Run(SelectPageDown)
	got = ref.e.st.primary()
	if got.anchor != (pos{20, 8}) || got.head != (pos{16, 5}) || got.goal != 5 {
		t.Fatalf("SelectPageDown got %+v, want anchor {20 8}, head {16 5}, goal 5", got)
	}
}
