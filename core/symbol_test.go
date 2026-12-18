package core

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fakeSymbols is a platform with SF Symbols: every name but "missing", a
// symbol 1.2 ems wide and as high as its point size, its baseline a fifth
// of it above its bottom. Larger scales and heavier weights do not change
// it.
type fakeSymbols struct {
	ApproxTextEngine
	measured []driver.SymbolConfig
}

func (f *fakeSymbols) MeasureSymbol(c driver.SymbolConfig) (driver.SymbolMetrics, bool) {
	f.measured = append(f.measured, c)
	if c.Name == "missing" {
		return driver.SymbolMetrics{}, false
	}
	return driver.SymbolMetrics{Size: Size{Width: c.Size * 1.2, Height: c.Size}, Baseline: c.Size / 5}, true
}

func newSymbolHost(t *testing.T, size Size, app func(cx *Scope) Node) (*host, *fakeSymbols) {
	t.Helper()
	h := newHost(t, size, nil)
	fake := &fakeSymbols{}
	h.tree = NewTree(h.root, wrappedFeatures{fake})
	h.tree.Resize(size, Geometry{})
	h.tree.Mount(app)
	return h, fake
}

// symbolConfig returns the symbol config b sends to the view testID names,
// and whether it sent one.
func symbolConfig(h *host, b *driver.MountBatch, testID string) (driver.SymbolConfig, bool) {
	h.t.Helper()
	id := h.find(testID).id
	for _, it := range b.Items {
		if it.Kind == driver.ItemNative && it.ID == id {
			c, ok := it.Native().Props["symbol"].(driver.SymbolConfig)
			if it.Native().Component != driver.SymbolComponent {
				h.t.Fatalf("component %q", it.Native().Component)
			}
			return c, ok
		}
	}
	return driver.SymbolConfig{}, false
}

func TestIconSymbolShowsNativelyWithItsConfig(t *testing.T) {
	parsed := 0
	svg := func() *SVG { parsed++; return nil }
	red, pink := RGB(0xff0000), RGB(0xffc0cb)
	h, _ := newSymbolHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		return View{Style: Style{FontSize: 20, FontWeight: FontWeightBold, Color: RGB(0x0000ff), AlignItems: AlignStart}, Children: []Node{
			Icon{TestID: "heart", SVGFunc: svg, Label: "Like", Symbol: &Symbol{
				Name: "heart.fill", Mode: SymbolPalette, Colors: []Color{red, pink}, Weight: FontWeightSemibold,
				Scale: SymbolScaleLarge, Variable: true, Value: 1.5, Effect: SymbolPulse,
			}},
			Icon{TestID: "plain", SVGFunc: svg, Symbol: &Symbol{Name: "star"}},
		}}
	})
	b := h.commit()
	if parsed != 0 {
		t.Fatalf("SVGFunc ran %d times on a platform with the symbols", parsed)
	}
	got, ok := symbolConfig(h, b, "heart")
	want := driver.SymbolConfig{Name: "heart.fill", Mode: SymbolPalette, Colors: []Color{red, pink}, Size: 20,
		Weight: FontWeightSemibold, Scale: SymbolScaleLarge, Variable: true, Value: 1, Effect: SymbolPulse}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("heart config = %+v, want %+v", got, want)
	}
	heart := h.find("heart")
	if heart.kind != driver.KindNative || heart.frame.Size != (Size{Width: 24, Height: 20}) {
		t.Fatalf("heart is kind %v of size %v, want a native view of 24×20", heart.kind, heart.frame.Size)
	}
	if heart.props.Label != "Like" || heart.props.Role != RoleImage {
		t.Fatalf("heart props %+v, want the image role named Like", heart.props)
	}
	// A plain symbol takes the text's color and weight.
	got, _ = symbolConfig(h, b, "plain")
	want = driver.SymbolConfig{Name: "star", Colors: []Color{RGB(0x0000ff)}, Size: 20, Weight: FontWeightBold}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("plain config = %+v, want %+v", got, want)
	}
	if k := kinds(h.commit()); k[driver.ItemNative] != 0 {
		t.Fatalf("resent an unchanged symbol: %v", k)
	}
}

func TestIconSymbolFollowsInheritedTextStyle(t *testing.T) {
	var size *Signal[Points]
	var color *Signal[Color]
	h, _ := newSymbolHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		size, color = NewSignal(cx, Points(10)), NewSignal(cx, RGB(0x010203))
		return View{StyleFunc: func() Style { return Style{FontSize: size.Get(), Color: color.Get(), AlignItems: AlignStart} },
			Children: []Node{Icon{TestID: "icon", Symbol: &Symbol{Name: "bell"}}}}
	})
	h.commit()
	size.Set(30)
	b := h.commit()
	if got, _ := symbolConfig(h, b, "icon"); got.Size != 30 || h.find("icon").frame.Size != (Size{Width: 36, Height: 30}) {
		t.Fatalf("after the font grew: config %+v, frame %v", got, h.find("icon").frame.Size)
	}
	color.Set(RGB(0x090909))
	b = h.commit()
	if got, _ := symbolConfig(h, b, "icon"); !reflect.DeepEqual(got.Colors, []Color{RGB(0x090909)}) {
		t.Fatalf("after the color changed: %+v", got)
	}
}

func TestIconSymbolStyleSizeFitsIt(t *testing.T) {
	h, _ := newSymbolHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		return View{Style: Style{FontSize: 10, AlignItems: AlignStart}, Children: []Node{
			Icon{TestID: "sized", Style: Style{Width: Pt(48)}, Symbol: &Symbol{Name: "bell"}},
			View{Class: "[&_svg]:size-8", Children: []Node{Icon{TestID: "classed", Symbol: &Symbol{Name: "bell"}}}},
		}}
	})
	h.commit()
	if got := h.find("sized").frame.Size; got != (Size{Width: 48, Height: 40}) {
		t.Fatalf("a symbol 48 wide = %v, want its aspect kept at 48×40", got)
	}
	if got := h.find("classed").frame.Size; got != (Size{Width: 32, Height: 32}) {
		t.Fatalf("an svg selector sized the symbol %v, want 32×32", got)
	}
}

func TestIconSymbolFallsBackToItsSVG(t *testing.T) {
	doc := MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24z"/></svg>`))
	t.Run("missing symbol", func(t *testing.T) {
		h, _ := newSymbolHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
			return Icon{TestID: "icon", SVG: doc, Symbol: &Symbol{Name: "missing"}}
		})
		h.commit()
		if n := h.find("icon"); n.kind != driver.KindCanvas || n.icon == nil {
			t.Fatalf("a missing symbol mounted kind %v, want the SVG's canvas", n.kind)
		}
	})
	t.Run("no symbols", func(t *testing.T) {
		h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
			return Icon{TestID: "icon", SVG: doc, Symbol: &Symbol{Name: "bell"}}
		})
		h.commit()
		if n := h.find("icon"); n.kind != driver.KindCanvas || n.icon == nil {
			t.Fatalf("a platform without symbols mounted kind %v, want the SVG's canvas", n.kind)
		}
	})
}

func TestIconSymbolFuncFollowsItsSignal(t *testing.T) {
	var name *Signal[string]
	var effect *Signal[SymbolEffect]
	doc := MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24z"/></svg>`))
	h, _ := newSymbolHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		name, effect = NewSignal(cx, "play.fill"), NewSignal(cx, SymbolNoEffect)
		return Icon{TestID: "icon", SVG: doc, SymbolFunc: func() *Symbol {
			if name.Get() == "" {
				return nil
			}
			return &Symbol{Name: name.Get(), Effect: effect.Get()}
		}}
	})
	b := h.commit()
	if got, _ := symbolConfig(h, b, "icon"); got.Name != "play.fill" {
		t.Fatalf("first config %+v", got)
	}
	name.Set("pause.fill")
	effect.Set(SymbolBounce)
	b = h.commit()
	if got, _ := symbolConfig(h, b, "icon"); got.Name != "pause.fill" || got.Effect != SymbolBounce {
		t.Fatalf("changed config %+v", got)
	}
	native := h.find("icon")
	name.Set("missing")
	h.commit()
	if n := h.find("icon"); n.kind != driver.KindCanvas || !native.deleted {
		t.Fatalf("a missing name mounted kind %v, want the SVG in place of the symbol", n.kind)
	}
	name.Set("")
	h.commit()
	if n := h.find("icon"); n.kind != driver.KindCanvas {
		t.Fatalf("a nil symbol mounted kind %v, want the SVG", n.kind)
	}
	name.Set("stop.fill")
	b = h.commit()
	if got, ok := symbolConfig(h, b, "icon"); !ok || got.Name != "stop.fill" || got.Effect != SymbolBounce {
		t.Fatalf("back to a symbol: %+v", got)
	}
}

func TestRefPlaySymbolEffect(t *testing.T) {
	var ref, svgRef Ref
	doc := MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24z"/></svg>`))
	h, _ := newSymbolHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{Children: []Node{
			Icon{TestID: "icon", Ref: &ref, Symbol: &Symbol{Name: "bell"}},
			Icon{TestID: "svg", Ref: &svgRef, SVG: doc, Symbol: &Symbol{Name: "missing"}},
		}}
	})
	h.commit()
	ref.PlaySymbolEffect(SymbolBounce)
	ref.PlaySymbolEffect(SymbolScaleUp) // holds only
	svgRef.PlaySymbolEffect(SymbolBounce)
	b := h.commit()
	var played []any
	for _, it := range b.Items {
		if it.Kind == driver.ItemNativeCommand {
			if it.ID != h.find("icon").id || it.Value != "play" {
				t.Fatalf("command %+v", it)
			}
			played = append(played, it.Payload)
		}
	}
	if !reflect.DeepEqual(played, []any{SymbolBounce}) {
		t.Fatalf("played %v, want one bounce", played)
	}
}

func TestIconSymbolAlignsToTheTextBaseline(t *testing.T) {
	h, _ := newSymbolHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return View{Style: Style{FontSize: 10}, Children: []Node{
			Text{TestID: "text", Spans: []Span{
				{Content: "a"},
				{Attachment: Icon{TestID: "icon", Symbol: &Symbol{Name: "bell"}}},
				{Attachment: Icon{TestID: "tall", Style: Style{Width: Pt(12), Height: Pt(20)}, Symbol: &Symbol{Name: "bell"}}},
			}},
		}}
	})
	h.commit()
	attachments := h.find("text").text.text.Attachments
	if len(attachments) != 2 {
		t.Fatalf("%d attachments", len(attachments))
	}
	// A 12×10 symbol with its baseline 2 above its bottom.
	if got := attachments[0].Descent; got != 2 {
		t.Fatalf("symbol descent = %v, want 2", got)
	}
	// Fitted into 12×20, it is centered 5 above the box's bottom.
	if got := attachments[1].Descent; got != 7 {
		t.Fatalf("fitted symbol descent = %v, want 7", got)
	}
}

func TestSymbolDescentAt(t *testing.T) {
	sn := &symbolNode{metrics: driver.SymbolMetrics{Size: Size{Width: 20, Height: 10}, Baseline: 2}}
	for _, c := range []struct {
		box  Size
		want Points
	}{
		{Size{Width: 20, Height: 10}, 2},
		{Size{Width: 40, Height: 20}, 4},
		{Size{Width: 20, Height: 30}, 12},
		{Size{}, 0},
	} {
		if got := sn.descentAt(c.box); got != c.want {
			t.Errorf("descentAt(%v) = %v, want %v", c.box, got, c.want)
		}
	}
}
