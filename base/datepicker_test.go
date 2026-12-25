package base

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A picker's presets are one stop of Tab, the arrows moving between them,
// and Return chooses one and closes the popup as a press does.
func TestDatePickerPresetsAreOneTabStop(t *testing.T) {
	today := date(2026, 10, 9)
	presets := []DatePreset{
		{Label: "Today", Value: DateValue{Start: today}},
		{Label: "Yesterday", Value: DateValue{Start: date(2026, 10, 8)}},
		{Label: "Last week", Value: DateValue{Start: date(2026, 10, 2)}},
	}
	var picks []DateValue
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return DatePicker{Label: "Date", TestID: "picker", Presets: presets, DefaultOpen: true,
			OnChange: func(v DateValue) { picks = append(picks, v) }}
	}, desktopAt(today)...)
	stops := func() (n int) {
		for _, p := range presets {
			if app.Find("label:" + p.Label).Props.Focusable {
				n++
			}
		}
		return n
	}
	if n := stops(); n != 1 {
		t.Fatalf("%d presets are stops of Tab", n)
	}
	app.Focus("label:Today")
	app.Key("end")
	if !app.Find("label:Last week").Focused {
		t.Fatal("End does not reach the last preset")
	}
	app.Key("home")
	app.Key("down")
	if !app.Find("label:Yesterday").Focused || stops() != 1 {
		t.Fatal("Down does not move to the next preset alone")
	}
	if len(picks) != 0 {
		t.Fatalf("moving between presets chose %v", picks)
	}
	app.Key("enter")
	if len(picks) != 1 || picks[0] != presets[1].Value {
		t.Fatalf("Return chose %v", picks)
	}
	if app.Exists("label:Today") {
		t.Fatal("choosing a preset does not close the popup")
	}
}

// Delete and Backspace clear a set value, half a range included, and
// report nothing for an empty one.
func TestDatePickerClearsOnlyAValue(t *testing.T) {
	for _, c := range []struct {
		name  string
		value DateValue
		want  int
	}{
		{"empty", DateValue{}, 0},
		{"empty range", DateValue{Range: true}, 0},
		{"set", DateValue{Start: date(2026, 10, 9)}, 1},
		{"half a range", DateValue{Range: true, Start: date(2026, 10, 9)}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			var picks []DateValue
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return DatePicker{Label: "Date", TestID: "picker", Cleanable: true, Style: core.Style{Width: core.Pt(160), Height: core.Pt(28)}, Range: c.value.Range, DefaultValue: c.value,
					OnChange: func(v DateValue) { picks = append(picks, v) }}
			}, desktopAt(date(2026, 10, 9))...)
			app.Focus("id:picker")
			app.Key("delete")
			app.Key("backspace")
			if len(picks) != c.want {
				t.Fatalf("OnChange heard %v", picks)
			}
		})
	}
}
