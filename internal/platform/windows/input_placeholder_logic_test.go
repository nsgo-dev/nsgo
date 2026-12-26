package windows

import "testing"

func TestPlaceholderLinesFitTheBox(t *testing.T) {
	for _, c := range []struct {
		height, lineHeight float32
		want               int
	}{
		{20, 20, 1},   // one-line composer: the second line ellipsizes, not peeks
		{39.6, 20, 2}, // whole lines in fractional points
		{30, 20, 1},   // half a line more is no line
		{10, 20, 1},   // shorter than a line still shows one
		{100, 0, 1},   // unknown line height
		{100.2, 20, 5},
	} {
		if got := placeholderLines(c.height, c.lineHeight); got != c.want {
			t.Errorf("placeholderLines(%v, %v) = %d, want %d", c.height, c.lineHeight, got, c.want)
		}
	}
}

func TestPlaceholderTrimHeightCapsAtMaxLines(t *testing.T) {
	lines := []float32{20, 20, 20, 20}
	if limit, trim := placeholderTrimHeight(lines, 2); !trim || limit != 40.01 {
		t.Errorf("placeholderTrimHeight(%v, 2) = %v, %v; want 40.01, true", lines, limit, trim)
	}
	if limit, trim := placeholderTrimHeight(lines, 4); trim || limit != 0 {
		t.Errorf("placeholderTrimHeight(%v, 4) = %v, %v; want 0, false", lines, limit, trim)
	}
	if limit, trim := placeholderTrimHeight(lines, 6); trim || limit != 0 {
		t.Errorf("placeholderTrimHeight(%v, 6) = %v, %v; want 0, false", lines, limit, trim)
	}
	grown := []float32{20, 24, 20}
	if limit, trim := placeholderTrimHeight(grown, 2); !trim || limit != 44.01 {
		t.Errorf("placeholderTrimHeight(%v, 2) = %v, %v; want 44.01, true", grown, limit, trim)
	}
	if limit, trim := placeholderTrimHeight(lines, 0); trim || limit != 0 {
		t.Errorf("placeholderTrimHeight(%v, 0) = %v, %v; want 0, false", lines, limit, trim)
	}
}
