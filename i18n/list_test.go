package i18n_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/i18n"
)

func TestFormatList(t *testing.T) {
	abc := []string{"a", "b", "c"}
	for _, c := range []struct {
		lang  string
		items []string
		t     i18n.ListType
		w     i18n.Width
		want  string
	}{
		{"en", nil, i18n.Conjunction, i18n.LongWidth, ""},
		{"en", []string{"a"}, i18n.Conjunction, i18n.LongWidth, "a"},
		{"en", []string{"a", "b"}, i18n.Conjunction, i18n.LongWidth, "a and b"},
		{"en", abc, i18n.Conjunction, i18n.LongWidth, "a, b, and c"},
		{"en", []string{"a", "b", "c", "d"}, i18n.Conjunction, i18n.LongWidth, "a, b, c, and d"},
		{"en", abc, i18n.Conjunction, i18n.ShortWidth, "a, b, & c"},
		{"en", abc, i18n.Conjunction, i18n.NarrowWidth, "a, b, c"},
		{"en", abc, i18n.Disjunction, i18n.LongWidth, "a, b, or c"},
		{"en", []string{"5 lb", "12 oz"}, i18n.UnitList, i18n.LongWidth, "5 lb, 12 oz"},
		{"en", []string{"5 lb", "12 oz"}, i18n.UnitList, i18n.NarrowWidth, "5 lb 12 oz"},
		{"de", abc, i18n.Conjunction, i18n.LongWidth, "a, b und c"},
		{"zh-Hans", abc, i18n.Conjunction, i18n.LongWidth, "a、b和c"},
		{"ja", abc, i18n.Disjunction, i18n.LongWidth, "a、b、またはc"},
		{"es", []string{"agua", "hielo"}, i18n.Conjunction, i18n.LongWidth, "agua y hielo"},
		{"es", []string{"padres", "hijos"}, i18n.Conjunction, i18n.LongWidth, "padres e hijos"},
		{"es", []string{"Iván", "Ana", "Isabel"}, i18n.Conjunction, i18n.LongWidth, "Iván, Ana e Isabel"},
		{"es", []string{"uno", "otro"}, i18n.Disjunction, i18n.LongWidth, "uno u otro"},
		{"es", []string{"7", "8"}, i18n.Disjunction, i18n.LongWidth, "7 u 8"},
		{"es", []string{"10", "11"}, i18n.Disjunction, i18n.LongWidth, "10 u 11"},
		{"es", []string{"10", "110"}, i18n.Disjunction, i18n.LongWidth, "10 o 110"},
		{"he", []string{"אבא", "אמא"}, i18n.Conjunction, i18n.LongWidth, "אבא ואמא"},
		{"he", []string{"אבא", "Bob"}, i18n.Conjunction, i18n.LongWidth, "אבא ו-Bob"},
	} {
		if got := i18n.FormatList(c.lang, c.items, c.t, c.w); got != c.want {
			t.Errorf("FormatList(%q, %q, %d, %d) = %q, want %q", c.lang, c.items, c.t, c.w, got, c.want)
		}
	}
}
