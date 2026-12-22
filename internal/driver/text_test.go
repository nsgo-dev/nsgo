package driver

import (
	"math"
	"slices"
	"testing"
	"unicode/utf8"
)

func TestDecorationDashes(t *testing.T) {
	for _, w := range []float64{1, 5, 6, 7, 8, 9, 10, 12, 13, 17, 139, 140, 250.5} {
		d, g := DecorationDashes(w, 1)
		if w <= 6 {
			if d != w || g != 0 {
				t.Errorf("width %v: expected a solid stroke, got %v + %v", w, d, g)
			}
			continue
		}
		if d != 3 || g <= 0 {
			t.Fatalf("width %v: dash=%v gap=%v", w, d, g)
		}
		n := int((w+g)/(d+g) + 0.5)
		if diff := float64(n)*d + float64(n-1)*g - w; diff < -1e-7 || diff > 1e-7 {
			t.Errorf("width %v ended %v points off", w, diff)
		}
	}
}
func TestDecorationStrokes(t *testing.T) {
	type piece struct {
		key         int
		left, right float64
	}
	strokes := func(pieces []piece) [][3]float64 {
		var out [][3]float64
		DecorationStrokes(pieces,
			func(p piece) (int, float64, float64) { return p.key, p.left, p.right },
			func(run []piece, left, right float64) { out = append(out, [3]float64{float64(len(run)), left, right}) })
		return out
	}
	check := func(name string, pieces []piece, want [][3]float64) {
		t.Helper()
		got := strokes(pieces)
		if !slices.EqualFunc(got, want, func(a, b [3]float64) bool { return a == b }) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	// Span 1 in two fonts, span 2, then span 1 again past a gap (on
	// the other side of a right-to-left word) in two runs a rounding
	// apart.
	check("pieces", []piece{{1, 0, 20}, {1, 20, 35.5}, {2, 35.5, 50}, {1, 60, 70}, {1, 70.2, 80}},
		[][3]float64{{2, 0, 35.5}, {1, 35.5, 50}, {2, 60, 80}})
	// Right to left: the runs come from the right.
	check("right to left", []piece{{1, 30, 50}, {1, 10, 30}, {1, 0, 9}},
		[][3]float64{{2, 10, 50}, {1, 0, 9}})
	check("empty", nil, nil)
}

func TestUnderlineTop(t *testing.T) {
	style := TextStyle{}
	if got := style.UnderlineTop(1, 1, 4); got != 5 {
		t.Errorf("top=%v, want 5", got)
	}
	if got := style.UnderlineTop(8, 1, 4); got != 8 {
		t.Errorf("low underline moved up to %v", got)
	}
	// Sub-1pt thickness preserves at least 1pt gap plus 1pt wave/zigzag amplitude.
	for _, ds := range []TextDecorationStyle{DecorationWavy, DecorationZigzag} {
		ws := TextStyle{DecorationStyle: ds}
		if got := ws.UnderlineTop(1, 0.7, 4); got != 6 {
			t.Errorf("style %v sub-1pt top=%v, want 6", ds, got)
		}
		if got := ws.UnderlineTop(1, 2, 4); got != 8 {
			t.Errorf("style %v thick top=%v, want 8", ds, got)
		}
	}
	style.UnderlineOffset = Pt(-1)
	if got := style.UnderlineTop(1, 2, 5); got != -1 {
		t.Errorf("explicit offset moved to %v", got)
	}
}

func TestDecorationWaveMetrics(t *testing.T) {
	for _, tc := range []struct {
		style             TextDecorationStyle
		t, wantAmp, wantS float64
	}{
		{DecorationWavy, 0.65, 1, 3},
		{DecorationWavy, 1, 1, 3},
		{DecorationWavy, 2.5, 2.5, 7.5},
		{DecorationZigzag, 0.65, 1, 2},
		{DecorationZigzag, 1, 1, 2},
		{DecorationZigzag, 2.5, 2.5, 5},
		{DecorationSolid, 1, 0, 0},
	} {
		amp, step := DecorationWaveMetrics(tc.style, tc.t)
		if amp != tc.wantAmp || step != tc.wantS {
			t.Errorf("DecorationWaveMetrics(%v, %v) = (%v, %v), want (%v, %v)", tc.style, tc.t, amp, step, tc.wantAmp, tc.wantS)
		}
	}
}

func TestDecorationWavySegmentsClipping(t *testing.T) {
	if segs := DecorationWavySegments(10, 10, 5, 1); len(segs) != 0 {
		t.Fatalf("empty range produced %d segments", len(segs))
	}
	// Sub-1pt thickness and partial trailing segments (< step/2, == step/2, > step/2) never overshoot x1.
	for _, thick := range []float64{0.65, 1, 2.5} {
		amp, step := DecorationWaveMetrics(DecorationWavy, thick)
		for _, w := range []float64{0.4, step * 0.25, step * 0.5, step * 0.75, step, step*2 + step*0.2, step*3 + step*0.6} {
			x0, x1, y := 10.0, 10.0+w, 20.0
			segs := DecorationWavySegments(x0, x1, y, thick)
			if len(segs) == 0 {
				t.Fatalf("t=%v w=%v produced no segments", thick, w)
			}
			prevX := x0
			for i, s := range segs {
				if s.CX < prevX-1e-9 || s.CX > x1+1e-9 {
					t.Errorf("t=%v w=%v seg %d CX=%v outside [%v, %v]", thick, w, i, s.CX, prevX, x1)
				}
				if s.X < prevX-1e-9 || s.X > x1+1e-9 {
					t.Errorf("t=%v w=%v seg %d X=%v outside [%v, %v]", thick, w, i, s.X, prevX, x1)
				}
				if math.Abs(s.Y-y) > amp+1e-9 {
					t.Errorf("t=%v w=%v seg %d Y=%v exceeds amp %v around %v", thick, w, i, s.Y, amp, y)
				}
				prevX = s.X
			}
			last := segs[len(segs)-1]
			if last.X != x1 {
				t.Errorf("t=%v w=%v final X=%v, want exact %v", thick, w, last.X, x1)
			}
		}
		// Half a wave (w == step/2) must end right at the peak (y - amp) with horizontal tangent (CY == Y).
		segs := DecorationWavySegments(0, step/2, 10, thick)
		if len(segs) != 1 || math.Abs(segs[0].Y-(10-amp)) > 1e-9 || math.Abs(segs[0].CY-segs[0].Y) > 1e-9 {
			t.Errorf("t=%v half-wave segs = %+v, want peak at y=%v with CY==Y", thick, segs, 10-amp)
		}
	}
}

func TestDecorationZigzagPoints(t *testing.T) {
	if pts := DecorationZigzagPoints(5, 5, 10, 1); len(pts) != 0 {
		t.Fatalf("empty range produced %d points", len(pts))
	}
	for _, thick := range []float64{0.65, 1, 2} {
		amp, _ := DecorationWaveMetrics(DecorationZigzag, thick)
		for _, w := range []float64{0.3, amp * 0.5, amp, 2 * amp, 3 * amp, 4 * amp, 4.7 * amp, 15.2} {
			x0, x1, y := 4.0, 4.0+w, 12.0
			pts := DecorationZigzagPoints(x0, x1, y, thick)
			if len(pts) < 2 {
				t.Fatalf("t=%v w=%v produced %d points", thick, w, len(pts))
			}
			if pts[0] != [2]float64{x0, y} {
				t.Errorf("t=%v w=%v start = %v, want {%v, %v}", thick, w, pts[0], x0, y)
			}
			if last := pts[len(pts)-1]; last[0] != x1 {
				t.Errorf("t=%v w=%v end X = %v, want exact %v", thick, w, last[0], x1)
			}
			for i := 1; i < len(pts); i++ {
				dx := pts[i][0] - pts[i-1][0]
				dy := pts[i][1] - pts[i-1][1]
				if dx <= 0 {
					t.Errorf("t=%v w=%v non-increasing x at %d: %v -> %v", thick, w, i, pts[i-1][0], pts[i][0])
				}
				if math.Abs(math.Abs(dy/dx)-1) > 1e-9 {
					t.Errorf("t=%v w=%v seg %d slope = %v, want ±1 (45°)", thick, w, i, dy/dx)
				}
				if pts[i][0] > x1+1e-9 || pts[i][1] < y-amp-1e-9 || pts[i][1] > y+amp+1e-9 {
					t.Errorf("t=%v w=%v pt %d = %v out of bounds", thick, w, i, pts[i])
				}
			}
		}
	}
}

func TestTextBackgroundVerticalBounds(t *testing.T) {
	for _, tc := range []struct {
		name        string
		top, bottom Length
		wantTop     Points
		wantBottom  Points
	}{
		{name: "full", wantBottom: 20},
		{name: "mixed", top: Pct(60), bottom: Pt(2), wantTop: 12, wantBottom: 18},
		{name: "negative", top: Pt(-2), bottom: Pct(-10), wantBottom: 20},
		{name: "overlap", top: Pct(60), bottom: Pct(40), wantTop: 12, wantBottom: 12},
		{name: "outside", top: Pt(25), bottom: Pct(110), wantTop: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bg := TextBackground{Top: tc.top, Bottom: tc.bottom}
			top, bottom := bg.VerticalBounds(20)
			if top != tc.wantTop || bottom != tc.wantBottom {
				t.Errorf("bounds = (%v, %v), want (%v, %v)", top, bottom, tc.wantTop, tc.wantBottom)
			}
		})
	}
}

func TestKeepAllLanguageAndWords(t *testing.T) {
	for _, tc := range []struct {
		lang string
		keep bool
		want string
	}{
		{"", false, ""},
		{"en-US", false, "en-US"},
		{"ja", false, "ja"},
		{"zh-Hans", false, "zh-Hans"},
		{"kok", false, "kok"},
		{"ko", true, "ko-u-lw-keepall"},
		{"KO", true, "KO-u-lw-keepall"},
		{"ko-KR", true, "ko-KR-u-lw-keepall"},
		{"ko_KR", true, "ko-KR-u-lw-keepall"},
		{"ko-Kore-KR", true, "ko-Kore-KR-u-lw-keepall"},
		{"ko-u-ca-gregory", true, "ko-u-ca-gregory-lw-keepall"},
		{"ko-u-lw-normal", true, "ko-u-lw-normal"},
		{"ko-x-custom", true, "ko-u-lw-keepall-x-custom"},
		{"ko-KR-t-en-x-custom", true, "ko-KR-t-en-u-lw-keepall-x-custom"},
	} {
		if got := KeepAllWords(tc.lang); got != tc.keep {
			t.Errorf("KeepAllWords(%q) = %v, want %v", tc.lang, got, tc.keep)
		}
		if got := KeepAllLanguage(tc.lang); got != tc.want {
			t.Errorf("KeepAllLanguage(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
}

func TestKeepAllWordRanges(t *testing.T) {
	words := func(s string) []string {
		var out []string
		for _, r := range KeepAllWordRanges(s) {
			out = append(out, s[r[0]:r[1]])
		}
		return out
	}
	for _, tc := range []struct {
		text string
		want []string
	}{
		{"hello world", nil},
		{"가", nil},
		{"안녕하세요 반갑습니다 세계입니다", []string{"안녕하세요", "반갑습니다", "세계입니다"}},
		{"NSGo에서 100원입니다", []string{"NSGo에서", "100원입니다"}},
		{"안녕, 세계!", []string{"안녕", "세계"}},
		{"한글-테스트", []string{"한글", "테스트"}},
		{"한국어" + string(AttachmentRune) + "테스트", []string{"한국어", "테스트"}},
	} {
		if got := words(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("KeepAllWordRanges(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestCutToFitKeepsWhatFits(t *testing.T) {
	fits := func(t *AttributedText) bool { return utf8.RuneCountInString(t.Text) <= 6 }
	for _, tc := range []struct {
		mode EllipsizeMode
		want string
	}{
		{EllipsizeHead, "…fghij"},
		{EllipsizeMiddle, "abc…ij"},
	} {
		text := AttributedText{Text: "abcdefghij", MaxLines: 1, Ellipsize: tc.mode}
		if got := text.CutToFit(fits).Text; got != tc.want {
			t.Errorf("%v: %q, want %q", tc.mode, got, tc.want)
		}
	}
}
