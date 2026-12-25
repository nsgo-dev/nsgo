//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFontStyleEmitsVariationAndFeatureSettings(t *testing.T) {
	base := driver.TextStyle{
		Font: driver.Font{
			Family:  "Inter",
			Size:    16,
			Weight:  400,
			Variant: driver.FontTabularNums,
		},
	}
	css := fontStyle(base)
	if css["font-variation-settings"] != "normal" {
		t.Errorf("base font-variation-settings = %q, want normal", css["font-variation-settings"])
	}
	if css["font-feature-settings"] != "normal" {
		t.Errorf("base font-feature-settings = %q, want normal", css["font-feature-settings"])
	}
	if css["font-variant-numeric"] != "tabular-nums" {
		t.Errorf("base font-variant-numeric = %q, want tabular-nums", css["font-variant-numeric"])
	}

	rich := driver.TextStyle{
		Font: driver.Font{
			Family:   "Inter",
			Size:     16,
			Weight:   400,
			Variant:  driver.FontTabularNums,
			Axes:     map[string]float32{"wdth": 75, "opsz": 16},
			Features: map[string]int{"ss01": 1, "zero": 1, "tnum": 0},
		},
	}
	rcss := fontStyle(rich)
	if got, want := rcss["font-variation-settings"], `"opsz" 16, "wdth" 75`; got != want {
		t.Errorf("font-variation-settings = %q, want %q", got, want)
	}
	if got, want := rcss["font-feature-settings"], `"ss01" 1, "tnum" 0, "zero" 1`; got != want {
		t.Errorf("font-feature-settings = %q, want %q", got, want)
	}
	if _, ok := canvasFont(rich); ok {
		t.Error("canvasFont should decline styles with Axes or Features so the DOM measures them")
	}
}

func TestFontStyleSetsFontSmoothing(t *testing.T) {
	style := driver.TextStyle{Font: driver.Font{Size: 16, Weight: 400}}
	if css := fontStyle(style); css["-webkit-font-smoothing"] != "auto" || css["-moz-osx-font-smoothing"] != "auto" {
		t.Errorf("default smoothing = %q, %q, want auto", css["-webkit-font-smoothing"], css["-moz-osx-font-smoothing"])
	}
	style.Antialiased = true
	if css := fontStyle(style); css["-webkit-font-smoothing"] != "antialiased" || css["-moz-osx-font-smoothing"] != "grayscale" {
		t.Errorf("antialiased smoothing = %q, %q, want antialiased, grayscale", css["-webkit-font-smoothing"], css["-moz-osx-font-smoothing"])
	}
}

func TestFontStyleEmitsZigzagSVGBackground(t *testing.T) {
	style := driver.TextStyle{
		Font:                driver.Font{Size: 16, Weight: 400},
		Color:               driver.RGB(0x222222),
		Decoration:          driver.TextDecorationUnderline,
		DecorationStyle:     driver.DecorationZigzag,
		DecorationColor:     driver.RGB(0xdd2222),
		DecorationThickness: 0.7,
	}
	css := fontStyle(style)
	if css["text-decoration-line"] != "none" {
		t.Errorf("text-decoration-line = %q, want none for SVG zigzag", css["text-decoration-line"])
	}
	if css["background-image"] == "" || css["background-repeat"] != "repeat-x" || css["box-decoration-break"] != "clone" {
		t.Errorf("zigzag CSS = %+v", css)
	}
}
