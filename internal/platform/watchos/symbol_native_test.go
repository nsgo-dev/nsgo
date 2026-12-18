//go:build ios && nsgotest

package watchos_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/watchos"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWatchOSSymbolsMeasure measures real symbols with watchOS's UIImage.
func TestWatchOSSymbolsMeasure(t *testing.T) {
	heart, ok := watchos.MeasureSymbolForTest(driver.SymbolConfig{Name: "heart.fill", Size: 20, Weight: driver.FontWeightNormal})
	if !ok || heart.Size.Width <= 0 || heart.Size.Height <= 0 {
		t.Fatalf("heart.fill = %+v, %v", heart, ok)
	}
	if heart.Baseline <= 0 || heart.Baseline >= heart.Size.Height {
		t.Errorf("heart.fill's baseline %v is not inside its height %v", heart.Baseline, heart.Size.Height)
	}
	large, _ := watchos.MeasureSymbolForTest(driver.SymbolConfig{Name: "heart.fill", Size: 40, Weight: driver.FontWeightNormal})
	if large.Size.Height <= heart.Size.Height*1.5 {
		t.Errorf("at 40 points heart.fill is %v, at 20 %v", large.Size, heart.Size)
	}
	if _, ok := watchos.MeasureSymbolForTest(driver.SymbolConfig{Name: "nsgo.no-such-symbol", Size: 20}); ok {
		t.Error("measured a symbol the system has not")
	}
}

// TestWatchOSSymbolsShowNatively mounts symbols as the host's
// Image(systemName:) nodes, a missing one as its SVG, plays a one-shot
// effect and replaces a name.
func TestWatchOSSymbolsShowNatively(t *testing.T) {
	var ref core.Ref
	var name *core.Signal[string]
	red, blue := core.RGB(0xff3b30), core.RGB(0x0a84ff)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		name = core.NewSignal(cx, "heart.fill")
		row := func(icons ...core.Node) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: icons}
		}
		return core.View{Style: core.Style{FontSize: 24, Color: core.RGB(0xffffff), AlignItems: core.AlignStart, Gap: 8,
			Padding: core.All(12)}, Children: []core.Node{
			row(
				core.Icon{TestID: "heart", Ref: &ref, SVGFunc: lucide.Heart, SymbolFunc: func() *core.Symbol {
					return &core.Symbol{Name: name.Get(), Colors: []core.Color{red}}
				}},
				core.Icon{TestID: "speaker", SVGFunc: lucide.Volume2, Symbol: &core.Symbol{Name: "speaker.wave.3.fill",
					Mode: core.SymbolHierarchical, Variable: true, Value: 0.5}},
				core.Icon{TestID: "palette", SVGFunc: lucide.Cloud, Symbol: &core.Symbol{Name: "cloud.sun.rain.fill",
					Mode: core.SymbolPalette, Colors: []core.Color{core.RGB(0xffffff), core.RGB(0xffcc00), blue}}},
				core.Icon{TestID: "multicolor", SVGFunc: lucide.Sun, Symbol: &core.Symbol{Name: "sun.max.fill", Mode: core.SymbolMulticolor}},
			),
			row(
				core.Icon{TestID: "bold", SVGFunc: lucide.Star, Symbol: &core.Symbol{Name: "star.fill", Weight: core.FontWeightBold, Scale: core.SymbolScaleLarge}},
				core.Icon{TestID: "pulse", SVGFunc: lucide.Wifi, Symbol: &core.Symbol{Name: "wifi", Effect: core.SymbolVariableColor}},
				core.Icon{TestID: "missing", SVGFunc: lucide.Heart, Symbol: &core.Symbol{Name: "nsgo.no-such-symbol"}},
			),
			core.Text{Spans: []core.Span{{Content: "Done "}, {Attachment: core.Icon{TestID: "inline", SVGFunc: lucide.CircleCheck,
				Symbol: &core.Symbol{Name: "checkmark.circle.fill", Mode: core.SymbolHierarchical, Colors: []core.Color{core.RGB(0x30d158)}}}}},
				Style: core.Style{FontSize: 17}},
		}}
	}, nsgotest.Environment(core.Environment{FontScale: 1}))
	app.WaitFor("id:heart", 5*time.Second)
	for _, id := range []string{"heart", "speaker", "palette", "multicolor", "bold", "pulse", "inline"} {
		v := app.Find("id:" + id)
		if v.Component != driver.SymbolComponent || v.Frame.Size.Width <= 0 || v.Frame.Size.Height <= 0 {
			t.Fatalf("%s mounted %q at %v, want a native symbol", id, v.Component, v.Frame)
		}
	}
	if v := app.Find("id:missing"); v.Component != "" {
		t.Fatalf("a missing symbol mounted %q, want its SVG", v.Component)
	}
	if got, ok := watchos.SymbolForTest("speaker"); !ok || got.Name != "speaker.wave.3.fill" || !got.Variable || got.Value != 0.5 ||
		got.Mode != core.SymbolHierarchical || got.Size != 24 || len(got.Colors) != 1 || got.Colors[0] != core.RGB(0xffffff) {
		t.Fatalf("the host shows %+v, %v", got, ok)
	}
	app.Screenshot("watch-symbols")

	// A one-shot effect plays on the host without disturbing what it shows.
	app.Post(func() { ref.PlaySymbolEffect(core.SymbolBounce) })
	app.Settle()
	app.Post(func() { name.Set("star.fill") })
	app.Settle()
	if got, _ := watchos.SymbolForTest("heart"); got.Name != "star.fill" {
		t.Fatalf("the host shows %q after the name changed", got.Name)
	}
	app.Screenshot("watch-symbols-replaced")
}
