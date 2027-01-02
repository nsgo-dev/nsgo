package ios

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPackSRGBColor(t *testing.T) {
	if got := packSRGBColor(1, 0, 0, 0); got != 0 {
		t.Fatalf("transparent color = %#x, want 0", got)
	}
	if got := packSRGBColor(1, 0.5, 0, 1); got != 0xff8000ff {
		t.Fatalf("opaque orange = %#x, want 0xff8000ff", got)
	}
	if got := packSRGBColor(0, 0, 1, 0.5); got != 0x0000ff80 {
		t.Fatalf("half-alpha blue = %#x, want 0x0000ff80", got)
	}
	if got := packSRGBColor(-0.2, 1.4, 0.5, 1.2); got != 0x00ff80ff {
		t.Fatalf("clamped color = %#x, want 0x00ff80ff", got)
	}
}

func TestBuildMarkedClauses(t *testing.T) {
	if got := buildMarkedClauses(nil, 5); got != nil {
		t.Fatalf("nil runs = %+v, want nil", got)
	}
	if got := buildMarkedClauses([]markedClauseRun{{start: 0, end: 5}}, 5); got != nil {
		t.Fatalf("unstyled runs = %+v, want nil", got)
	}
	if got := buildMarkedClauses([]markedClauseRun{{start: 0, end: 5, underline: nsUnderlineStyleSingle, hasUnderline: true}}, 0); got != nil {
		t.Fatalf("zero length = %+v, want nil", got)
	}

	// Active thick clause + inactive thin clause with segment IDs.
	got := buildMarkedClauses([]markedClauseRun{
		{start: 0, end: 5, underline: nsUnderlineStyleThick, hasUnderline: true, segment: 0, hasSegment: true, lineColor: 0x112233ff},
		{start: 5, end: 8, underline: nsUnderlineStyleSingle, hasUnderline: true, segment: 1, hasSegment: true},
	}, 8)
	want := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 5}, Underline: driver.CompositionUnderlineSolid, Thick: true, LineColor: 0x112233ff},
		{Range: driver.TextRange{Start: 5, End: 8}, Underline: driver.CompositionUnderlineSolid, Thick: false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("active+inactive clauses = %+v, want %+v", got, want)
	}

	// Adjacent runs with same style and same segment coalesce; distinct segments stay split.
	got = buildMarkedClauses([]markedClauseRun{
		{start: 0, end: 2, underline: nsUnderlineStyleSingle, hasUnderline: true, segment: 0, hasSegment: true},
		{start: 2, end: 4, underline: nsUnderlineStyleSingle, hasUnderline: true, segment: 0, hasSegment: true},
		{start: 4, end: 6, underline: nsUnderlineStyleSingle, hasUnderline: true, segment: 1, hasSegment: true},
	}, 6)
	wantCoalesced := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 4}, Underline: driver.CompositionUnderlineSolid},
		{Range: driver.TextRange{Start: 4, End: 6}, Underline: driver.CompositionUnderlineSolid},
	}
	if !slices.Equal(got, wantCoalesced) {
		t.Fatalf("segment coalescing = %+v, want %+v", got, wantCoalesced)
	}

	// Underline styles, patterns, none, double, colors, and gap filling.
	got = buildMarkedClauses([]markedClauseRun{
		{start: 1, end: 3, underline: nsUnderlineStyleSingle | nsUnderlinePatternDot, hasUnderline: true, color: 0x223344ff},
		{start: 3, end: 5, underline: nsUnderlineStyleThick | nsUnderlinePatternDash, hasUnderline: true},
		{start: 6, end: 7, underline: nsUnderlineStyleNone, hasUnderline: true, background: 0xabcdef40},
		{start: 7, end: 8, underline: nsUnderlineStyleDouble, hasUnderline: true},
	}, 10)
	wantPatterns := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 1}, Underline: driver.CompositionUnderlineSolid},
		{Range: driver.TextRange{Start: 1, End: 3}, Underline: driver.CompositionUnderlineDotted, Color: 0x223344ff},
		{Range: driver.TextRange{Start: 3, End: 5}, Underline: driver.CompositionUnderlineDashed, Thick: true},
		{Range: driver.TextRange{Start: 5, End: 6}, Underline: driver.CompositionUnderlineSolid},
		{Range: driver.TextRange{Start: 6, End: 7}, Underline: driver.CompositionUnderlineNone, Background: 0xabcdef40},
		{Range: driver.TextRange{Start: 7, End: 8}, Underline: driver.CompositionUnderlineSolid, Thick: true},
		{Range: driver.TextRange{Start: 8, End: 10}, Underline: driver.CompositionUnderlineSolid},
	}
	if !slices.Equal(got, wantPatterns) {
		t.Fatalf("pattern clauses = %+v, want %+v", got, wantPatterns)
	}

	// Multi-byte CJK and surrogate-pair emoji UTF-16 clause ranges ("漢😀字" = 1 + 2 + 1 = 4 UTF-16 units).
	cjkEmoji := "漢😀字"
	n := driver.UTF16Len(cjkEmoji)
	if n != 4 {
		t.Fatalf("UTF16Len(%q) = %d, want 4", cjkEmoji, n)
	}
	got = buildMarkedClauses([]markedClauseRun{
		{start: 0, end: 3, underline: nsUnderlineStyleThick | 0x8000, hasUnderline: true}, // NSUnderlineStyleByWord ignored
		{start: 3, end: 4, underline: nsUnderlineStyleSingle, hasUnderline: true},
	}, n)
	wantEmoji := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 3}, Underline: driver.CompositionUnderlineSolid, Thick: true},
		{Range: driver.TextRange{Start: 3, End: 4}, Underline: driver.CompositionUnderlineSolid},
	}
	if !slices.Equal(got, wantEmoji) {
		t.Fatalf("CJK+emoji clauses = %+v, want %+v", got, wantEmoji)
	}

	// Out-of-bounds and overlapping runs clamp cleanly to [0, n).
	got = buildMarkedClauses([]markedClauseRun{
		{start: -2, end: 3, underline: nsUnderlineStyleThick, hasUnderline: true},
		{start: 1, end: 9, underline: nsUnderlineStyleSingle, hasUnderline: true},
	}, 4)
	wantClamped := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 3}, Underline: driver.CompositionUnderlineSolid, Thick: true},
		{Range: driver.TextRange{Start: 3, End: 4}, Underline: driver.CompositionUnderlineSolid},
	}
	if !slices.Equal(got, wantClamped) {
		t.Fatalf("clamped clauses = %+v, want %+v", got, wantClamped)
	}
}

func TestSelectedRangeClauses(t *testing.T) {
	if got := selectedRangeClauses(nil, 4); got != nil {
		t.Fatalf("nil sel = %+v, want nil", got)
	}
	if got := selectedRangeClauses(&driver.TextRange{Start: 4, End: 4}, 4); got != nil {
		t.Fatalf("collapsed caret at end = %+v, want nil", got)
	}
	if got := selectedRangeClauses(&driver.TextRange{Start: 0, End: 0}, 4); got != nil {
		t.Fatalf("collapsed caret at start = %+v, want nil", got)
	}
	if got := selectedRangeClauses(&driver.TextRange{Start: 0, End: 2}, 0); got != nil {
		t.Fatalf("zero length = %+v, want nil", got)
	}

	cases := []struct {
		name string
		text string
		sel  driver.TextRange
		want []driver.CompositionClause
	}{
		{
			name: "leading clause",
			text: "にほんご",
			sel:  driver.TextRange{Start: 0, End: 2},
			want: []driver.CompositionClause{
				{Range: driver.TextRange{Start: 0, End: 2}, Underline: driver.CompositionUnderlineSolid, Thick: true},
				{Range: driver.TextRange{Start: 2, End: 4}, Underline: driver.CompositionUnderlineSolid},
			},
		},
		{
			name: "middle clause with emoji surrogate pair",
			text: "漢😀字",
			sel:  driver.TextRange{Start: 1, End: 3},
			want: []driver.CompositionClause{
				{Range: driver.TextRange{Start: 0, End: 1}, Underline: driver.CompositionUnderlineSolid},
				{Range: driver.TextRange{Start: 1, End: 3}, Underline: driver.CompositionUnderlineSolid, Thick: true},
				{Range: driver.TextRange{Start: 3, End: 4}, Underline: driver.CompositionUnderlineSolid},
			},
		},
		{
			name: "trailing clause",
			text: "にほんご",
			sel:  driver.TextRange{Start: 2, End: 4},
			want: []driver.CompositionClause{
				{Range: driver.TextRange{Start: 0, End: 2}, Underline: driver.CompositionUnderlineSolid},
				{Range: driver.TextRange{Start: 2, End: 4}, Underline: driver.CompositionUnderlineSolid, Thick: true},
			},
		},
		{
			name: "whole marked text selected",
			text: "日本",
			sel:  driver.TextRange{Start: 0, End: 2},
			want: []driver.CompositionClause{
				{Range: driver.TextRange{Start: 0, End: 2}, Underline: driver.CompositionUnderlineSolid, Thick: true},
			},
		},
		{
			name: "reversed and out of bounds clamped",
			text: "中文",
			sel:  driver.TextRange{Start: 9, End: 1},
			want: []driver.CompositionClause{
				{Range: driver.TextRange{Start: 0, End: 1}, Underline: driver.CompositionUnderlineSolid},
				{Range: driver.TextRange{Start: 1, End: 2}, Underline: driver.CompositionUnderlineSolid, Thick: true},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := driver.UTF16Len(tc.text)
			got := selectedRangeClauses(&tc.sel, n)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("selectedRangeClauses(%+v, %d) = %+v, want %+v", tc.sel, n, got, tc.want)
			}
		})
	}
}

func TestResolveMarkedClauses(t *testing.T) {
	explicit := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 2}, Underline: driver.CompositionUnderlineDotted},
		{Range: driver.TextRange{Start: 2, End: 4}, Underline: driver.CompositionUnderlineSolid, Thick: true},
	}
	sel := &driver.TextRange{Start: 0, End: 2}
	if got := resolveMarkedClauses(explicit, sel, 4); !slices.Equal(got, explicit) {
		t.Fatalf("explicit clauses should take precedence: got %+v, want %+v", got, explicit)
	}
	wantFallback := []driver.CompositionClause{
		{Range: driver.TextRange{Start: 0, End: 2}, Underline: driver.CompositionUnderlineSolid, Thick: true},
		{Range: driver.TextRange{Start: 2, End: 4}, Underline: driver.CompositionUnderlineSolid},
	}
	if got := resolveMarkedClauses(nil, sel, 4); !slices.Equal(got, wantFallback) {
		t.Fatalf("fallback clauses = %+v, want %+v", got, wantFallback)
	}
	if got := resolveMarkedClauses(nil, &driver.TextRange{Start: 4, End: 4}, 4); got != nil {
		t.Fatalf("collapsed caret fallback = %+v, want nil", got)
	}
}
