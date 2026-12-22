package i18n_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/i18n"
)

func TestFormatUnit(t *testing.T) {
	for _, c := range []struct {
		lang string
		n    float64
		unit string
		w    i18n.Width
		want string
	}{
		{"en", 1, "hour", i18n.LongWidth, "1 hour"},
		{"en", 3, "hour", i18n.LongWidth, "3 hours"},
		{"en", 3, "hour", i18n.ShortWidth, "3 hr"},
		{"en", 3, "hour", i18n.NarrowWidth, "3h"},
		// The plural form follows the digits as rounded.
		{"en", 1.0004, "hour", i18n.LongWidth, "1 hour"},
		{"en", 0.9999, "hour", i18n.LongWidth, "1 hour"},
		{"en", 1.5, "hour", i18n.LongWidth, "1.5 hours"},
		{"fr", 1.5, "hour", i18n.LongWidth, "1,5\u00a0heure"},
		{"fr", 2, "hour", i18n.LongWidth, "2\u00a0heures"},
		{"pt", 0, "day", i18n.LongWidth, "0 dia"},
		{"pt-PT", 0, "day", i18n.LongWidth, "0 dias"},
		{"da", 1.5, "day", i18n.LongWidth, "1,5 dag"},
		{"ru", 1, "day", i18n.LongWidth, "1 день"},
		{"ru", 2, "day", i18n.LongWidth, "2 дня"},
		{"ru", 5, "day", i18n.LongWidth, "5 дней"},
		// A width without a plural form of its own takes its other, not a
		// wider width's form.
		{"de", 1, "hour", i18n.LongWidth, "1 Stunde"},
		{"de", 1, "hour", i18n.ShortWidth, "1 Std."},
		{"de", -5, "celsius", i18n.ShortWidth, "-5 °C"},
		{"zh-Hans", 3, "hour", i18n.LongWidth, "3小时"},
		{"ar-EG", 3, "kilometer", i18n.LongWidth, "٣ كيلومترات"},
		{"en", 25, "percent", i18n.ShortWidth, "25%"},
		// Compound units: CLDR's own, a unit's per pattern, the per pattern.
		{"en", 50, "kilometer-per-hour", i18n.LongWidth, "50 kilometers per hour"},
		{"en", 50, "kilometer-per-hour", i18n.ShortWidth, "50 km/h"},
		{"en", 5, "megabyte-per-second", i18n.LongWidth, "5 megabytes per second"},
		{"de", 5, "megabyte-per-second", i18n.LongWidth, "5 Megabyte pro Sekunde"},
		{"en", 3, "liter-per-megabyte", i18n.LongWidth, "3 liters per megabyte"},
		{"en", 3, "parsec", i18n.LongWidth, "3 parsec"},
	} {
		if got := i18n.FormatUnit(c.lang, c.n, c.unit, c.w); got != c.want {
			t.Errorf("FormatUnit(%q, %v, %q, %d) = %q, want %q", c.lang, c.n, c.unit, c.w, got, c.want)
		}
	}
	if got := i18n.FormatUnitWith("en", 2, "kilogram", i18n.ShortWidth, i18n.NumberOptions{MinFraction: 2, MaxFraction: 2, Percent: true}); got != "2.00 kg" {
		t.Errorf("FormatUnitWith(2 kg, two fraction digits) = %q", got)
	}
	if got := i18n.FormatUnitWith("en", 1, "hour", i18n.LongWidth, i18n.NumberOptions{MinFraction: 1, MaxFraction: 1}); got != "1.0 hours" {
		t.Errorf("FormatUnitWith(1.0 hour) = %q, want the plural form of a visible fraction digit", got)
	}
}
