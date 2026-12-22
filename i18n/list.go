package i18n

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// ListType is what FormatList joins a list's items with.
type ListType = cldr.ListType

const (
	// Conjunction joins with "and": "a, b, and c".
	Conjunction = cldr.Conjunction
	// Disjunction joins with "or": "a, b, or c".
	Disjunction = cldr.Disjunction
	// UnitList joins the quantities of one measure: "5 lb, 12 oz".
	UnitList = cldr.UnitList
)

// FormatList joins items in lang's way, by CLDR's list patterns: "a, b,
// and c" in English, "a, b und c" in German, "a、b和c" in Chinese, with
// Spanish's "e" and "u" and Hebrew's "ו-" where the next item asks for
// them, as ICU writes them. The patterns link only into an app that
// formats a list.
func FormatList(lang string, items []string, t ListType, w Width) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	start, middle, end, pair := cldr.ListPatterns(lang, t, w)
	if len(items) == 2 {
		return fillPattern(joint(lang, t, pair, items[1]), items[0], items[1])
	}
	last := len(items) - 1
	s := fillPattern(joint(lang, t, end, items[last]), items[last-1], items[last])
	for i := last - 2; i >= 1; i-- {
		s = fillPattern(middle, items[i], s)
	}
	return fillPattern(start, items[0], s)
}

// joint returns pattern, the last joint of a list, as lang changes it
// for the item after it: Spanish's "y" is "e" before an "i" sound and its
// "o" is "u" before an "o" sound, and Hebrew's "ו" takes a hyphen before
// what is not Hebrew.
func joint(lang string, t ListType, pattern, next string) string {
	switch langBase(lang) {
	case "es":
		lower := strings.ToLower(next)
		switch t {
		case Conjunction, UnitList:
			if strings.HasPrefix(lower, "i") || lower == "hi" ||
				strings.HasPrefix(lower, "hi") && !strings.HasPrefix(lower[2:], "a") && !strings.HasPrefix(lower[2:], "e") {
				return strings.Replace(pattern, " y ", " e ", 1)
			}
		case Disjunction:
			if strings.HasPrefix(lower, "o") || strings.HasPrefix(lower, "ho") || strings.HasPrefix(lower, "8") ||
				lower == "11" || strings.HasPrefix(lower, "11") && (lower[2] < '0' || lower[2] > '9') {
				return strings.Replace(pattern, " o ", " u ", 1)
			}
		}
	case "he", "iw":
		r := []rune(next)
		if len(r) > 0 && (r[0] < 0x05D0 || r[0] > 0x05EA) {
			return strings.Replace(pattern, "ו{1}", "ו-{1}", 1)
		}
	}
	return pattern
}
