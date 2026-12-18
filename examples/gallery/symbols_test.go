package main

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// symbolText is a platform with every SF Symbol, square at its point
// size, for the Symbol playground to show natively headless.
type symbolText struct{ core.ApproxTextEngine }

func (symbolText) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	return driver.SymbolMetrics{Size: driver.Size{Width: c.Size, Height: c.Size}}, true
}

// TestIconPage shows the curated icons, and the symbol natively on macOS
// and as its SVG where the platform has no SF Symbols.
func TestIconPage(t *testing.T) {
	app := startDesktop(t)
	open(app, "Icon")
	for i := range iconSet {
		if v := app.Find(fmt.Sprintf("id:icons >> id:icon-%d", i)); v.Frame.Size.Height != 24 {
			t.Fatalf("icon %d is %v, want the 24-point font size", i, v.Frame.Size)
		}
	}
	want := ""
	if nsgotest.Target() == "macos" {
		want = driver.SymbolComponent
	}
	if v := app.Find("id:symbol"); v.Component != want {
		t.Fatalf("the symbol mounted %q, want %q", v.Component, want)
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

// TestSymbolInlineOnTheBaseline shows a symbol inside a line of text,
// natively where the platform has SF Symbols, its bottom below the
// baseline an SVG icon's bottom sits on.
func TestSymbolInlineOnTheBaseline(t *testing.T) {
	var svgText, svgIcon, symbolText, symbolIcon core.Ref
	line := func(text *core.Ref, icon core.Icon) core.Node {
		return core.Text{Ref: text, Spans: []core.Span{{Content: "Done "}, {Attachment: icon}}}
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FontSize: 17, AlignItems: core.AlignStart}, Children: []core.Node{
			line(&svgText, core.Icon{Ref: &svgIcon, SVGFunc: lucide.CircleCheck}),
			line(&symbolText, core.Icon{Ref: &symbolIcon, TestID: "symbol", SVGFunc: lucide.CircleCheck,
				Symbol: &core.Symbol{Name: "checkmark.circle.fill", Mode: core.SymbolHierarchical}}),
		}}
	}, nsgotest.Size(400, 200))
	symbol := app.Find("id:symbol")
	switch nsgotest.Target() {
	case "macos", "ios_simulator", "tvos_simulator", "watchos_simulator":
		if symbol.Component != driver.SymbolComponent {
			t.Fatalf("the inline symbol mounted %q, want the native symbol", symbol.Component)
		}
	default:
		if symbol.Component != "" {
			t.Fatalf("the inline symbol mounted %q without SF Symbols", symbol.Component)
		}
		return
	}
	// The SVG's bottom is its line's baseline; the symbol's alignment
	// rectangle puts its own bottom below the same baseline.
	var boxes [4]driver.Bounds
	var placed bool
	app.Post(func() {
		placed = true
		for i, r := range []*core.Ref{&svgText, &svgIcon, &symbolText, &symbolIcon} {
			b, ok := r.Bounds()
			boxes[i], placed = b, placed && ok
		}
	})
	app.Settle()
	if !placed {
		t.Fatal("the texts and icons have no bounds")
	}
	bottom := func(icon, text driver.Bounds) driver.Points {
		return icon.Origin.Y + icon.Size.Height - text.Origin.Y
	}
	descent := bottom(boxes[3], boxes[2]) - bottom(boxes[1], boxes[0])
	if h := boxes[3].Size.Height; descent <= 0 || descent >= h/2 {
		t.Fatalf("the inline symbol %v sits %v below the baseline (SVG %v)", boxes[3], descent, boxes[1])
	}
}

// TestWatchIconPage shows the Icon page's symbols natively on an Apple
// Watch, through the host's SwiftUI Image(systemName:), plays a one-shot
// effect and replaces a name.
func TestWatchIconPage(t *testing.T) {
	app := startWatch(t, Root)
	// The index culls what is far below the screen: scroll near the entry.
	app.Scroll("id:nav-Text", 160)
	app.ScrollIntoView("id:nav-Icon")
	app.Press("id:nav-Icon")
	for _, id := range []string{"symbol", "symbol-Palette", "symbol-Multicolor"} {
		if v := app.Find("id:" + id); v.Component != driver.SymbolComponent {
			t.Fatalf("%s mounted %q, want the native symbol", id, v.Component)
		}
	}
	app.Press("id:play-Bounce")
	app.Press("id:next-name")
	v := app.Find("id:symbol")
	if c, _ := v.NativeProps["symbol"].(driver.SymbolConfig); c.Name != "star.fill" || len(v.NativeCommands) != 1 {
		t.Fatalf("the symbol shows %q after the name changed, having run %v", c.Name, v.NativeCommands)
	}
	app.Screenshot("watch-icon-page")
	app.ScrollIntoView("id:symbol-inline")
	if v := app.Find("id:symbol-Rotate"); v.Component != driver.SymbolComponent {
		t.Fatalf("the rotating symbol mounted %q, want the native symbol", v.Component)
	}
	app.Screenshot("watch-icon-page-effects")
}
