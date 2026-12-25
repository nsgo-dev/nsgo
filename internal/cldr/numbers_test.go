package cldr

import (
	"math"
	"testing"
)

func TestFormatNumberSignDisplay(t *testing.T) {
	negZero := math.Copysign(0, -1)
	for _, c := range []struct {
		locale string
		n      float64
		o      NumberOptions
		want   string
	}{
		// SignAuto (default)
		{"en", 5, NumberOptions{}, "5"},
		{"en", -5, NumberOptions{}, "-5"},
		{"en", 0, NumberOptions{}, "0"},
		{"en", negZero, NumberOptions{}, "0"},
		{"en", -0.0001, NumberOptions{}, "0"},
		{"en", math.Inf(1), NumberOptions{}, "∞"},
		{"en", math.Inf(-1), NumberOptions{}, "-∞"},
		{"en", math.NaN(), NumberOptions{}, "NaN"},

		// SignAlways
		{"en", 5, NumberOptions{SignDisplay: SignAlways}, "+5"},
		{"en", -5, NumberOptions{SignDisplay: SignAlways}, "-5"},
		{"en", 0, NumberOptions{SignDisplay: SignAlways}, "+0"},
		{"en", negZero, NumberOptions{SignDisplay: SignAlways}, "-0"},
		{"en", -0.0001, NumberOptions{SignDisplay: SignAlways}, "-0"},
		{"en", math.Inf(1), NumberOptions{SignDisplay: SignAlways}, "+∞"},
		{"en", math.Inf(-1), NumberOptions{SignDisplay: SignAlways}, "-∞"},
		{"en", math.NaN(), NumberOptions{SignDisplay: SignAlways}, "+NaN"},

		// SignExceptZero: NaN and zero (including -0 and values rounding to 0) are unsigned; ±Inf keep signs.
		{"en", 5, NumberOptions{SignDisplay: SignExceptZero}, "+5"},
		{"en", -5, NumberOptions{SignDisplay: SignExceptZero}, "-5"},
		{"en", 0, NumberOptions{SignDisplay: SignExceptZero}, "0"},
		{"en", negZero, NumberOptions{SignDisplay: SignExceptZero}, "0"},
		{"en", -0.0001, NumberOptions{SignDisplay: SignExceptZero}, "0"},
		{"en", 0.0001, NumberOptions{SignDisplay: SignExceptZero}, "0"},
		{"en", math.Inf(1), NumberOptions{SignDisplay: SignExceptZero}, "+∞"},
		{"en", math.Inf(-1), NumberOptions{SignDisplay: SignExceptZero}, "-∞"},
		{"en", math.NaN(), NumberOptions{SignDisplay: SignExceptZero}, "NaN"},

		// SignNever
		{"en", 5, NumberOptions{SignDisplay: SignNever}, "5"},
		{"en", -5, NumberOptions{SignDisplay: SignNever}, "5"},
		{"en", negZero, NumberOptions{SignDisplay: SignNever}, "0"},
		{"en", math.Inf(-1), NumberOptions{SignDisplay: SignNever}, "∞"},
		{"en", math.NaN(), NumberOptions{SignDisplay: SignNever}, "NaN"},

		// Locale-specific plus/minus signs and percent placement
		{"sv", -5, NumberOptions{SignDisplay: SignAlways}, "−5"},
		{"sv", 5, NumberOptions{SignDisplay: SignAlways}, "+5"},
		{"sv", negZero, NumberOptions{SignDisplay: SignAlways}, "−0"},
		{"ar", 5, NumberOptions{SignDisplay: SignAlways}, "\u200e+5"},
		{"ar", math.NaN(), NumberOptions{SignDisplay: SignAlways}, "\u200e+ليس\u00a0رقمًا"},
		{"ar", math.NaN(), NumberOptions{SignDisplay: SignExceptZero}, "ليس\u00a0رقمًا"},
		{"ar-EG", 5, NumberOptions{SignDisplay: SignExceptZero}, "\u061c+٥"},
		{"ar-EG", 0.25, NumberOptions{Percent: true, SignDisplay: SignAlways}, "\u061c+٢٥٪\u061c"},
		{"tr", 0.25, NumberOptions{Percent: true, SignDisplay: SignAlways}, "+%25"},
		{"tr", -0.25, NumberOptions{Percent: true, SignDisplay: SignNever}, "%25"},
		{"de", 0.25, NumberOptions{Percent: true, SignDisplay: SignExceptZero}, "+25\u00a0%"},
		{"zh-Hans", math.NaN(), NumberOptions{SignDisplay: SignAlways}, "+NaN"},
		{"zh-Hant", math.NaN(), NumberOptions{SignDisplay: SignAlways}, "+非數值"},
		{"zh-Hant", math.NaN(), NumberOptions{SignDisplay: SignExceptZero}, "非數值"},
	} {
		if got := FormatNumber(c.locale, c.n, c.o); got != c.want {
			t.Errorf("FormatNumber(%q, %v, %+v) = %q, want %q", c.locale, c.n, c.o, got, c.want)
		}
	}
}

func TestFormatNumberSignificantAndRoundingPriority(t *testing.T) {
	negZero := math.Copysign(0, -1)
	both := func(minF, maxF, minS, maxS int, prio RoundingPriority) NumberOptions {
		return NumberOptions{
			MinFraction:      minF,
			MaxFraction:      maxF,
			MinSignificant:   minS,
			MaxSignificant:   maxS,
			RoundingPriority: prio,
		}
	}
	strip := func(o NumberOptions) NumberOptions {
		o.StripIfInteger = true
		return o
	}

	more3 := both(2, 2, 3, 3, RoundingMorePrecision)
	less3 := both(2, 2, 3, 3, RoundingLessPrecision)
	moreSmall := both(4, 4, 2, 2, RoundingMorePrecision)
	lessSmall := both(4, 4, 2, 2, RoundingLessPrecision)
	moreHundred := both(1, 1, 3, 3, RoundingMorePrecision)
	lessHundred := both(1, 1, 3, 3, RoundingLessPrecision)
	moreZero := both(2, 2, 2, 2, RoundingMorePrecision)
	lessZero := both(2, 2, 2, 2, RoundingLessPrecision)
	sig3 := NumberOptions{MinSignificant: 3, MaxSignificant: 3}

	for _, c := range []struct {
		n    float64
		o    NumberOptions
		want string
	}{
		// Carry-over across powers of ten uses post-rounding significant magnitude.
		{9.999, more3, "10.00"},
		{9.999, less3, "10.0"},
		{-9.999, more3, "-10.00"},
		{-9.999, less3, "-10.0"},
		{0.00999, moreSmall, "0.0100"},
		{0.00999, lessSmall, "0.010"},
		{99.95, moreHundred, "100.0"},
		{99.95, lessHundred, "100"},

		// Equal post-rounding magnitudes (s == f == -1): significant wins morePrecision, fraction wins lessPrecision.
		{9.999, both(0, 1, 3, 3, RoundingMorePrecision), "10.0"},
		{9.999, both(0, 1, 3, 3, RoundingLessPrecision), "10"},

		// StripIfInteger with RoundingPriority and standalone Significant.
		{9.999, strip(more3), "10"},
		{9.999, strip(less3), "10"},
		{0.00999, strip(moreSmall), "0.0100"},
		{0.00999, strip(lessSmall), "0.010"},
		{9.999, sig3, "10.0"},
		{9.999, strip(sig3), "10"},

		// Zero uses exponent 0 (point = 1), so significant rounding magnitude is 1 - maxSignificant.
		{0, moreZero, "0.00"},
		{0, lessZero, "0.0"},
		{negZero, moreZero, "0.00"},
		{negZero, lessZero, "0.0"},
		{negZero, NumberOptions{MinFraction: 2, MaxFraction: 2, MinSignificant: 2, MaxSignificant: 2, RoundingPriority: RoundingMorePrecision, SignDisplay: SignAlways}, "-0.00"},
		{negZero, NumberOptions{MinFraction: 2, MaxFraction: 2, MinSignificant: 2, MaxSignificant: 2, RoundingPriority: RoundingLessPrecision, SignDisplay: SignAlways}, "-0.0"},
		{0, both(0, 1, 2, 2, RoundingMorePrecision), "0.0"},
		{0, both(0, 1, 2, 2, RoundingLessPrecision), "0"},
		{0, strip(moreZero), "0"},
		{0, strip(lessZero), "0"},
		{0, sig3, "0.00"},
		{0, strip(sig3), "0"},

		// RoundingAuto prefers significant digits when set, and clamps min/max defaults.
		{1234.56, NumberOptions{MinFraction: 2, MaxFraction: 2, MinSignificant: 3, MaxSignificant: 3}, "1,230"},
		{1234.56, NumberOptions{MaxSignificant: 3}, "1,230"},
		{1.2, NumberOptions{MinSignificant: 4}, "1.200"},
		{0.001234, NumberOptions{MinSignificant: 2, MaxSignificant: 3}, "0.00123"},
		{12.345, NumberOptions{Integer: true, MinSignificant: 2, MaxSignificant: 2, RoundingPriority: RoundingLessPrecision}, "12"},
		{12.345, NumberOptions{Integer: true, MinSignificant: 4, MaxSignificant: 4, RoundingPriority: RoundingMorePrecision}, "12.35"},

		// Exact decimal shift for percent avoids float multiplication drift.
		{0.29, NumberOptions{Percent: true}, "29%"},
		{0.14, NumberOptions{Percent: true, MinFraction: 2, MaxFraction: 2}, "14.00%"},
		{0.57, NumberOptions{Percent: true}, "57%"},
		{1.15, NumberOptions{Percent: true}, "115%"},
		{0.005, NumberOptions{MinFraction: 2, MaxFraction: 2}, "0.01"},
		{0.004, NumberOptions{MinFraction: 2, MaxFraction: 2}, "0.00"},
	} {
		if got := FormatNumber("en", c.n, c.o); got != c.want {
			t.Errorf("FormatNumber(en, %v, %+v) = %q, want %q", c.n, c.o, got, c.want)
		}
	}
}
