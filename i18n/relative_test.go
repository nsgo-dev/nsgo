package i18n_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/i18n"
)

func TestFormatRelativeTime(t *testing.T) {
	named := i18n.RelativeOptions{Named: true}
	for _, c := range []struct {
		lang  string
		value float64
		unit  i18n.RelativeUnit
		o     i18n.RelativeOptions
		want  string
	}{
		{"en", -1, i18n.Days, i18n.RelativeOptions{}, "1 day ago"},
		{"en", 2, i18n.Days, i18n.RelativeOptions{}, "in 2 days"},
		{"en", -1, i18n.Days, named, "yesterday"},
		{"en", 1, i18n.Days, named, "tomorrow"},
		{"en", -0.996, i18n.Days, named, "yesterday"},
		{"en", 0, i18n.Seconds, named, "now"},
		{"en", 0, i18n.Seconds, i18n.RelativeOptions{}, "in 0 seconds"},
		{"en", math.Copysign(0, -1), i18n.Seconds, i18n.RelativeOptions{}, "0 seconds ago"},
		{"en", 3, i18n.Months, i18n.RelativeOptions{Width: i18n.ShortWidth}, "in 3 mo."},
		{"en", 3, i18n.Months, i18n.RelativeOptions{Width: i18n.NarrowWidth}, "in 3mo"},
		{"en", 1.0004, i18n.Days, i18n.RelativeOptions{}, "in 1 day"},
		{"en", -1.5, i18n.Hours, i18n.RelativeOptions{}, "1.5 hours ago"},
		{"en", 1234, i18n.Years, i18n.RelativeOptions{}, "in 1,234 years"},
		{"de", -2, i18n.Days, named, "vorgestern"},
		{"de", 2, i18n.Days, named, "übermorgen"},
		{"de", -3, i18n.Days, named, "vor 3 Tagen"},
		{"fr", 1.5, i18n.Hours, i18n.RelativeOptions{}, "dans 1,5 heure"},
		{"ru", -5, i18n.Minutes, i18n.RelativeOptions{}, "5 минут назад"},
		{"ru", -21, i18n.Minutes, i18n.RelativeOptions{}, "21 минуту назад"},
		{"zh-Hans", -1, i18n.Quarters, named, "上季度"},
		{"ja", 3, i18n.Weeks, i18n.RelativeOptions{}, "3 週間後"},
	} {
		if got := i18n.FormatRelativeTime(c.lang, c.value, c.unit, c.o); got != c.want {
			t.Errorf("FormatRelativeTime(%q, %v, %v, %+v) = %q, want %q", c.lang, c.value, c.unit, c.o, got, c.want)
		}
	}
}
