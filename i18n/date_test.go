package i18n_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/i18n"
)

func TestRegionalOf(t *testing.T) {
	for locale, want := range map[string]int{
		"en-US": 7, "zh": 1, "zh-CN": 1, "zh-TW": 7, "de": 1, "ar-EG": 6, "is": 7, "dv": 5,
		"en-US-u-fw-mon": 1,
	} {
		if got := i18n.RegionalOf(locale).FirstDayOfWeek; got != want {
			t.Errorf("RegionalOf(%q).FirstDayOfWeek = %d, want %d", locale, got, want)
		}
	}
	if got := i18n.RegionalOf("en-US-u-hc-h23").HourCycle; got != "h23" {
		t.Errorf("RegionalOf(en-US-u-hc-h23).HourCycle = %q", got)
	}
}

func TestDatePattern(t *testing.T) {
	for _, c := range []struct {
		lang string
		o    i18n.DateOptions
		want string
	}{
		{"en-US", i18n.DateOptions{}, "M/d/y"},
		{"de", i18n.DateOptions{Date: i18n.ShortStyle}, "dd.MM.yy"},
		{"en-US-u-hc-h23", i18n.DateOptions{Time: i18n.ShortStyle}, "HH:mm"},
	} {
		if got := i18n.DatePattern(c.lang, c.o); got != c.want {
			t.Errorf("DatePattern(%q, %+v) = %q, want %q", c.lang, c.o, got, c.want)
		}
	}
}

func TestFormatDateToParts(t *testing.T) {
	at := time.Date(2026, 1, 5, 13, 7, 9, 0, time.UTC)
	type part = i18n.DatePart
	p := func(f i18n.DateField, v string) part { return part{Field: f, Value: v} }
	for _, c := range []struct {
		lang string
		o    i18n.DateOptions
		want []part
	}{
		{"en-US", i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle}, []part{
			p(i18n.MonthField, "Jan"), p(i18n.LiteralField, " "), p(i18n.DayField, "5"), p(i18n.LiteralField, ", "),
			p(i18n.YearField, "2026"), p(i18n.LiteralField, ", "), p(i18n.HourField, "1"), p(i18n.LiteralField, ":"),
			p(i18n.MinuteField, "07"), p(i18n.LiteralField, " "), p(i18n.DayPeriodField, "PM"),
		}},
		{"zh-CN", i18n.DateOptions{Date: i18n.FullStyle}, []part{
			p(i18n.YearField, "2026"), p(i18n.LiteralField, "年"), p(i18n.MonthField, "1"), p(i18n.LiteralField, "月"),
			p(i18n.DayField, "5"), p(i18n.LiteralField, "日"), p(i18n.WeekdayField, "星期一"),
		}},
	} {
		got := i18n.FormatDateToParts(c.lang, at, c.o)
		if !slices.Equal(got, c.want) {
			t.Errorf("FormatDateToParts(%q, %+v) = %v, want %v", c.lang, c.o, got, c.want)
		}
	}
	// Joined, the parts are FormatDate's text, in every style.
	for _, lang := range []string{"en", "de", "ru", "ar-EG", "zh-Hant", "ja", "es"} {
		for _, o := range []i18n.DateOptions{
			{Date: i18n.FullStyle, Time: i18n.FullStyle}, {Date: i18n.ShortStyle}, {Skeleton: "yMMMEdBhms"}, {Skeleton: "GyMMMMd"},
		} {
			var b strings.Builder
			for _, p := range i18n.FormatDateToParts(lang, at, o) {
				b.WriteString(p.Value)
			}
			if want := i18n.FormatDate(lang, at, o); b.String() != want {
				t.Errorf("%s %+v: parts join to %q, FormatDate writes %q", lang, o, b.String(), want)
			}
		}
	}
	if got := i18n.DayPeriodField.String(); got != "dayPeriod" {
		t.Errorf("DayPeriodField is %q", got)
	}
}

func TestFormatDateGregorianEras(t *testing.T) {
	for _, c := range []struct {
		lang     string
		year     int
		skeleton string
		want     string
		wantYear string
		wantEra  string
	}{
		{"en", 2026, "Gy", "2026 AD", "2026", "AD"},
		{"en", 2026, "Gyy", "26 AD", "26", "AD"},
		{"en", 2026, "Gyyyy", "2026 AD", "2026", "AD"},
		{"en", 1, "Gy", "1 AD", "1", "AD"},
		{"en", 1, "Gyy", "01 AD", "01", "AD"},
		{"en", 1, "Gyyyy", "0001 AD", "0001", "AD"},
		{"en", 0, "Gy", "1 BC", "1", "BC"},
		{"en", 0, "Gyy", "01 BC", "01", "BC"},
		{"en", 0, "Gyyyy", "0001 BC", "0001", "BC"},
		{"en", -1, "Gy", "2 BC", "2", "BC"},
		{"en", -1, "Gyy", "02 BC", "02", "BC"},
		{"en", -1, "Gyyyy", "0002 BC", "0002", "BC"},
		{"en", -43, "Gyy", "44 BC", "44", "BC"},
		{"en", -99, "Gyy", "00 BC", "00", "BC"},
		{"en", -100, "Gyy", "01 BC", "01", "BC"},
		{"ar-EG", 1, "Gy", "١ م", "١", "م"},
		{"ar-EG", 1, "Gyyyy", "٠٠٠١ م", "٠٠٠١", "م"},
		{"ar-EG", 0, "Gy", "١ ق.م", "١", "ق.م"},
		{"ar-EG", 0, "Gyyyy", "٠٠٠١ ق.م", "٠٠٠١", "ق.م"},
		{"ar-EG", -1, "Gy", "٢ ق.م", "٢", "ق.م"},
		{"ar-EG", -1, "Gyy", "٠٢ ق.م", "٠٢", "ق.م"},
		{"ar-EG", -1, "Gyyyy", "٠٠٠٢ ق.م", "٠٠٠٢", "ق.م"},
	} {
		d := time.Date(c.year, 1, 1, 12, 0, 0, 0, time.UTC)
		o := i18n.DateOptions{Skeleton: c.skeleton}
		if got := i18n.FormatDate(c.lang, d, o); got != c.want {
			t.Errorf("FormatDate(%q, year=%d, %q) = %q, want %q", c.lang, c.year, c.skeleton, got, c.want)
		}
		parts := i18n.FormatDateToParts(c.lang, d, o)
		var joined strings.Builder
		var gotYear, gotEra string
		for _, p := range parts {
			joined.WriteString(p.Value)
			switch p.Field {
			case i18n.YearField:
				gotYear = p.Value
			case i18n.EraField:
				gotEra = p.Value
			}
		}
		if joined.String() != c.want {
			t.Errorf("FormatDateToParts(%q, year=%d, %q) joins to %q, want %q", c.lang, c.year, c.skeleton, joined.String(), c.want)
		}
		if gotYear != c.wantYear {
			t.Errorf("FormatDateToParts(%q, year=%d, %q) year part = %q, want %q", c.lang, c.year, c.skeleton, gotYear, c.wantYear)
		}
		if gotEra != c.wantEra {
			t.Errorf("FormatDateToParts(%q, year=%d, %q) era part = %q, want %q", c.lang, c.year, c.skeleton, gotEra, c.wantEra)
		}
	}
}

func TestNames(t *testing.T) {
	for _, c := range []struct {
		got  []string
		at   int
		want string
	}{
		{i18n.MonthNames("en", i18n.WideName, i18n.FormatContext), 0, "January"},
		{i18n.MonthNames("en", i18n.AbbreviatedName, i18n.StandAloneContext), 8, "Sep"},
		{i18n.MonthNames("en", i18n.NarrowName, i18n.StandAloneContext), 11, "D"},
		{i18n.MonthNames("en", i18n.ShortName, i18n.FormatContext), 0, "Jan"},
		{i18n.MonthNames("ru", i18n.WideName, i18n.FormatContext), 10, "ноября"},
		{i18n.MonthNames("ru", i18n.WideName, i18n.StandAloneContext), 10, "ноябрь"},
		{i18n.WeekdayNames("en", i18n.WideName, i18n.FormatContext), int(time.Monday), "Monday"},
		{i18n.WeekdayNames("en", i18n.ShortName, i18n.StandAloneContext), int(time.Sunday), "Su"},
		{i18n.WeekdayNames("zh", i18n.NarrowName, i18n.StandAloneContext), int(time.Saturday), "六"},
		{i18n.WeekdayNames("de", i18n.AbbreviatedName, i18n.FormatContext), int(time.Tuesday), "Di."},
	} {
		if c.got[c.at] != c.want {
			t.Errorf("name %d is %q, want %q (%q)", c.at, c.got[c.at], c.want, c.got)
		}
	}
	if n := len(i18n.MonthNames("ja", i18n.WideName, i18n.FormatContext)); n != 12 {
		t.Errorf("%d months", n)
	}
	if n := len(i18n.WeekdayNames("ja", i18n.WideName, i18n.FormatContext)); n != 7 {
		t.Errorf("%d weekdays", n)
	}
}

func TestDayPeriods(t *testing.T) {
	names := func(ps []i18n.DayPeriod) []string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Type+"="+p.Name)
		}
		return out
	}
	got := names(i18n.DayPeriods("zh-Hant", i18n.WideName))
	want := []string{"am=上午", "pm=下午", "midnight=午夜", "night1=凌晨", "morning1=清晨", "morning2=上午", "afternoon1=中午", "afternoon2=下午", "evening1=晚上"}
	if !slices.Equal(got, want) {
		t.Errorf("DayPeriods(zh-Hant) = %q, want %q", got, want)
	}
	en := i18n.DayPeriods("en", i18n.AbbreviatedName)
	if en[0] != (i18n.DayPeriod{Type: "am", Name: "AM", From: 0, Before: 720}) {
		t.Errorf("en's first day period is %+v", en[0])
	}
	if i := slices.IndexFunc(en, func(p i18n.DayPeriod) bool { return p.Type == "noon" }); i < 0 || en[i].From != 720 || en[i].Before != 720 {
		t.Errorf("en's day periods have no noon at 12:00: %+v", en)
	}
}
