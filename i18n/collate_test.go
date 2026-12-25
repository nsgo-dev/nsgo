package i18n_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/i18n"
)

// The orders below are what ICU's collation (Intl.Collator) gives.

func sorted(lang string, o i18n.CollateOptions, words ...string) []string {
	s := slices.Clone(words)
	slices.SortStableFunc(s, i18n.NewCollator(lang, o).Compare)
	return s
}

func TestCollatorSorts(t *testing.T) {
	var o i18n.CollateOptions
	for _, c := range []struct {
		lang string
		o    i18n.CollateOptions
		want []string
	}{
		// Accents and case after the letters; á before à before ä.
		{"de", o, []string{"apfel", "Apfel", "Äpfel", "Zebra"}},
		{"fr", o, []string{"cote", "coté", "côte", "côté"}},
		{"en", o, []string{"a", "á", "à", "å", "ä", "b"}},
		{"de", o, []string{"Strasse", "Straße", "Strasze"}},
		// Spaces, punctuation, symbols, digits, letters.
		{"en", o, []string{" ", "_", "-", ",", "!", "'", "@", "&", "#", "%", "+", "$", "1", "a"}},
		// Each language's own letters.
		{"sv", o, []string{"a", "z", "å", "ä", "ö"}},
		{"fi", o, []string{"v", "w", "x", "z", "þ", "å", "ä", "ö"}},
		{"da", o, []string{"z", "æ", "ø", "å"}},
		{"es", o, []string{"nz", "ñu", "o"}},
		{"en", o, []string{"ñu", "nz", "o"}},
		{"tr", o, []string{"h", "ı", "I", "i", "İ", "j"}},
		{"tr", o, []string{"c", "Ç", "d"}},
		{"et", o, []string{"s", "š", "z", "ž", "t", "w", "õ", "ä", "ö", "ü", "x"}},
		{"cs", o, []string{"c", "č", "h", "chata", "i"}},
		{"lv", o, []string{"e", "Eriks", "Ēriks", "f"}},
		{"is", o, []string{"a", "á", "b", "d", "ð", "e", "z", "þ", "æ", "ö", "å"}},
		// Scripts: Latin, Greek, Cyrillic, Hangul, kana, Han; a language's own first.
		{"en", o, []string{"z", "α", "б", "한", "あ", "中"}},
		{"ru", o, []string{"б", "z", "α"}},
		{"ja", o, []string{"z", "あ", "中", "α"}},
		// Kana and widths: hiragana, katakana, half-width.
		{"en", o, []string{"あ", "ア", "ｱ", "か"}},
		{"en", o, []string{"a", "ａ", "A", "Ａ", "b"}},
		// Chinese sorts pinyin's tones before the bare vowel.
		{"zh", o, []string{"mā", "má", "mǎ", "mà", "ma"}},
		{"en", i18n.CollateOptions{Numeric: true}, []string{"file 1", "file 2", "file 10"}},
		{"en", o, []string{"file 1", "file 10", "file 2"}},
		{"de-u-kn", o, []string{"2", "10"}},
		{"en", i18n.CollateOptions{CaseFirst: i18n.CaseFirstUpper}, []string{"A", "a", "b"}},
		{"en-u-kf-upper", o, []string{"A", "a", "b"}},
		{"en-u-kf-upper", i18n.CollateOptions{CaseFirst: i18n.CaseFirstOff}, []string{"a", "A", "b"}},
	} {
		in := slices.Clone(c.want)
		slices.Reverse(in)
		if got := sorted(c.lang, c.o, in...); !slices.Equal(got, c.want) {
			t.Errorf("%s %+v sorts %q, want %q", c.lang, c.o, got, c.want)
		}
	}
}

func TestCollatorCompares(t *testing.T) {
	for _, c := range []struct {
		lang string
		o    i18n.CollateOptions
		a, b string
		want int
	}{
		{"en", i18n.CollateOptions{}, "a", "a", 0},
		{"en", i18n.CollateOptions{}, "a", "A", -1},
		{"en", i18n.CollateOptions{}, "a\u0301", "á", 0},
		{"sv", i18n.CollateOptions{}, "a\u0308", "z", 1},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "a", "á", 0},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "a", "A", 0},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "a", "b", -1},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityAccent}, "a", "á", -1},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityAccent}, "a", "A", 0},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityCase}, "a", "á", 0},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityCase}, "a", "A", -1},
		{"tr", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "I", "ı", 0},
		{"tr", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "İ", "i", 0},
		{"sv", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "ä", "æ", 0},
		{"sv", i18n.CollateOptions{}, "ä", "æ", -1},
		{"en", i18n.CollateOptions{IgnorePunctuation: true}, "a-b", "ab", 0},
		{"en", i18n.CollateOptions{IgnorePunctuation: true}, "a b", "ab", 0},
		{"en", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "'a", "’a", 0},
		{"en", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "ĳ", "ij", 0},
		{"ja", i18n.CollateOptions{}, "あ", "ア", 0},
		{"en", i18n.CollateOptions{}, "あ", "ア", -1},
		// Search: German's umlauts match their spellings without them; a
		// language without search rules searches by the root order.
		{"de", i18n.CollateOptions{Search: true, Sensitivity: i18n.SensitivityBase}, "Müller", "Mueller", 0},
		{"de", i18n.CollateOptions{Sensitivity: i18n.SensitivityBase}, "Müller", "Mueller", 1},
		{"en", i18n.CollateOptions{Numeric: true}, "file 2", "file 02", 0},
		{"cs", i18n.CollateOptions{Search: true}, "č", "d", -1},
		{"cs", i18n.CollateOptions{}, "chata", "d", 1},
		{"cs", i18n.CollateOptions{Search: true}, "chata", "d", -1},
	} {
		if got := i18n.NewCollator(c.lang, c.o).Compare(c.a, c.b); got != c.want {
			t.Errorf("%s %+v: Compare(%q, %q) = %d, want %d", c.lang, c.o, c.a, c.b, got, c.want)
		}
	}
	if got := i18n.Compare("sv", "ö", "z"); got != 1 {
		t.Errorf(`Compare("sv", "ö", "z") = %d`, got)
	}
}
