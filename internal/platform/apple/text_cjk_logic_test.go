package apple

import (
	"math"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func taggedSubstrings(text, lang string) []string {
	u16 := utf16.Encode([]rune(text))
	ranges := cjkLanguageRanges(text, lang)
	out := make([]string, len(ranges))
	for i, r := range ranges {
		out[i] = string(utf16.Decode(u16[r[0]:r[1]]))
	}
	return out
}

func TestCJKLanguageRangesStopAtHardBreaks(t *testing.T) {
	for _, lang := range []string{"en", "zh", "ja", "ko"} {
		if got := taggedSubstrings("a中\n\n\n\u200b", lang); !slices.Equal(got, []string{"中"}) {
			t.Fatalf("%s: got %q, want [\"中\"]", lang, got)
		}
		if got := taggedSubstrings("a中\n\n\n文。", lang); !slices.Equal(got, []string{"中", "文。"}) {
			t.Fatalf("%s: got %q, want [\"中\", \"文。\"]", lang, got)
		}
		for _, sep := range []string{"\r", "\r\n", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
			text := "a𠀀" + sep + "中"
			if got := taggedSubstrings(text, lang); !slices.Equal(got, []string{"𠀀", "中"}) {
				t.Fatalf("%s sep %q: got %q, want [\"𠀀\", \"中\"]", lang, sep, got)
			}
		}
	}
	// Variation selectors stay with their Han character.
	if got := taggedSubstrings("葛\U000E0100 a", "ja"); !slices.Equal(got, []string{"葛\U000E0100 "}) {
		t.Fatalf("variation selector: got %q", got)
	}
	// Korean text keeps adjacent space before Latin.
	if got := taggedSubstrings("한국어 text", "ko"); !slices.Equal(got, []string{"한국어 "}) {
		t.Fatalf("korean: got %q", got)
	}
	// Non-CJK/en languages tag the whole string.
	if got := taggedSubstrings("Bonjour\nmonde", "fr"); !slices.Equal(got, []string{"Bonjour\nmonde"}) {
		t.Fatalf("fr: got %q", got)
	}
}

func TestNearNaturalLineHeightFixedTopsAndPlacedAscent(t *testing.T) {
	if !isNearNaturalLineHeight(12.57, 2.74, 16.0) {
		t.Fatal("13pt/16pt should match natural rounded line height")
	}
	if isNearNaturalLineHeight(12.57, 2.74, 15.0) || isNearNaturalLineHeight(12.57, 2.74, 16.5) || isNearNaturalLineHeight(12.57, 2.74, 0) {
		t.Fatal("non-matching line heights should return false")
	}

	// placedLineAscent distinguishes expanded and natural-fast-path lines.
	if got := placedLineAscent(16.0, 6.75, 0, 23.0, 7.0, 22.75); got != 16.0 {
		t.Fatalf("expanded = %v, want 16", got)
	}
	if got := placedLineAscent(11.18, 1.82, 0, 15.0, 2.0, 16.0); got != 13.0 {
		t.Fatalf("natural CJK = %v, want 13", got)
	}
	if got := placedLineAscent(21.27, 4.64, 0, 26.0, 5.0, 26.0); got != 21.0 {
		t.Fatalf("natural 22/26 = %v, want 21", got)
	}

	// Uniform fixed line height.
	tops := fixedLineTops(63.0, 16.0, 16.0, []float64{50, 34, 18, 2}, [][3]float64{
		{12.57, 2.74, 0}, {12.57, 2.74, 0}, {12.57, 2.74, 0}, {11.18, 1.82, 0},
	})
	if !slices.Equal(tops, []float64{63, 47, 31, 15}) {
		t.Fatalf("uniform tops = %v", tops)
	}

	// 13/16 with 20.5pt attachment on line 0 and ASCII on line 1.
	tops = fixedLineTops(36.0, 16.0, 20.5, []float64{20, 3}, [][3]float64{
		{16.4, 4.1, 0}, {12.57, 2.74, 0},
	})
	if !slices.Equal(tops, []float64{36, 16}) {
		t.Fatalf("attachment tops = %v, want [36 16]", tops)
	}

	// 22/26 with 30pt span on line 0 and pure CJK on line 1.
	tops = fixedLineTops(60.0, 26.0, 36.0, []float64{31, 4}, [][3]float64{
		{29.004, 6.328, 0}, {18.919, 3.081, 0},
	})
	if !slices.Equal(tops, []float64{60, 25}) {
		t.Fatalf("30pt+CJK tops = %v, want [60 25]", tops)
	}

	// Clamped fractional MaximumLineHeight (30.2).
	tops = fixedLineTops(56.0, 26.0, 30.2, []float64{31, 4.8}, [][3]float64{
		{25.0, 5.2, 0}, {21.27, 4.64, 0},
	})
	if math.Abs(tops[1]-25.8) > 1e-6 {
		t.Fatalf("clamped tops = %v, want tops[1]=25.8", tops)
	}
}

func TestShouldApplyWeightAxis(t *testing.T) {
	for _, kind := range []driver.FamilyKind{driver.FamilySystem, driver.FamilyMonospace, driver.FamilySerif, driver.FamilyRounded} {
		for _, w := range []driver.FontWeight{100, 200, 300, 400, 500, 600, 700, 800, 900} {
			if shouldApplyWeightAxis(kind, w) {
				t.Fatalf("generic kind %v standard weight %d must not rewrite wght axis", kind, w)
			}
		}
		for _, w := range []driver.FontWeight{450, 550} {
			if !shouldApplyWeightAxis(kind, w) {
				t.Fatalf("generic kind %v intermediate weight %d should apply wght axis", kind, w)
			}
		}
	}
	for _, w := range []driver.FontWeight{100, 400, 450, 500, 700, 900} {
		if !shouldApplyWeightAxis(driver.FamilyNamed, w) {
			t.Fatalf("named family weight %d should apply wght axis", w)
		}
	}
}
