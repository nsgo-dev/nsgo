package linux

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestIsPangoLineBreak(t *testing.T) {
	for _, r := range []rune{'\n', '\r', '\u2028', '\u2029'} {
		if !isPangoLineBreak(r) {
			t.Errorf("isPangoLineBreak(%U) = false, want true", r)
		}
	}
	// Pango treats NEL, vertical tab and form feed as ordinary content.
	for _, r := range []rune{'a', ' ', '\t', '\u0085', '\v', '\f'} {
		if isPangoLineBreak(r) {
			t.Errorf("isPangoLineBreak(%U) = true, want false", r)
		}
	}
}

func TestPangoContentEnd(t *testing.T) {
	if got := len("\u2028"); got != 3 {
		t.Fatalf("UTF-8 U+2028 is %d bytes, want 3", got)
	}
	cases := []struct {
		name       string
		text       string
		start, end int
		want       int
	}{
		{"empty", "", 0, 0, 0},
		{"line without a break", "ab", 0, 2, 2},
		{"LF", "ab\n", 0, 3, 2},
		{"CRLF", "ab\r\n", 0, 4, 2},
		{"CR", "ab\r", 0, 3, 2},
		{"U+2028", "ab\u2028", 0, 5, 2},
		{"U+2029", "ab\u2029", 0, 5, 2},
		{"multiple trailing breaks", "ab\n\r\n\u2028\u2029", 0, 11, 2},
		{"only breaks", "\n\r\u2028\u2029", 0, 8, 0},
		{"empty line", "\n", 0, 1, 0},
		{"NEL is content", "ab\u0085", 0, 4, 4},
		{"VT is content", "ab\v", 0, 3, 3},
		{"FF is content", "ab\f", 0, 3, 3},
		{"break after NEL", "ab\u0085\n", 0, 5, 4},
		{"NEL after break", "ab\n\u0085", 0, 5, 5},
		{"invalid byte is content", "ab\xff", 0, 3, 3},
		{"incomplete U+2028 is content", "ab\xe2\x80", 0, 4, 4},
		{"break after invalid byte", "ab\xff\n", 0, 4, 3},
		{"invalid byte after break", "ab\n\x80", 0, 4, 4},
		{"partial slice", "x\na\n", 1, 4, 3},
		{"break-only slice", "a\n\nb", 1, 2, 1},
		{"negative start", "ab\n", -2, 3, 2},
		{"past end", "ab\n", 0, 10, 2},
		{"reversed bounds", "ab\n", 3, 1, 3},
	}
	for _, tc := range cases {
		if got := pangoContentEnd(tc.text, tc.start, tc.end); got != tc.want {
			t.Errorf("%s: pangoContentEnd(%q, %d, %d) = %d, want %d", tc.name, tc.text, tc.start, tc.end, got, tc.want)
		}
	}
}

func TestPangoCaretLineContentEndInvariant(t *testing.T) {
	// Pango's raw lines for "ab\ncd\u2028ef": "ab", "cd\u2028", "ef".
	const text = "ab\ncd\u2028ef"
	raw := [][2]int{{0, 2}, {3, 8}, {8, 10}}
	lines := make(driver.CaretLayout, len(raw))
	for i, r := range raw {
		lines[i].Start = driver.UTF16Len(text[:r[0]])
		lines[i].End = driver.UTF16Len(text[:r[1]])
	}
	closePangoCaretLines(lines)
	for i, r := range raw {
		contentEnd := driver.UTF16Len(text[:pangoContentEnd(text, r[0], r[1])])
		if !(lines[i].Start <= contentEnd && contentEnd <= lines[i].End) {
			t.Errorf("line %d: Start %d <= contentEnd %d <= End %d is false", i, lines[i].Start, contentEnd, lines[i].End)
		}
	}
	checkCaretLineInvariants(t, lines)
	if got, want := []int{lines[0].End, lines[1].End, lines[2].End}, []int{3, 6, 8}; !slices.Equal(got, want) {
		t.Errorf("line ends = %v, want %v", got, want)
	}
}

func TestClosePangoCaretLinesMatchesHitTesting(t *testing.T) {
	clusters := func(start, end int) []driver.CaretCluster {
		cs := make([]driver.CaretCluster, 0, end-start)
		for i := start; i < end; i++ {
			x := driver.Points(i-start) * 10
			cs = append(cs, driver.CaretCluster{Start: i, End: i + 1, Left: x, Right: x + 10})
		}
		return cs
	}

	// A soft wrap shares its boundary, so HitTest at the end stays upstream.
	wrapped := driver.CaretLayout{
		{Start: 0, End: 2, Box: driver.Bounds{Size: driver.Size{Width: 20, Height: 10}}, Clusters: clusters(0, 2)},
		{Start: 2, End: 4, Box: driver.Bounds{Origin: driver.Point{Y: 10}, Size: driver.Size{Width: 20, Height: 10}}, Clusters: clusters(2, 4)},
	}
	closePangoCaretLines(wrapped)
	if wrapped[0].End != 2 {
		t.Fatalf("soft wrap End = %d, want 2", wrapped[0].End)
	}
	if c := wrapped.HitTest(driver.Point{X: 100, Y: 5}); c != (driver.Caret{Offset: 2, Affinity: driver.Upstream}) {
		t.Errorf("past wrapped line = %+v, want offset 2 upstream", c)
	}
	if r, _ := wrapped.CaretRect(driver.Caret{Offset: 2, Affinity: driver.Downstream}); r.Origin.Y != 10 {
		t.Errorf("downstream caret at soft wrap y = %v, want 10", r.Origin.Y)
	}

	// A paragraph delimiter closes the line's End, so a caret after the break
	// chooses the previous line only with upstream affinity.
	broke := driver.CaretLayout{
		{Start: 0, End: 2, Box: driver.Bounds{Size: driver.Size{Width: 20, Height: 10}}, Clusters: clusters(0, 2)},
		{Start: 3, End: 5, Box: driver.Bounds{Origin: driver.Point{Y: 10}, Size: driver.Size{Width: 20, Height: 10}}, Clusters: clusters(3, 5)},
	}
	closePangoCaretLines(broke)
	if broke[0].End != 3 {
		t.Fatalf("paragraph line End = %d, want 3", broke[0].End)
	}
	if c := broke.HitTest(driver.Point{X: 100, Y: 5}); c != (driver.Caret{Offset: 2}) {
		t.Errorf("past paragraph line = %+v, want offset 2 before the break", c)
	}
	if r, _ := broke.CaretRect(driver.Caret{Offset: 3, Affinity: driver.Upstream}); r.Origin.Y != 0 {
		t.Errorf("upstream caret at paragraph start y = %v, want 0", r.Origin.Y)
	}
	if r, _ := broke.CaretRect(driver.Caret{Offset: 3, Affinity: driver.Downstream}); r.Origin.Y != 10 {
		t.Errorf("downstream caret at paragraph start y = %v, want 10", r.Origin.Y)
	}
	checkCaretLineInvariants(t, wrapped)
	checkCaretLineInvariants(t, broke)
}

func checkCaretLineInvariants(t *testing.T, lines driver.CaretLayout) {
	t.Helper()
	for i, l := range lines {
		if l.Start > l.End {
			t.Errorf("line %d: Start %d > End %d", i, l.Start, l.End)
		}
		for _, c := range l.Clusters {
			if c.Start < l.Start || c.End > l.End || c.Start > c.End {
				t.Errorf("line %d cluster [%d,%d) outside [%d,%d]", i, c.Start, c.End, l.Start, l.End)
			}
		}
		if i+1 < len(lines) && l.End > lines[i+1].Start {
			t.Errorf("line %d ends at %d, overlapping line %d starting at %d", i, l.End, i+1, lines[i+1].Start)
		}
	}
}
