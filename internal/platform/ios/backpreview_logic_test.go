package ios

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBackPreviewEdgeAndDirection(t *testing.T) {
	if got := backPreviewEdge(false); got != backPreviewRectEdgeLeft {
		t.Fatalf("LTR edge = %d, want %d", got, backPreviewRectEdgeLeft)
	}
	if got := backPreviewEdge(true); got != backPreviewRectEdgeRight {
		t.Fatalf("RTL edge = %d, want %d", got, backPreviewRectEdgeRight)
	}
	if got := backPreviewDirection(false); got != 1 {
		t.Fatalf("LTR direction = %v, want 1", got)
	}
	if got := backPreviewDirection(true); got != -1 {
		t.Fatalf("RTL direction = %v, want -1", got)
	}
	// Leading-edge touch band: left [0, 28] in LTR, right [width-28, width] in RTL.
	if !backPreviewTouchAtEdge(0, 390, false) || !backPreviewTouchAtEdge(28, 390, false) {
		t.Fatal("LTR leading-edge touch rejected")
	}
	if backPreviewTouchAtEdge(29, 390, false) || backPreviewTouchAtEdge(388, 390, false) {
		t.Fatal("LTR non-edge touch accepted")
	}
	if !backPreviewTouchAtEdge(390, 390, true) || !backPreviewTouchAtEdge(362, 390, true) {
		t.Fatal("RTL leading-edge touch rejected")
	}
	if backPreviewTouchAtEdge(361, 390, true) || backPreviewTouchAtEdge(2, 390, true) {
		t.Fatal("RTL non-edge touch accepted")
	}
	if backPreviewTouchAtEdge(5, 0, false) || backPreviewTouchAtEdge(math.NaN(), 390, false) {
		t.Fatal("degenerate width or NaN accepted")
	}
}

func TestBackPreviewShouldBeginDrag(t *testing.T) {
	cases := []struct {
		name           string
		dx, dy, vx, vy float64
		rtl            bool
		want           bool
	}{
		{"ltr inward horizontal", 12, 3, 0, 0, false, true},
		{"ltr outward horizontal", -12, 0, 0, 0, false, false},
		{"ltr vertical scroll", 4, 20, 0, 0, false, false},
		{"ltr zero translation falls back to inward velocity", 0, 0, 150, 20, false, true},
		{"ltr zero translation falls back to vertical velocity", 0, 0, 10, 150, false, false},
		{"ltr zero translation and velocity permits edge recognizer", 0, 0, 0, 0, false, true},
		{"rtl inward horizontal", -14, 4, 0, 0, true, true},
		{"rtl outward horizontal", 14, 0, 0, 0, true, false},
		{"rtl vertical scroll", -3, -18, 0, 0, true, false},
		{"rtl zero translation falls back to inward velocity", 0, 0, -200, 15, true, true},
	}
	for _, tc := range cases {
		if got := backPreviewShouldBeginDrag(tc.dx, tc.dy, tc.vx, tc.vy, tc.rtl); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBackPreviewProgress(t *testing.T) {
	cases := []struct {
		name  string
		tx, w float64
		rtl   bool
		want  float64
	}{
		{"ltr midpoint", 195, 390, false, 0.5},
		{"ltr negative clamps to 0", -40, 390, false, 0},
		{"ltr overflow clamps to 1", 500, 390, false, 1},
		{"rtl midpoint", -195, 390, true, 0.5},
		{"rtl positive clamps to 0", 40, 390, true, 0},
		{"rtl overflow clamps to 1", -500, 390, true, 1},
		{"zero width returns 0", 100, 0, false, 0},
		{"NaN tx returns 0", math.NaN(), 390, false, 0},
	}
	for _, tc := range cases {
		got := backPreviewProgress(tc.tx, tc.w, tc.rtl)
		if math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBackPreviewShouldCommit(t *testing.T) {
	cases := []struct {
		name      string
		cancelled bool
		progress  float64
		vx        float64
		rtl       bool
		want      bool
	}{
		{"cancelled always aborts even past threshold", true, 0.9, 1200, false, false},
		{"ltr slow below threshold cancels", false, 0.49, 0, false, false},
		{"ltr slow at threshold commits", false, 0.50, 0, false, true},
		{"ltr fast inward flick commits below halfway", false, 0.20, 650, false, true},
		{"ltr fast inward flick at zero progress does not misfire", false, 0, 900, false, false},
		{"ltr fast backward flick cancels past halfway", false, 0.70, -600, false, false},
		{"rtl slow below threshold cancels", false, 0.45, 0, true, false},
		{"rtl slow past threshold commits", false, 0.55, 0, true, true},
		{"rtl fast inward flick commits", false, 0.18, -700, true, true},
		{"rtl fast backward flick cancels", false, 0.75, 650, true, false},
	}
	for _, tc := range cases {
		if got := backPreviewShouldCommit(tc.cancelled, tc.progress, tc.vx, tc.rtl); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBackPreviewVisualAt(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-4 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}

	// LTR with pre-offset uncovered layer (-120pt) and scrim (0.4), no app shadow.
	v := backPreviewVisualAt(0.5, 400, false, 0, -120, 0.4, false)
	near("ltr movingX@0.5", v.MovingX, 200)
	near("ltr uncoveredX@0.5", v.UncoveredX, -60)
	near("ltr scrim@0.5", float64(v.ScrimOpacity), 0.2)
	near("ltr shadow@0.5", float64(v.ShadowOpacity), backPreviewShadowOpacity*0.5)
	near("ltr shadowOffsetX", v.ShadowOffsetX, -backPreviewShadowOffset)
	near("ltr shadowRadius", v.ShadowRadius, backPreviewShadowRadius)

	// Completed state lands moving at full width, uncovered at 0, scrim & shadow at 0.
	end := backPreviewVisualAt(1, 400, false, 0, -120, 0.4, false)
	near("ltr movingX@1", end.MovingX, 400)
	near("ltr uncoveredX@1", end.UncoveredX, 0)
	near("ltr scrim@1", float64(end.ScrimOpacity), 0)
	near("ltr shadow@1", float64(end.ShadowOpacity), 0)

	// Unshifted uncovered layer (baseX == 0) gets 30% iOS parallax toward leading edge.
	parLTR := backPreviewVisualAt(0.5, 400, false, 0, 0, 0.5, true)
	near("ltr parallax uncoveredX@0.5", parLTR.UncoveredX, -60)
	near("existing shadow preserved (no override)", float64(parLTR.ShadowOpacity), 0)

	// RTL slides moving negatively, parallax from right (+30% -> 0), shadow on right edge (+3).
	parRTL := backPreviewVisualAt(0.25, 400, true, 0, 0, 0.8, false)
	near("rtl movingX@0.25", parRTL.MovingX, -100)
	near("rtl parallax uncoveredX@0.25", parRTL.UncoveredX, 90)
	near("rtl scrim@0.25", float64(parRTL.ScrimOpacity), 0.6)
	near("rtl shadowOffsetX", parRTL.ShadowOffsetX, backPreviewShadowOffset)
}

func TestBackPreviewSettle(t *testing.T) {
	// Commit settle from 0.4 -> 1.0 uses bounded duration and eases out monotonically.
	st := newBackPreviewSettle(0.4, true, false, 100*time.Millisecond)
	if !st.Active || !st.Commit || st.To != 1 {
		t.Fatalf("unexpected commit settle: %+v", st)
	}
	if st.Duration < backPreviewMinSettle || st.Duration > backPreviewMaxSettle {
		t.Fatalf("duration %v outside [%v, %v]", st.Duration, backPreviewMinSettle, backPreviewMaxSettle)
	}
	p0, done0 := st.at(st.Start)
	pMid, doneMid := st.at(st.Start + st.Duration/2)
	pEnd, doneEnd := st.at(st.Start + st.Duration)
	if done0 || doneMid || !doneEnd {
		t.Fatalf("done flags = (%v, %v, %v), want (false, false, true)", done0, doneMid, doneEnd)
	}
	if !(p0 < pMid && pMid < pEnd) || math.Abs(pEnd-1) > 1e-6 {
		t.Fatalf("non-monotonic commit curve: %v -> %v -> %v", p0, pMid, pEnd)
	}
	// Cubic ease-out at t=0.5 has progressed 87.5% of the remaining distance.
	wantMid := 0.4 + 0.6*0.875
	if math.Abs(pMid-wantMid) > 1e-6 {
		t.Fatalf("midpoint = %v, want %v", pMid, wantMid)
	}

	// Cancel settle from 0.3 -> 0.0.
	cn := newBackPreviewSettle(0.3, false, false, 0)
	if cn.Commit || cn.To != 0 || cn.Duration != backPreviewMinSettle {
		t.Fatalf("cancel settle = %+v, want To=0 Duration=%v", cn, backPreviewMinSettle)
	}
	if p, done := cn.at(cn.Duration); !done || p != 0 {
		t.Fatalf("cancel end = (%v, %v), want (0, true)", p, done)
	}

	// Reduced motion finishes immediately without display-link ticks.
	rm := newBackPreviewSettle(0.3, true, true, 50*time.Millisecond)
	if rm.Duration != 0 {
		t.Fatalf("reduced motion duration = %v, want 0", rm.Duration)
	}
	if p, done := rm.at(50 * time.Millisecond); !done || p != 1 {
		t.Fatalf("reduced motion at start = (%v, %v), want (1, true)", p, done)
	}
}

func TestIsBackPreviewItem(t *testing.T) {
	if !isBackPreviewItem(driver.MountItem{Kind: driver.ItemBackPreview, ID: 5, Uncovered: 3, Scrim: 4}) {
		t.Fatal("valid layer preview item rejected")
	}
	if !isBackPreviewItem(driver.MountItem{Kind: driver.ItemBackPreview, ID: 5, Uncovered: 3}) {
		t.Fatal("valid layer preview without scrim rejected")
	}
	for _, bad := range []driver.MountItem{
		{Kind: driver.ItemBackPreview, ID: 5, Uncovered: 0}, // stack screen
		{Kind: driver.ItemBackPreview, ID: 0, Uncovered: 0, Count: 9},
		{Kind: driver.ItemBackPreview, ID: 5, Uncovered: 5},
		{Kind: driver.ItemHistory, ID: 5, Uncovered: 3},
	} {
		if isBackPreviewItem(bad) {
			t.Errorf("isBackPreviewItem(%+v) = true, want false", bad)
		}
	}
}
