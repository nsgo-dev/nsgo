package ui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestNumberInput steps the value with its buttons up to the range's
// end, reads what is typed to the step, gives back text that is no
// number, and scrubs with a drag across its handle.
func TestNumberInput(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var value *core.Signal[float64]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			value = core.NewSignal(cx, 1.5)
			return NumberInput{TestID: "number", Label: "Opacity", Value: value.Get, OnChange: value.Set, Min: 0, Max: 2, Step: 0.5,
				Leading: lucide.SlidersHorizontal, IncrementLabel: "Increase", DecrementLabel: "Decrease"}
		})
		if got := app.Find("label:Opacity").Text; got != "1.5" {
			t.Fatalf("the field shows %q, want 1.5", got)
		}
		app.Press("label:Increase")
		if value.Get() != 2 || !app.Find("label:Increase").Props.Disabled {
			t.Fatalf("value = %v; want 2 with the increase button disabled at the end", value.Get())
		}
		app.Clear("label:Opacity")
		app.Type("label:Opacity", "0.7")
		app.Submit("label:Opacity")
		if value.Get() != 0.5 {
			t.Fatalf("typed 0.7 gave %v, want 0.5 on the step", value.Get())
		}
		app.Clear("label:Opacity")
		app.Type("label:Opacity", "lots")
		app.Submit("label:Opacity")
		if got := app.Find("label:Opacity").Text; value.Get() != 0.5 || got != "0.5" {
			t.Fatalf("text that is no number left %v showing %q", value.Get(), got)
		}
		app.Pan("number-scrub", core.Point{X: 4}, core.Point{X: 9})
		if value.Get() != 1.5 {
			t.Fatalf("a scrub of two steps gave %v, want 1.5", value.Get())
		}
	})
}

// TestNumberInputSubmit tells the app of Return once, with the value the field holds by then, and not of text that is no number.
func TestNumberInputSubmit(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var value *core.Signal[float64]
		var sent []float64
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			value = core.NewSignal(cx, 10.0)
			return NumberInput{Label: "Batch size", Value: value.Get, OnChange: value.Set, Min: 1, Max: 100, OnSubmit: func(v float64) {
				if v != value.Get() {
					t.Errorf("OnSubmit got %v before OnChange gave %v", v, value.Get())
				}
				sent = append(sent, v)
			}}
		})
		app.Submit("label:Batch size")
		for _, typed := range []string{"25", "4000", "many"} {
			app.Clear("label:Batch size")
			app.Type("label:Batch size", typed)
			app.Submit("label:Batch size")
		}
		if want := []float64{10, 25, 100}; !slices.Equal(sent, want) {
			t.Fatalf("Return sent %v, want %v", sent, want)
		}
	})
}

// TestNumberInputKeys steps the focused field with the arrow keys.
func TestNumberInputKeys(t *testing.T) {
	var value *core.Signal[float64]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 3.0)
		return NumberInput{Label: "Count", Value: value.Get, OnChange: value.Set}
	})
	app.Focus("label:Count")
	app.Key("up")
	app.Key("up")
	app.Key("down")
	if value.Get() != 4 || app.Find("label:Count").Text != "4" {
		t.Fatalf("value = %v, want 4", value.Get())
	}
}

func TestNumberInputPrecision(t *testing.T) {
	const field = "label:Gravity"
	var value *core.Signal[float64]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 9.81)
		return NumberInput{TestID: "gravity", Label: "Gravity", Value: value.Get, OnChange: value.Set,
			Min: 0, Max: 100, Step: 0.1, Precision: 0.01, IncrementLabel: "Increase", LeadingText: "g"}
	})
	checkNumberInputValue(t, app, value, field, 9.81, "9.81")
	app.Post(func() { value.Set(9.8) })
	app.Settle()
	app.Clear(field)
	app.Type(field, "9.81")
	app.Submit(field)
	checkNumberInputValue(t, app, value, field, 9.81, "9.81")

	app.Press("label:Increase")
	checkNumberInputValue(t, app, value, field, 9.91, "9.91")
	app.Focus(field)
	app.Key("down")
	checkNumberInputValue(t, app, value, field, 9.81, "9.81")
	app.Pan("gravity-scrub", core.Point{X: 3}, core.Point{X: 4})
	checkNumberInputValue(t, app, value, field, 9.91, "9.91")
}

func TestNumberInputPrecisionFromMin(t *testing.T) {
	const field = "label:Offset"
	var value *core.Signal[float64]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 0.005)
		return NumberInput{Label: "Offset", Value: value.Get, OnChange: value.Set,
			Min: 0.005, Max: 100, Step: 0.1, Precision: 0.01}
	})
	app.Clear(field)
	app.Type(field, "9.811")
	app.Submit(field)
	checkNumberInputValue(t, app, value, field, 9.815, "9.815")
}

func TestNumberInputSnapFallbackFractionalMin(t *testing.T) {
	for _, tc := range []struct {
		name           string
		min, max, step float64
		start          float64
		startText      string
		typeExact      string
		wantExact      float64
		wantExactText  string
		typeSnap       string
		wantSnap       float64
		wantSnapText   string
	}{
		{
			name:          "positive_origin",
			min:           0.25,
			max:           5.25,
			step:          1,
			start:         0.25,
			startText:     "0.25",
			typeExact:     "1.25",
			wantExact:     1.25,
			wantExactText: "1.25",
			typeSnap:      "1.8",
			wantSnap:      2.25,
			wantSnapText:  "2.25",
		},
		{
			name:          "negative_origin",
			min:           -2.25,
			max:           2.25,
			step:          1,
			start:         -2.25,
			startText:     "-2.25",
			typeExact:     "-1.25",
			wantExact:     -1.25,
			wantExactText: "-1.25",
			typeSnap:      "0.6",
			wantSnap:      0.75,
			wantSnapText:  "0.75",
		},
	} {
		for _, precision := range []float64{0, tc.step} {
			mode := "implicit_step"
			if precision != 0 {
				mode = "explicit_precision"
			}
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				const field = "label:Offset"
				var value *core.Signal[float64]
				app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
					value = core.NewSignal(cx, tc.start)
					return core.View{Children: []core.Node{
						NumberInput{Label: "Offset", Value: value.Get, OnChange: value.Set,
							Min: tc.min, Max: tc.max, Step: tc.step, Precision: precision},
						core.Input{TestID: "other", Label: "Other"},
					}}
				})
				checkNumberInputValue(t, app, value, field, tc.start, tc.startText)

				// Commit via Enter on an exact grid value.
				app.Focus(field)
				app.Clear(field)
				app.Type(field, tc.typeExact)
				app.Submit(field)
				checkNumberInputValue(t, app, value, field, tc.wantExact, tc.wantExactText)

				// Commit via blur on an off-grid value.
				app.Focus(field)
				app.Clear(field)
				app.Type(field, tc.typeSnap)
				app.Focus("id:other")
				checkNumberInputValue(t, app, value, field, tc.wantSnap, tc.wantSnapText)
			})
		}
	}

	t.Run("no_snap_fractional_min", func(t *testing.T) {
		const field = "label:Offset"
		var value *core.Signal[float64]
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			value = core.NewSignal(cx, 0.25)
			return NumberInput{Label: "Offset", Value: value.Get, OnChange: value.Set,
				Min: 0.25, Max: 5.25, Step: 1, NoSnap: true}
		})
		app.Clear(field)
		app.Type(field, "1.375")
		app.Submit(field)
		checkNumberInputValue(t, app, value, field, 1.375, "1.375")

		app.Clear(field)
		app.Type(field, "0.1")
		app.Submit(field)
		checkNumberInputValue(t, app, value, field, 0.25, "0.25")
	})

	t.Run("custom_format_fractional_min", func(t *testing.T) {
		const field = "label:Offset"
		var value *core.Signal[float64]
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			value = core.NewSignal(cx, 0.25)
			return NumberInput{Label: "Offset", Value: value.Get, OnChange: value.Set,
				Min: 0.25, Max: 5.25, Step: 1,
				Format: func(v float64) string { return fmt.Sprintf("%.2f u", v) },
				Parse: func(s string) (float64, bool) {
					v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "u")), 64)
					return v, err == nil
				}}
		})
		checkNumberInputValue(t, app, value, field, 0.25, "0.25 u")
		app.Clear(field)
		app.Type(field, "1.25")
		app.Submit(field)
		checkNumberInputValue(t, app, value, field, 1.25, "1.25 u")
		app.Clear(field)
		app.Type(field, "1.8")
		app.Submit(field)
		checkNumberInputValue(t, app, value, field, 2.25, "2.25 u")
	})
}

func TestNumberInputNoSnap(t *testing.T) {
	const field = "label:Gravity"
	var value *core.Signal[float64]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 9.8)
		return NumberInput{Label: "Gravity", Value: value.Get, OnChange: value.Set,
			Min: 0, Max: 100, Step: 0.1, NoSnap: true}
	})
	app.Clear(field)
	app.Type(field, "9.8123")
	app.Submit(field)
	checkNumberInputValue(t, app, value, field, 9.8123, "9.8123")

	// Stepping starts from the committed value, not the unsubmitted draft.
	app.Clear(field)
	app.Type(field, "15")
	app.Key("up")
	checkNumberInputValue(t, app, value, field, 9.9123, "9.9123")

	app.Clear(field)
	app.Type(field, "120")
	app.Submit(field)
	checkNumberInputValue(t, app, value, field, 100, "100")
}

func TestNumberInputInvalidPrecisionUsesStep(t *testing.T) {
	for name, precision := range map[string]float64{
		"negative": -0.01,
		"nan":      math.NaN(),
		"infinite": math.Inf(1),
	} {
		t.Run(name, func(t *testing.T) {
			const field = "label:Value"
			var value *core.Signal[float64]
			app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
				value = core.NewSignal(cx, 1.0)
				return NumberInput{Label: "Value", Value: value.Get, OnChange: value.Set,
					Min: 0, Max: 100, Step: 0.1, Precision: precision}
			})
			app.Clear(field)
			app.Type(field, "9.87")
			app.Submit(field)
			checkNumberInputValue(t, app, value, field, 9.9, "9.9")
		})
	}
}

func checkNumberInputValue(t *testing.T, app *nsgotest.App, value *core.Signal[float64], field string, want float64, wantText string) {
	t.Helper()
	var got float64
	app.Post(func() { got = value.Get() })
	app.Settle()
	if text := app.Find(field).Text; got != want || text != wantText {
		t.Fatalf("value = %v, shown %q; want %v, shown %q", got, text, want, wantText)
	}
}

// TestNumberInputNarrowWidthKeepsSteppers gives the input a width that fits the desktop's chevron column but not the touch form's square buttons, and finds both forms holding every part of the input inside it.
func TestNumberInputNarrowWidthKeepsSteppers(t *testing.T) {
	headless(t)
	eachMode(t, func(t *testing.T, e core.Environment, m mode, device, _ bool) {
		touch := m == on || m == auto && device
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			SetAdapt(cx, Adapt{Touch: TouchMode(m)})
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				NumberInput{TestID: "number", Label: "Count", Value: func() float64 { return 5 }, OnChange: func(float64) {}, Min: 1, Max: 20, Step: 1,
					Style: core.Style{Width: core.Pt(96)}},
			}}
		})
		input := app.Find("id:number")
		field := input.WindowFrame()
		for _, part := range input.Children {
			if f := part.WindowFrame(); f.Origin.X+f.Size.Width > field.Origin.X+field.Size.Width+0.5 {
				t.Fatalf("a part %v runs past the input %v", f, field)
			}
		}
		if !touch && field.Size.Width != 96 {
			t.Fatalf("the desktop input is %v wide, want the app's 96", field.Size.Width)
		}
	})
}

// TestNumberInputLive reports a number in range as it is typed, without
// reporting one out of range, and still rounds and holds it on commit.
func TestNumberInputLiveReportsTypedNumbers(t *testing.T) {
	var value *core.Signal[float64]
	var reported []float64
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 1.0)
		return NumberInput{TestID: "number", Label: "Count", Value: value.Get, OnChange: func(v float64) {
			reported = append(reported, v)
			value.Set(v)
		}, Min: 1, Max: 100, Live: true}
	})
	app.Clear("label:Count")
	app.Type("label:Count", "8")
	if len(reported) != 1 || reported[0] != 8 || value.Get() != 8 {
		t.Fatalf("typing 8 reported %v, value = %v; want [8] and 8", reported, value.Get())
	}
	if got := app.Find("label:Count").Text; got != "8" {
		t.Fatalf("the field shows %q while typing, want 8", got)
	}
	app.Clear("label:Count")
	app.Type("label:Count", "200")
	if len(reported) == 0 || reported[len(reported)-1] != 20 {
		t.Fatalf("typing 200 reported %v; want the last in-range value 20 and no 200", reported)
	}
	if got := app.Find("label:Count").Text; got != "200" {
		t.Fatalf("the field shows %q while typing 200, want the text left alone", got)
	}
	app.Submit("label:Count")
	if value.Get() != 100 || app.Find("label:Count").Text != "100" {
		t.Fatalf("after Return value = %v showing %q, want 100 clamped", value.Get(), app.Find("label:Count").Text)
	}
}

// Without Live, typing does not call OnChange until the field is left or
// Return pressed.
func TestNumberInputWithoutLiveReportsOnCommit(t *testing.T) {
	var value *core.Signal[float64]
	reported := 0
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 1.0)
		return NumberInput{TestID: "number", Label: "Count", Value: value.Get, OnChange: func(v float64) {
			reported++
			value.Set(v)
		}, Min: 1, Max: 100}
	})
	app.Clear("label:Count")
	app.Type("label:Count", "8")
	if reported != 0 || value.Get() != 1 {
		t.Fatalf("typing without Live reported %d times, value = %v; want 0 and 1", reported, value.Get())
	}
	app.Submit("label:Count")
	if reported != 1 || value.Get() != 8 {
		t.Fatalf("after Return reported %d times, value = %v; want 1 and 8", reported, value.Get())
	}
}
