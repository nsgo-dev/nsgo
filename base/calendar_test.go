package base

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func date(y int, m time.Month, d int) time.Time { return NewDate(y, m, d, TimeOfDay{}) }

func TestRangesStartEndAndStartAgain(t *testing.T) {
	a, b := date(2025, 2, 10), date(2025, 2, 12)
	v := DateValue{Range: true}.picked(a)
	if v != (DateValue{Range: true, Start: a}) {
		t.Fatalf("started: %+v", v)
	}
	v = v.picked(b)
	if v != (DateValue{Range: true, Start: a, End: b}) || !v.Complete() {
		t.Fatalf("ended: %+v", v)
	}
	if v.picked(a) != (DateValue{Range: true, Start: a}) {
		t.Fatal("a complete range does not start again")
	}
	if (DateValue{Range: true, Start: b}).picked(a) != (DateValue{Range: true, Start: a, End: b}) {
		t.Fatal("a day before the start does not swap the ends")
	}
}

func TestMonthsStartTheirWeeks(t *testing.T) {
	august := date(2025, 8, 1)
	if got := firstShown(august, 0); got != date(2025, 7, 27) {
		t.Errorf("first shown: %v", got)
	}
	if got := firstShown(august, 1); got != date(2025, 7, 28) {
		t.Errorf("first shown: %v", got)
	}
}

func TestMatchers(t *testing.T) {
	sunday := date(2026, 10, 25)
	if !DaysOfWeek(0, 6)(sunday) || DaysOfWeek(6)(sunday) {
		t.Error("DaysOfWeek")
	}
	i := DatesOutside(date(2026, 10, 10), date(2026, 10, 20))
	if !i(date(2026, 10, 9)) || i(date(2026, 10, 10)) || !i(date(2026, 10, 21)) {
		t.Error("DatesOutside")
	}
	r := DatesBetween(date(2026, 10, 10), time.Time{})
	if r(date(2026, 10, 9)) || !r(date(2030, 1, 1)) {
		t.Error("DatesBetween")
	}
}

func TestAddMonthsStaysInShortMonths(t *testing.T) {
	if got := addMonths(date(2026, 1, 31), 1); got != date(2026, 2, 28) {
		t.Errorf("got %v", got)
	}
	if got := addMonths(date(2026, 3, 31), -12); got != date(2025, 3, 31) {
		t.Errorf("got %v", got)
	}
}

func TestStrftime(t *testing.T) {
	at := NewDate(2026, 10, 9, TimeOfDay{Hour: 15, Minute: 4, Second: 5})
	for format, want := range map[string]string{
		"%d.%m.%Y": "09.10.2026", "%Y/%m/%d %I:%M %p": "2026/10/09 03:04 PM", "%H:%M:%S": "15:04:05", "%y %j %%": "26 282 %",
		"%a %b": "Fri Oct",
	} {
		if got := strftime(at, format); got != want {
			t.Errorf("%q = %q, want %q", format, got, want)
		}
	}
}

func TestSegmentsWriteTheLanguagesDayPeriods(t *testing.T) {
	for _, c := range []struct {
		lang, want string
		segments   []TimeSegment
	}{
		{"en", "04:25 PM", []TimeSegment{SegmentHour, SegmentMinute, SegmentPeriod}},
		{"zh-Hans", "下午04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"zh-Hant", "下午04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"zh-Hans-u-hc-h23", "下午04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"ja", "午後04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"ko", "오후 04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"ar", "04:25 م", []TimeSegment{SegmentHour, SegmentMinute, SegmentPeriod}},
		{"hu", "du. 04:25", []TimeSegment{SegmentPeriod, SegmentHour, SegmentMinute}},
		{"fr-CM", "04:25 soir", []TimeSegment{SegmentHour, SegmentMinute, SegmentPeriod}},
	} {
		e := newSegmentEditor(TimeOfDay{Hour: 16, Minute: 25}, TimeMinute, HourCycle12)
		e.periods = dayPeriodsOf(c.lang)
		if got := e.text(); got != c.want {
			t.Errorf("%s: text = %q, want %q", c.lang, got, c.want)
		}
		if got := e.segments(); !slices.Equal(got, c.segments) {
			t.Errorf("%s: segments = %v, want %v", c.lang, got, c.segments)
		}
	}
	zh := dayPeriodsOf("zh-Hans")
	if pm, ok := zh.period('上'); !ok || pm {
		t.Errorf("上 = %v %v, want AM", pm, ok)
	}
	if pm, ok := zh.period('下'); !ok || !pm {
		t.Errorf("下 = %v %v, want PM", pm, ok)
	}
	// Case-insensitive matching for Latin/Greek periods and rejection of shared prefixes.
	vi := dayPeriodsOf("vi")
	if pm, ok := vi.period('s'); !ok || pm {
		t.Errorf("vi 's' = %v %v, want AM", pm, ok)
	}
	if pm, ok := vi.period('c'); !ok || !pm {
		t.Errorf("vi 'c' = %v %v, want PM", pm, ok)
	}
	if _, ok := dayPeriodsOf("ja").period('午'); ok {
		t.Errorf("ja '午' matched despite shared prefix")
	}
	if _, ok := dayPeriodsOf("ko").period('오'); ok {
		t.Errorf("ko '오' matched despite shared prefix")
	}
}

func TestSegmentsEditATime(t *testing.T) {
	e := newSegmentEditor(TimeOfDay{Hour: 9, Minute: 30}, TimeMinute, HourCycle12)
	if got := e.text(); got != "09:30 AM" {
		t.Fatalf("text = %q", got)
	}
	// A 2 fits no second digit of an hour and moves on.
	e.inputDigit(2)
	if e.time.Hour != 2 || e.segment != SegmentMinute {
		t.Fatalf("after 2: %+v", e)
	}
	e.inputDigit(4)
	e.inputDigit(5)
	if e.time.Minute != 45 || e.segment != SegmentPeriod {
		t.Fatalf("after 45: %+v", e)
	}
	e.inputPeriod(true)
	if e.time.Hour != 14 {
		t.Fatalf("PM: %+v", e)
	}
	// 12 AM is midnight and 12 PM noon.
	e.selectSegment(SegmentHour)
	e.inputDigit(1)
	e.inputDigit(2)
	if e.time.Hour != 12 {
		t.Fatalf("12 PM: %+v", e)
	}
	// Steps go around.
	m := newSegmentEditor(TimeOfDay{Minute: 59}, TimeMinute, HourCycle23)
	m.selectSegment(SegmentMinute)
	m.step(1)
	if m.time.Minute != 0 {
		t.Fatalf("step past 59: %+v", m)
	}
}

func TestCalendarStopSkipsDisabledToday(t *testing.T) {
	today := date(2026, 1, 15)
	var g *calendarGrid
	var cx *core.Scope
	nsgotest.Start(t, func(s *core.Scope) core.Node {
		cx = s
		g = newCalendarGrid(s, CalendarConfig{DisabledMatcher: func(day time.Time) bool { return day.Equal(today) }},
			func() DateValue { return DateValue{} })
		return core.View{}
	}, nsgotest.WallTime(today))
	got := core.Untracked(cx, g.stop)
	if g.disabled(got) {
		t.Fatalf("stop is a day the calendar disables: %v", got)
	}
	if want := date(2026, 1, 1); got != want {
		t.Fatalf("stop = %v, want the first enabled day %v", got, want)
	}
}

func TestCalendarOpensOnTheDefaultMonth(t *testing.T) {
	today := date(2026, 1, 15)
	for _, c := range []struct {
		value DateValue
		month time.Time
		want  time.Time
	}{
		{DateValue{}, time.Time{}, date(2026, 1, 1)},
		{DateValue{}, date(2026, 9, 20), date(2026, 9, 1)},
		{DateValue{Start: date(2025, 3, 4)}, date(2026, 9, 20), date(2025, 3, 1)},
	} {
		var g *calendarGrid
		var cx *core.Scope
		nsgotest.Start(t, func(s *core.Scope) core.Node {
			cx = s
			g = newCalendarGrid(s, CalendarConfig{DefaultMonth: c.month}, func() DateValue { return c.value })
			return core.View{}
		}, nsgotest.WallTime(today))
		if got := core.Untracked(cx, g.page.Get); got != c.want {
			t.Errorf("value %v, DefaultMonth %v: page = %v, want %v", c.value.Start, c.month, got, c.want)
		}
	}
}

func desktopAt(today time.Time) []nsgotest.Option {
	return []nsgotest.Option{nsgotest.WallTime(today), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS})}
}

// A controlled calendar shows its value, not a pick OnChange rejected: no
// day, range or month it would have moved to.
func TestCalendarControlledKeepsItsValueWhenAPickIsRejected(t *testing.T) {
	oct9 := date(2026, 10, 9)
	for _, c := range []struct {
		name  string
		value DateValue
	}{
		{"single", DateValue{Start: oct9}},
		{"range", DateValue{Range: true, Start: oct9, End: date(2026, 10, 12)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var day func(time.Time) string
			var picks []DateValue
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				day = func(d time.Time) string { return "label:" + locales.CalendarDay(cx, d) }
				return Calendar{Range: c.value.Range, Value: func() DateValue { return c.value },
					OnChange: func(v DateValue) { picks = append(picks, v) }}
			}, desktopAt(oct9)...)
			app.Press(day(date(2026, 10, 20)))
			if c.value.Range {
				// Half a range is the grid's own until its end is picked.
				if !app.Find(day(date(2026, 10, 20))).Props.Selected || app.Find(day(oct9)).Props.Selected {
					t.Fatal("half a range does not show its start alone")
				}
				app.Press(day(date(2026, 10, 22)))
			}
			if len(picks) != 1 {
				t.Fatalf("OnChange heard %v", picks)
			}
			if !app.Find(day(oct9)).Props.Selected || app.Find(day(date(2026, 10, 22))).Props.Selected || app.Find(day(date(2026, 10, 20))).Props.Selected {
				t.Fatal("the calendar shows the rejected pick")
			}
			// November's first day, outside October's weeks, turns no month
			// as a rejected pick, a range's end too.
			if c.value.Range {
				app.Press(day(date(2026, 10, 20)))
			}
			app.Press(day(date(2026, 11, 1)))
			if !app.Exists(day(oct9)) || !app.Find(day(oct9)).Props.Selected {
				t.Fatal("a rejected pick outside the month turned it")
			}
		})
	}
}

// A YearRange whose start is not before its end is the default 100 years.
func TestCalendarDegenerateYearRangeFallsBack(t *testing.T) {
	today := date(2026, 10, 9)
	for _, r := range [][2]int{{2025, 2025}, {2030, 2020}, {math.MinInt, math.MinInt}} {
		app := nsgotest.Start(t, func(*core.Scope) core.Node { return Calendar{YearRange: r} }, desktopAt(today)...)
		app.Press("label:2026")
		if !app.Exists("label:2016") || !app.Exists("label:2035") {
			t.Fatalf("%v: the year view does not show 2016 to 2035", r)
		}
		app.Press("label:2030")
		if !app.Exists("label:2030") {
			t.Fatalf("%v: picking 2030 does not show it", r)
		}
	}
}

// A day that keeps the focus as the year view replaces the days, as a
// click on a toggle that takes no focus leaves it, binds no keys there.
func TestCalendarLeavingTheDaysReleasesTheirKeys(t *testing.T) {
	today := date(2026, 10, 9)
	var day func(time.Time) string
	var picks []DateValue
	var view *core.Signal[calendarMode]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		day = func(d time.Time) string { return "label:" + locales.CalendarDay(cx, d) }
		g := newCalendarGrid(cx, CalendarConfig{}, func() DateValue { return DateValue{} })
		view = g.view
		return core.View{Children: g.nodes(func(v DateValue) { picks = append(picks, v) })}
	}, desktopAt(today)...)
	app.Focus(day(today))
	app.Post(func() { view.Set(calendarYears) })
	app.Settle()
	for _, k := range []string{"enter", "space", "right", "pagedown"} {
		app.Key(k)
	}
	if len(picks) != 0 {
		t.Fatalf("keys of the hidden days picked %v", picks)
	}
	app.Post(func() { view.Set(calendarDays) })
	app.Settle()
	if !app.Exists(day(today)) {
		t.Fatal("keys of the hidden days turned the month")
	}
}
