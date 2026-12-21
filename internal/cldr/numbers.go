package cldr

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// numberFormat is how a locale writes numbers in its default numbering
// system, by CLDR's symbols and standard patterns.
type numberFormat struct {
	// digits are the system's ten digits, empty for 0 to 9.
	digits                           string
	decimal, group, minus, plus      string
	nan, infinity                    string
	primary, secondary               uint8 // grouping sizes, 0 for none
	minGroup                         uint8 // integer digits a group needs before the first separator
	percentPrefix                    string
	percentSuffix                    string
	percentNegPrefix                 string // with percentNegSuffix, a negative subpattern's; else minus and percentPrefix
	percentNegSuffix                 string
	percentPrimary, percentSecondary uint8
}

// SignDisplay controls when FormatNumber writes a sign.
type SignDisplay uint8

const (
	// SignAuto writes a minus sign for negative non-zero numbers; zero
	// (including negative zero after rounding) and NaN are unsigned.
	SignAuto SignDisplay = iota
	// SignAlways writes a sign for every number, including zero and NaN.
	SignAlways
	// SignExceptZero writes a sign for non-zero numbers (including
	// infinities), leaving zero and NaN unsigned.
	SignExceptZero
	// SignNever writes no sign.
	SignNever
)

// RoundingPriority chooses between fraction-digit and significant-digit
// rounding when both are configured in NumberOptions.
type RoundingPriority uint8

const (
	// RoundingAuto uses significant digits when set, otherwise fraction digits.
	RoundingAuto RoundingPriority = iota
	// RoundingMorePrecision picks whichever of fraction-digit and
	// significant-digit rounding keeps more precision (smaller rounding
	// magnitude; significant digits win on a tie).
	RoundingMorePrecision
	// RoundingLessPrecision picks whichever of fraction-digit and
	// significant-digit rounding keeps less precision (larger rounding
	// magnitude; fraction digits win on a tie).
	RoundingLessPrecision
)

// NumberOptions are how FormatNumber writes a number.
// Its zero value formats up to three fraction digits, grouped, with SignAuto.
type NumberOptions struct {
	// MinFraction and MaxFraction bound fraction digits (0..100). When
	// MaxFraction is 0 and Integer is false, MaxFraction defaults to
	// max(3, MinFraction) for decimals and MinFraction for Percent.
	MinFraction, MaxFraction int
	// Integer rounds to whole numbers (0 fraction digits).
	Integer bool
	// MinSignificant and MaxSignificant bound significant digits (1..21).
	// When either is positive and RoundingPriority is RoundingAuto,
	// significant-digit rounding replaces fraction-digit rounding.
	MinSignificant, MaxSignificant int
	// RoundingPriority resolves conflicts when both fraction digits and
	// significant digits are configured.
	RoundingPriority RoundingPriority
	// StripIfInteger drops trailing fraction zeros when the rounded value
	// is an exact integer (ECMA-402 trailingZeroDisplay: "stripIfInteger").
	StripIfInteger bool
	// SignDisplay controls when positive and negative signs are written.
	SignDisplay SignDisplay
	// NoGroup leaves the integer digits ungrouped.
	NoGroup bool
	// Percent writes the number times 100 by the percent pattern.
	Percent bool
}

// decimal is a non-negative finite decimal number: 0.<digits> * 10^point.
// digits contains ASCII '0'..'9' with no leading or trailing zeros; zero has
// len(digits) == 0 and point == 0.
type decimal struct {
	digits []byte
	point  int
}

func parseDecimal(abs float64) decimal {
	if abs == 0 {
		return decimal{}
	}
	s := strconv.FormatFloat(abs, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(expStr)
	digits := make([]byte, 0, len(mant))
	for i := range len(mant) {
		if mant[i] != '.' {
			digits = append(digits, mant[i])
		}
	}
	for len(digits) > 0 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	if len(digits) == 0 {
		return decimal{}
	}
	return decimal{digits: digits, point: exp + 1}
}

func (d decimal) clone() decimal {
	return decimal{digits: slices.Clone(d.digits), point: d.point}
}

func (d decimal) isZero() bool { return len(d.digits) == 0 }

// round rounds d half-away-from-zero to keep digits from the start of d.digits.
func (d *decimal) round(keep int) {
	if len(d.digits) == 0 || keep >= len(d.digits) {
		return
	}
	if keep < 0 {
		d.digits = nil
		d.point = 0
		return
	}
	if keep == 0 {
		if d.digits[0] >= '5' {
			d.digits = []byte{'1'}
			d.point++
		} else {
			d.digits = nil
			d.point = 0
		}
		return
	}
	roundUp := d.digits[keep] >= '5'
	d.digits = d.digits[:keep]
	if roundUp {
		carry := true
		for i := keep - 1; i >= 0; i-- {
			if d.digits[i] < '9' {
				d.digits[i]++
				carry = false
				break
			}
			d.digits[i] = '0'
		}
		if carry {
			d.digits = []byte{'1'}
			d.point++
		}
	}
	for len(d.digits) > 0 && d.digits[len(d.digits)-1] == '0' {
		d.digits = d.digits[:len(d.digits)-1]
	}
	if len(d.digits) == 0 {
		d.point = 0
	}
}

type roundedDecimal struct {
	d         decimal
	shownFrac int
	magnitude int
}

func roundFixed(d decimal, minFrac, maxFrac int) roundedDecimal {
	r := d.clone()
	r.round(r.point + maxFrac)
	return roundedDecimal{d: r, shownFrac: minFrac, magnitude: -maxFrac}
}

func roundSignificant(d decimal, minSig, maxSig int) roundedDecimal {
	r := d.clone()
	r.round(maxSig)
	// ECMA-402 ToRawPrecision: zero uses exponent 0 (point = 1), and non-zero
	// values use the post-rounding exponent (carry-over increments r.point).
	point := 1
	if !r.isZero() {
		point = r.point
	}
	shownFrac := max(minSig-point, 0)
	return roundedDecimal{d: r, shownFrac: shownFrac, magnitude: point - maxSig}
}

func resolveRounding(d decimal, o NumberOptions) roundedDecimal {
	minF := min(max(o.MinFraction, 0), 100)
	var maxF int
	switch {
	case o.Integer:
		minF, maxF = 0, 0
	case o.MaxFraction > 0:
		maxF = min(max(o.MaxFraction, minF), 100)
	case o.Percent:
		maxF = minF
	default:
		maxF = max(3, minF)
	}

	hasSig := o.MinSignificant > 0 || o.MaxSignificant > 0
	if !hasSig {
		return roundFixed(d, minF, maxF)
	}
	minS := min(max(o.MinSignificant, 1), 21)
	maxS := o.MaxSignificant
	if maxS <= 0 {
		maxS = 21
	}
	maxS = min(max(maxS, minS), 21)

	if o.RoundingPriority == RoundingAuto {
		return roundSignificant(d, minS, maxS)
	}
	fixed := roundFixed(d, minF, maxF)
	sig := roundSignificant(d, minS, maxS)
	if o.RoundingPriority == RoundingMorePrecision {
		if sig.magnitude <= fixed.magnitude {
			return sig
		}
		return fixed
	}
	if sig.magnitude > fixed.magnitude {
		return sig
	}
	return fixed
}

func splitDecimal(r decimal, shownFrac int, stripIfInteger bool) (whole, frac string) {
	if r.isZero() {
		if shownFrac > 0 && !stripIfInteger {
			return "0", strings.Repeat("0", shownFrac)
		}
		return "0", ""
	}
	if r.point >= len(r.digits) {
		whole = string(r.digits) + strings.Repeat("0", r.point-len(r.digits))
		if shownFrac > 0 && !stripIfInteger {
			frac = strings.Repeat("0", shownFrac)
		}
		return whole, frac
	}
	if r.point > 0 {
		whole = string(r.digits[:r.point])
		frac = string(r.digits[r.point:])
	} else {
		whole = "0"
		frac = strings.Repeat("0", -r.point) + string(r.digits)
	}
	if len(frac) < shownFrac {
		frac += strings.Repeat("0", shownFrac-len(frac))
	}
	return whole, frac
}

// FormatNumber writes n in the way of locale: its digits, symbols and
// grouping, by CLDR's data of its default numbering system.
func FormatNumber(locale string, n float64, o NumberOptions) string {
	s, _ := FormatNumberDigits(locale, n, o)
	return s
}

// FormatNumberDigits is FormatNumber, also returning the magnitude it
// writes in ASCII digits, rounded and ungrouped ("1.50" for 1.5 with two
// fraction digits), whose plural operands choose the words around it;
// digits is empty for NaN and the infinities.
func FormatNumberDigits(locale string, n float64, o NumberOptions) (text, digits string) {
	f := &numberFormats[localeNumbers[find(locale)]]
	if math.IsNaN(n) {
		if o.SignDisplay == SignAlways {
			return f.plus + f.nan, ""
		}
		return f.nan, ""
	}
	neg := math.Signbit(n)
	isZero := false
	var whole, frac string
	if math.IsInf(n, 0) {
		whole = f.infinity
	} else {
		d := parseDecimal(math.Abs(n))
		if o.Percent && !d.isZero() {
			d.point += 2
		}
		res := resolveRounding(d, o)
		isZero = res.d.isZero()
		whole, frac = splitDecimal(res.d, res.shownFrac, o.StripIfInteger)
		digits = whole
		if frac != "" {
			digits += "." + frac
		}
		primary, secondary := f.primary, f.secondary
		if o.Percent {
			primary, secondary = f.percentPrimary, f.percentSecondary
		}
		if !o.NoGroup && primary > 0 && len(whole) >= int(primary)+int(f.minGroup) {
			whole = group(whole, f.group, int(primary), int(secondary))
		}
		whole = f.localize(whole)
		frac = f.localize(frac)
	}

	signKind := 0 // -1 minus, 0 none, +1 plus
	switch o.SignDisplay {
	case SignAuto:
		if neg && !isZero {
			signKind = -1
		}
	case SignAlways:
		if neg {
			signKind = -1
		} else {
			signKind = 1
		}
	case SignExceptZero:
		if !isZero {
			if neg {
				signKind = -1
			} else {
				signKind = 1
			}
		}
	case SignNever:
	}

	var b strings.Builder
	switch {
	case o.Percent && signKind < 0 && (f.percentNegPrefix != "" || f.percentNegSuffix != ""):
		b.WriteString(f.percentNegPrefix)
	case o.Percent:
		if signKind < 0 {
			b.WriteString(f.minus)
		} else if signKind > 0 {
			b.WriteString(f.plus)
		}
		b.WriteString(f.percentPrefix)
	case signKind < 0:
		b.WriteString(f.minus)
	case signKind > 0:
		b.WriteString(f.plus)
	}
	b.WriteString(whole)
	if frac != "" {
		b.WriteString(f.decimal)
		b.WriteString(frac)
	}
	if o.Percent {
		if signKind < 0 && (f.percentNegPrefix != "" || f.percentNegSuffix != "") {
			b.WriteString(f.percentNegSuffix)
		} else {
			b.WriteString(f.percentSuffix)
		}
	}
	return b.String(), digits
}

// localize writes the ASCII digits of s in f's.
func (f *numberFormat) localize(s string) string {
	if f.digits == "" || s == "" {
		return s
	}
	var digits [10]rune
	i := 0
	for _, r := range f.digits {
		digits[i] = r
		i++
	}
	var b strings.Builder
	b.Grow(len(s) * utf8.UTFMax)
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(digits[c-'0'])
		} else {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// group separates whole's digits by sep: primary digits in the last
// group, secondary in each before it.
func group(whole, sep string, primary, secondary int) string {
	if secondary <= 0 {
		secondary = primary
	}
	var parts []string
	end := len(whole)
	size := primary
	for end > size {
		parts = append(parts, whole[end-size:end])
		end -= size
		size = secondary
	}
	parts = append(parts, whole[:end])
	var b strings.Builder
	for i, part := range slices.Backward(parts) {
		b.WriteString(part)
		if i > 0 {
			b.WriteString(sep)
		}
	}
	return b.String()
}
