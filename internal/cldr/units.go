package cldr

import "strconv"

// UnitCount returns locale's pattern of a count of unit in the plural
// category given ("one", "other"), else in other, as "{0} Stunden" is
// German's hours; unit is named as Intl.NumberFormat names it ("hour",
// "kilometer-per-hour"). ok is false for a unit the tables lack.
func UnitCount(locale, unit, category string, w Width) (pattern string, ok bool) {
	return counted(unitTable.at(find(locale)), w, unit+".", category)
}

// UnitPer returns locale's pattern of a quantity per one unit, as "{0}
// pro Stunde", if it has one.
func UnitPer(locale, unit string, w Width) (string, bool) {
	return lookup(unitTable.at(find(locale)), w, unit+".per")
}

// PerPattern returns locale's pattern of one unit per another, as "{0}
// pro {1}".
func PerPattern(locale string, w Width) string {
	p, ok := lookup(unitTable.at(find(locale)), w, "per")
	if !ok {
		return "{0}/{1}"
	}
	return p
}

// RelativeCount returns locale's pattern of a count of unit ("second" to
// "year", with "quarter") in the future or the past, in the plural
// category given, else in other: "in {0} Tagen", "vor {0} Tagen".
func RelativeCount(locale, unit string, future bool, category string, w Width) (string, bool) {
	tense := ".p."
	if future {
		tense = ".f."
	}
	return counted(relativeTable.at(find(locale)), w, unit+tense, category)
}

// RelativeName returns locale's name of the time offset units of unit
// away, if it has one: "gestern" for a day back, "jetzt" for 0 seconds.
func RelativeName(locale, unit string, offset int, w Width) (string, bool) {
	return lookup(relativeTable.at(find(locale)), w, unit+"."+strconv.Itoa(offset))
}

// ListType is what a list's items are joined with.
type ListType uint8

const (
	// Conjunction joins with "and": "a, b, and c".
	Conjunction ListType = iota
	// Disjunction joins with "or": "a, b, or c".
	Disjunction
	// UnitList joins the quantities of a measure: "5 ft, 7 in".
	UnitList
)

// ListPatterns returns locale's patterns joining a list of t: the first
// two of a longer list's items, those in its middle, its last two, and
// the two items of a pair, as "{0}, {1}" and "{0} und {1}".
func ListPatterns(locale string, t ListType, w Width) (start, middle, end, pair string) {
	d := listTable.at(find(locale))
	prefix := [...]string{"a", "o", "u"}[t]
	at := func(part string) string {
		for _, c := range w.keys() {
			if v, ok := d[prefix+string(c)+"."+part]; ok {
				return v
			}
		}
		return "{0}, {1}"
	}
	return at("s"), at("m"), at("e"), at("2")
}
