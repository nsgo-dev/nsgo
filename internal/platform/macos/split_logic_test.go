package macos

import "testing"

func TestSplitCollapseVisibilityRoundTrip(t *testing.T) {
	for _, triple := range []bool{false, true} {
		for _, v := range []int{splitAll, splitDouble, splitDetailOnly} {
			sCol, cCol := splitCollapseForVisibility(v, triple)
			got := splitVisibilityFromCollapse(sCol, cCol, triple)
			want := v
			if !triple && v == splitDouble {
				want = splitAll
			}
			if got != want {
				t.Errorf("triple=%v vis=%d -> collapsed=(%v,%v) -> %d, want %d", triple, v, sCol, cCol, got, want)
			}
		}
	}
	// If sidebar is shown while content is collapsed in a 3-column split,
	// visibility maps to AllColumns so the caller uncollapses content too.
	if got := splitVisibilityFromCollapse(false, true, true); got != splitAll {
		t.Errorf("sidebar open + content collapsed -> %d, want splitAll", got)
	}
}

func TestSplitToggleVisibility(t *testing.T) {
	v, s, c := splitToggleVisibility(false, false)
	if v != splitDetailOnly || !s || c {
		t.Errorf("hide double: got (%d, %v, %v)", v, s, c)
	}
	v, s, c = splitToggleVisibility(false, true)
	if v != splitDouble || !s || c {
		t.Errorf("hide triple: got (%d, %v, %v)", v, s, c)
	}
	v, s, c = splitToggleVisibility(true, true)
	if v != splitAll || s || c {
		t.Errorf("show triple: got (%d, %v, %v)", v, s, c)
	}
}

func TestSplitCompactColumns(t *testing.T) {
	if got := splitCompactColumn(splitAll, true); got != 0 {
		t.Errorf("all triple: got %d, want 0", got)
	}
	if got := splitCompactColumn(splitDouble, true); got != 1 {
		t.Errorf("double triple: got %d, want 1", got)
	}
	if got := splitCompactColumn(splitDouble, false); got != 0 {
		t.Errorf("double two: got %d, want 0", got)
	}
	if got := splitCompactColumn(splitDetailOnly, true); got != 2 {
		t.Errorf("detailOnly: got %d, want 2", got)
	}
	if prev, ok := splitCompactPrevColumn(2, true); !ok || prev != 1 {
		t.Errorf("prev(2, true) = (%d, %v), want (1, true)", prev, ok)
	}
	if prev, ok := splitCompactPrevColumn(2, false); !ok || prev != 0 {
		t.Errorf("prev(2, false) = (%d, %v), want (0, true)", prev, ok)
	}
	if prev, ok := splitCompactPrevColumn(1, true); !ok || prev != 0 {
		t.Errorf("prev(1, true) = (%d, %v), want (0, true)", prev, ok)
	}
	if _, ok := splitCompactPrevColumn(0, true); ok {
		t.Error("prev(0, true) should be false")
	}
}

func TestSplitColumnThickness(t *testing.T) {
	lo, ideal, hi := splitColumnThickness(nil, 144, 200)
	if lo != 144 || ideal != 200 || hi != splitItemUnspecified {
		t.Errorf("nil bounds: got (%v, %v, %v)", lo, ideal, hi)
	}
	lo, ideal, hi = splitColumnThickness([]float64{150, 250, 360}, 144, 200)
	if lo != 150 || ideal != 250 || hi != 360 {
		t.Errorf("explicit bounds: got (%v, %v, %v)", lo, ideal, hi)
	}
	// Narrow ideal with unset min lowers defaultMin so AppKit doesn't force wider.
	lo, ideal, hi = splitColumnThickness([]float64{0, 72, 0}, 200, 320)
	if lo != 72 || ideal != 72 || hi != splitItemUnspecified {
		t.Errorf("narrow ideal: got (%v, %v, %v)", lo, ideal, hi)
	}
	// Unset ideal clamps defaultIdeal into [min, max].
	lo, ideal, hi = splitColumnThickness([]float64{240, 0, 300}, 144, 200)
	if lo != 240 || ideal != 240 || hi != 300 {
		t.Errorf("default ideal clamped up: got (%v, %v, %v)", lo, ideal, hi)
	}
	lo, ideal, hi = splitColumnThickness([]float64{0, 0, 120}, 144, 200)
	if lo != 120 || ideal != 120 || hi != 120 {
		t.Errorf("low max clamps default min & ideal: got (%v, %v, %v)", lo, ideal, hi)
	}
}

func TestSplitDividerPositions(t *testing.T) {
	p0, p1, s0, s1 := splitDividerPositions(1000, 1, 220, 300, true, false, false, false)
	if !s0 || !s1 || p0 != 220 || p1 != 521 {
		t.Errorf("triple LTR: got (%v, %v, %v, %v), want (220, 521, true, true)", p0, p1, s0, s1)
	}
	p0, p1, s0, s1 = splitDividerPositions(1000, 1, 220, 300, true, true, false, false)
	if s0 || !s1 || p1 != 300 {
		t.Errorf("triple LTR sidebar collapsed: got (%v, %v, %v, %v), want (0, 300, false, true)", p0, p1, s0, s1)
	}
	p0, p1, s0, s1 = splitDividerPositions(1000, 1, 220, 300, false, false, false, true)
	if !s0 || s1 || p0 != 779 {
		t.Errorf("double RTL: got (%v, %v, %v, %v), want (779, 0, true, false)", p0, p1, s0, s1)
	}
}
