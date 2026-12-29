package i18n

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// Width is how long FormatUnit, FormatRelativeTime and FormatList write
// units, relative times and the joints of lists, as Intl's long, short
// and narrow styles. Its zero value is LongWidth.
type Width = cldr.Width

const (
	// LongWidth writes words: "3 hours", "in 3 hours", "a, b, and c".
	LongWidth = cldr.LongWidth
	// ShortWidth abbreviates: "3 hr", "in 3 hr.", "a, b, & c".
	ShortWidth = cldr.ShortWidth
	// NarrowWidth is shortest: "3h", "in 3h", "a, b, c".
	NarrowWidth = cldr.NarrowWidth
)

// FormatUnit writes n of unit in lang's words, by CLDR's unit patterns:
// "3 hours", "3 Stunden", "3小时", as FormatNumber writes the number and
// in the plural form its rounded digits take. unit is named as Intl's
// NumberFormat names it: one of ECMA-402's simple units ("hour",
// "kilometer", "celsius", "megabyte", "percent", ...) or two of them
// joined by "-per-" ("kilometer-per-hour", "megabyte-per-second"). The
// tables link only into an app that formats a unit. An unknown unit is
// written after the number as it is given.
func FormatUnit(lang string, n float64, unit string, w Width) string {
	return FormatUnitWith(lang, n, unit, w, NumberOptions{})
}

// FormatUnitWith is FormatUnit, writing the number by o. o.Percent is
// ignored: the unit "percent" writes n as it is, not a fraction.
func FormatUnitWith(lang string, n float64, unit string, w Width, o NumberOptions) string {
	o.Percent = false
	text, digits := cldr.FormatNumberDigits(lang, n, o)
	cat := Other.String()
	if digits != "" {
		cat = cardinalOf(lang, digitOperands(digits)).String()
	}
	if p, ok := cldr.UnitCount(lang, unit, cat, w); ok {
		return fillPattern(p, text, "")
	}
	if num, per, ok := strings.Cut(unit, "-per-"); ok {
		if p, ok := cldr.UnitCount(lang, num, cat, w); ok {
			counted := fillPattern(p, text, "")
			if pp, ok := cldr.UnitPer(lang, per, w); ok {
				return fillPattern(pp, counted, "")
			}
			if one, ok := cldr.UnitCount(lang, per, One.String(), w); ok {
				name := strings.TrimSpace(strings.Replace(one, "{0}", "", 1))
				return fillPattern(cldr.PerPattern(lang, w), counted, name)
			}
		}
	}
	return text + " " + unit
}

// fillPattern writes a CLDR pattern with {0} and {1} replaced by a and b.
func fillPattern(p, a, b string) string {
	i := strings.IndexByte(p, '{')
	if i < 0 {
		return p
	}
	// Fast path for the common single-placeholder pattern "pre{0}post" (units, relative times).
	if i+2 < len(p) && p[i+2] == '}' && (p[i+1] == '0' || p[i+1] == '1') {
		rest := p[i+3:]
		if strings.IndexByte(rest, '{') < 0 {
			val := a
			if p[i+1] == '1' {
				val = b
			}
			return p[:i] + val + rest
		}
	}
	var s strings.Builder
	s.Grow(len(p) + len(a) + len(b))
	for {
		if i+2 >= len(p) || p[i+2] != '}' || (p[i+1] != '0' && p[i+1] != '1') {
			s.WriteString(p[:i+1])
			p = p[i+1:]
		} else {
			s.WriteString(p[:i])
			if p[i+1] == '0' {
				s.WriteString(a)
			} else {
				s.WriteString(b)
			}
			p = p[i+3:]
		}
		i = strings.IndexByte(p, '{')
		if i < 0 {
			s.WriteString(p)
			return s.String()
		}
	}
}
