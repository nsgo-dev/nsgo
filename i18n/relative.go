package i18n

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// RelativeUnit is the unit of a relative time.
type RelativeUnit uint8

const (
	Seconds RelativeUnit = iota
	Minutes
	Hours
	Days
	Weeks
	Months
	Quarters
	Years
)

// String returns the unit's name as Intl's RelativeTimeFormat takes it:
// "second", "day".
func (u RelativeUnit) String() string {
	return [...]string{"second", "minute", "hour", "day", "week", "month", "quarter", "year"}[u]
}

// RelativeOptions are how FormatRelativeTime writes a time.
type RelativeOptions struct {
	// Width is the length of the words: "in 3 hours", "in 3 hr.", "in 3h".
	Width Width
	// Named writes the language's word for the time where it has one,
	// "yesterday", "now", "next month", instead of a count, as Intl's
	// numeric: "auto" does, for a value within 1% of -2, -1, 0, 1 or 2.
	Named bool
}

// FormatRelativeTime writes the time value units away from now in lang's
// words, by CLDR's relative time patterns: "in 3 days" for 3 Days, "3
// days ago" for -3, "vor 3 Tagen" in German. The number is written as
// FormatNumber does and chooses the words by the plural category of its
// rounded digits, so 1.0001 is "in 1 day". -0 is in the past.
func FormatRelativeTime(lang string, value float64, unit RelativeUnit, o RelativeOptions) string {
	name := unit.String()
	// As ICU does, a value within 1% of a whole -2 to 2 is named.
	if o.Named && math.Abs(value) < 2.1 {
		if r := math.Round(value * 100); math.Mod(r, 100) == 0 {
			if s, ok := cldr.RelativeName(lang, name, int(r)/100, o.Width); ok {
				return s
			}
		}
	}
	text, digits := cldr.FormatNumberDigits(lang, math.Abs(value), NumberOptions{})
	cat := Other.String()
	if digits != "" {
		cat = cardinalOf(lang, digitOperands(digits)).String()
	}
	p, ok := cldr.RelativeCount(lang, name, !math.Signbit(value), cat, o.Width)
	if !ok {
		return text
	}
	return fillPattern(p, text, "")
}
