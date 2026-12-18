package main

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// symbolText is a platform with every SF Symbol, square at its point
// size, for the Symbol playground to show natively headless.
type symbolText struct{ core.ApproxTextEngine }

func (symbolText) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	return driver.SymbolMetrics{Size: driver.Size{Width: c.Size, Height: c.Size}}, true
}

// TestIconPage shows the curated icons, and the symbols' SVGs where the
// platform has no SF Symbols.
func TestIconPage(t *testing.T) {
	app := startDesktop(t)
	open(app, "Icon")
	for i := range iconSet {
		if v := app.Find(fmt.Sprintf("id:icons >> id:icon-%d", i)); v.Frame.Size.Height != 24 {
			t.Fatalf("icon %d is %v, want the 24-point font size", i, v.Frame.Size)
		}
	}
	if v := app.Find("id:symbol"); v.Component != "" {
		t.Fatalf("the symbol mounted %q without SF Symbols", v.Component)
	}
	app.Press("id:play-Bounce")
	app.Find("id:symbol-Palette")
}

// TestSymbolPlaygroundKnobs sets the symbol's props through its knobs.
func TestSymbolPlaygroundKnobs(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("fakes the platform's symbols headless")
	}
	app := startDesktop(t, nsgotest.TextEngine(symbolText{}))
	open(app, "Icon")
	config := func() driver.SymbolConfig {
		t.Helper()
		v := app.Find("id:symbol")
		c, ok := v.NativeProps["symbol"].(driver.SymbolConfig)
		if v.Component != driver.SymbolComponent || !ok {
			t.Fatalf("the symbol is %q with %v", v.Component, v.NativeProps)
		}
		return c
	}
	if c := config(); c.Name != "heart.fill" || c.Size != 48 || c.Weight != 400 {
		t.Fatalf("first config %+v", c)
	}
	app.Press("id:knob-Name")
	app.Press("id:knob-Name-1")
	app.Press("id:knob-Effect")
	app.Press("id:knob-Effect-1")
	if c := config(); c.Name != "star.fill" || c.Effect != core.SymbolPulse {
		t.Fatalf("after the knobs: %+v", c)
	}
	app.Press("role:tab Palette")
	app.Press("role:tab Danger, Accent")
	if c := config(); c.Mode != core.SymbolPalette || len(c.Colors) != 2 {
		t.Fatalf("palette config %+v", c)
	}
}
