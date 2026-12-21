package core

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLayoutHelpersHStackVStackZStackSpacerAndBox(t *testing.T) {
	// HStack defaults Direction to Row and AlignItems to AlignCenter, respecting overrides.
	hDef := HStack(Style{Gap: 8}, Text{Content: "a"}, Spacer(), Text{Content: "b"})
	if hDef.Style.Direction != Row || hDef.Style.AlignItems != AlignCenter || hDef.Style.Gap != 8 {
		t.Fatalf("HStack default style = %+v", hDef.Style)
	}
	if len(hDef.Children) != 3 {
		t.Fatalf("HStack children = %d, want 3", len(hDef.Children))
	}
	hOv := HStack(Style{Direction: RowReverse, AlignItems: AlignStart})
	if hOv.Style.Direction != RowReverse || hOv.Style.AlignItems != AlignStart {
		t.Fatalf("HStack override style = %+v", hOv.Style)
	}

	// VStack defaults Direction to Column, respecting overrides.
	vDef := VStack(Style{Gap: 6}, Text{Content: "x"})
	if vDef.Style.Direction != Column || vDef.Style.Gap != 6 || len(vDef.Children) != 1 {
		t.Fatalf("VStack default = %+v", vDef)
	}
	vOv := VStack(Style{Direction: ColumnReverse})
	if vOv.Style.Direction != ColumnReverse {
		t.Fatalf("VStack override Direction = %v, want ColumnReverse", vOv.Style.Direction)
	}

	// ZStack defaults Display to DisplayOverlay, respecting overrides.
	zDef := ZStack(Style{AlignItems: AlignCenter}, Text{Content: "top"})
	if zDef.Style.Display != DisplayOverlay || zDef.Style.AlignItems != AlignCenter || len(zDef.Children) != 1 {
		t.Fatalf("ZStack default = %+v", zDef)
	}
	zOv := ZStack(Style{Display: DisplayGrid})
	if zOv.Style.Display != DisplayGrid {
		t.Fatalf("ZStack override Display = %v, want DisplayGrid", zOv.Style.Display)
	}

	// Spacer takes free flex space.
	sp := Spacer()
	if sp.Style.FlexGrow != 1 {
		t.Fatalf("Spacer FlexGrow = %v, want 1", sp.Style.FlexGrow)
	}

	// Box (Tailwind class track).
	bClass := Box("flex-row gap-2", Text{Content: "c"})
	if bClass.Class != "flex-row gap-2" || len(bClass.Children) != 1 {
		t.Fatalf("Box = %+v", bClass)
	}

	// Mount HStack + Spacer end-to-end and verify Spacer fills remaining width.
	h := newHost(t, Size{Width: 300, Height: 60}, func(cx *Scope) Node {
		return HStack(Style{Width: Pct(100), Height: Pt(40)},
			View{TestID: "left", Style: Style{Width: Pt(50), Height: Pt(20)}},
			Spacer(),
			View{TestID: "right", Style: Style{Width: Pt(70), Height: Pt(20)}},
		)
	})
	h.commit()
	left := h.find("left")
	right := h.find("right")
	if left.frame.Origin.X != 0 || left.frame.Origin.Y != 10 {
		t.Errorf("left frame = %+v, want origin (0,10)", left.frame)
	}
	if right.frame.Origin.X != 230 || right.frame.Origin.Y != 10 {
		t.Errorf("right frame = %+v, want origin (230,10)", right.frame)
	}
}

func TestZStackOverlaySizingAlignmentAndHitTest(t *testing.T) {
	topPressed := false
	bottomPressed := false
	h := newHost(t, Size{Width: 400, Height: 500}, func(cx *Scope) Node {
		return VStack(Style{AlignItems: AlignStart},
			// 0 children.
			View{TestID: "z-empty", Style: Style{Display: DisplayOverlay}},

			// 1 child.
			View{TestID: "z-single", Style: Style{Display: DisplayOverlay}, Children: []Node{
				View{TestID: "single-child", Style: Style{Width: Pt(50), Height: Pt(30)}},
			}},

			// Auto-sized ZStack sizes to largest child (100x80), and unsized bg stretches to match.
			View{TestID: "z-auto", Style: Style{Display: DisplayOverlay}, Children: []Node{
				View{TestID: "auto-bg", Style: Style{Background: ColorSurface}},
				View{TestID: "auto-wide", Style: Style{Width: Pt(100), Height: Pt(60)}},
				View{TestID: "auto-tall", Style: Style{Width: Pt(40), Height: Pt(80)}},
			}},

			// Centered ZStack centers smaller child inside largest child.
			View{TestID: "z-center", Style: Style{Display: DisplayOverlay, AlignItems: AlignCenter, JustifyContent: JustifyCenter}, Children: []Node{
				View{TestID: "center-big", Style: Style{Width: Pt(100), Height: Pt(80)}},
				View{TestID: "center-small", Style: Style{Width: Pt(20), Height: Pt(20)}},
			}},

			// Explicit-size ZStack with Center centers every child inside the explicit box.
			View{TestID: "z-fixed", Style: Style{Display: DisplayOverlay, Width: Pt(200), Height: Pt(100), AlignItems: AlignCenter, JustifyContent: JustifyCenter}, Children: []Node{
				View{TestID: "fixed-child", Style: Style{Width: Pt(40), Height: Pt(20)}},
			}},

			// AlignEnd + JustifyEnd pins smaller child to bottom-right.
			View{TestID: "z-end", Style: Style{Display: DisplayOverlay, AlignItems: AlignEnd, JustifyContent: JustifyEnd}, Children: []Node{
				View{TestID: "end-big", Style: Style{Width: Pt(100), Height: Pt(80)}},
				View{TestID: "end-badge", Style: Style{Width: Pt(20), Height: Pt(16)}},
			}},

			// Transparent regions (Group/Show) still overlay in cell (1,1), with padding + hit-testing.
			View{TestID: "z-pad", Style: Style{Display: DisplayOverlay, Padding: All(10)}, Children: []Node{
				View{TestID: "pad-base", Style: Style{Width: Pt(60), Height: Pt(40)}, OnPress: func(PressEvent) { bottomPressed = true }},
				Group{
					Show{When: func() bool { return true }, Then: func(*Scope) Node {
						return View{
							TestID:  "pad-over",
							Style:   Style{Width: Pt(20), Height: Pt(10), AlignSelf: AlignEnd},
							OnPress: func(PressEvent) { topPressed = true },
						}
					}},
				},
			}},
		)
	})
	h.commit()

	checkFrame := func(id string, want Bounds) {
		t.Helper()
		n := h.find(id)
		if n == nil {
			t.Fatalf("missing node %q", id)
		}
		if n.frame != want {
			t.Errorf("%s frame = %+v, want %+v", id, n.frame, want)
		}
	}

	if got := h.find("z-empty").frame.Size; got != (Size{}) {
		t.Errorf("z-empty size = %+v, want 0x0", got)
	}
	if got := h.find("z-single").frame.Size; got != (Size{Width: 50, Height: 30}) {
		t.Errorf("z-single size = %+v, want 50x30", got)
	}

	// Auto-sized ZStack = 100x80.
	if got := h.find("z-auto").frame.Size; got != (Size{Width: 100, Height: 80}) {
		t.Errorf("z-auto size = %+v, want 100x80", got)
	}
	checkFrame("auto-bg", Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: 100, Height: 80}})
	checkFrame("auto-wide", Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: 100, Height: 60}})
	checkFrame("auto-tall", Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: 40, Height: 80}})

	// Centered ZStack.
	if got := h.find("z-center").frame.Size; got != (Size{Width: 100, Height: 80}) {
		t.Errorf("z-center size = %+v, want 100x80", got)
	}
	checkFrame("center-big", Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: 100, Height: 80}})
	checkFrame("center-small", Bounds{Origin: Point{X: 40, Y: 30}, Size: Size{Width: 20, Height: 20}})

	// Fixed-size centered ZStack.
	if got := h.find("z-fixed").frame.Size; got != (Size{Width: 200, Height: 100}) {
		t.Errorf("z-fixed size = %+v, want 200x100", got)
	}
	checkFrame("fixed-child", Bounds{Origin: Point{X: 80, Y: 40}, Size: Size{Width: 40, Height: 20}})

	// Bottom-right alignment.
	checkFrame("end-badge", Bounds{Origin: Point{X: 80, Y: 64}, Size: Size{Width: 20, Height: 16}})

	// Padding + transparent region + AlignSelf(AlignEnd).
	if got := h.find("z-pad").frame.Size; got != (Size{Width: 80, Height: 60}) {
		t.Errorf("z-pad size = %+v, want 80x60", got)
	}
	checkFrame("pad-base", Bounds{Origin: Point{X: 10, Y: 10}, Size: Size{Width: 60, Height: 40}})
	checkFrame("pad-over", Bounds{Origin: Point{X: 10, Y: 40}, Size: Size{Width: 20, Height: 10}})

	// Hit-testing: pressing where pad-over sits hits top; pressing pad-base outside pad-over hits bottom.
	padOrigin := h.find("z-pad").frame.Origin
	if hit := h.tree.HitTest(Point{X: padOrigin.X + 15, Y: padOrigin.Y + 45}); hit != h.find("pad-over").id {
		t.Errorf("HitTest on pad-over = %v, want %v", hit, h.find("pad-over").id)
	}
	if hit := h.tree.HitTest(Point{X: padOrigin.X + 50, Y: padOrigin.Y + 20}); hit != h.find("pad-base").id {
		t.Errorf("HitTest on exposed pad-base = %v, want %v", hit, h.find("pad-base").id)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("pad-over").id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("pad-base").id})
	if !topPressed || !bottomPressed {
		t.Errorf("press handlers: top=%v bottom=%v, want true/true", topPressed, bottomPressed)
	}
}

func TestFormatReactivityFastPathsAndEdgeCases(t *testing.T) {
	type quantity func() uint32
	var missing quantity
	var name *Signal[string]
	var count *Signal[int]
	var big *Signal[int64]
	var price *Signal[float64]
	var ratio *Signal[float32]
	var active *Signal[bool]
	var linkedInt *LinkedSignal[int]
	var linkedInt64 *LinkedSignal[int64]
	var linkedFloat *LinkedSignal[float64]
	var linkedStr *LinkedSignal[string]

	var nilIntSig *Signal[int]
	var nilIntMemo *Memo[int]
	var nilIntLinked *LinkedSignal[int]
	var nilInt64Sig *Signal[int64]
	var nilFloatSig *Signal[float64]
	var nilFloat32Sig *Signal[float32]
	var nilStrSig *Signal[string]
	var nilStrMemo *Memo[string]
	var nilStrLinked *LinkedSignal[string]
	var nilIntFn func() int
	var nilFloatFn func() float64
	var nilStrFn func() string
	var nilBoolFn func() bool
	var nilUintFn func() uint
	var nilUint64Fn func() uint64
	var nilAnyFn func() any

	h := newHost(t, Size{Width: 300, Height: 400}, func(cx *Scope) Node {
		name = NewSignal(cx, "Ada")
		count = NewSignal(cx, 3)
		big = NewSignal(cx, int64(1000))
		price = NewSignal(cx, 12.5)
		ratio = NewSignal(cx, float32(0.75))
		active = NewSignal(cx, true)
		doubled := NewMemo(cx, func() int { return count.Get() * 2 })
		bigMemo := NewMemo(cx, func() int64 { return big.Get() + 1 })
		priceMemo := NewMemo(cx, func() float64 { return price.Get() * 2 })
		upperMemo := NewMemo(cx, func() string { return strings.ToUpper(name.Get()) })
		linkedInt = NewLinkedSignal(cx, func() int { return count.Get() * 10 })
		linkedInt64 = NewLinkedSignal(cx, func() int64 { return big.Get() * 2 })
		linkedFloat = NewLinkedSignal(cx, func() float64 { return price.Get() + 0.25 })
		linkedStr = NewLinkedSignal(cx, func() string { return "@" + name.Get() })

		return VStack(Style{},
			Text{TestID: "f-zero-plain", ContentFunc: Format("plain")},
			Text{TestID: "f-zero-pct", ContentFunc: Format("100%%")},
			Text{TestID: "f-static", ContentFunc: Format("plain %d", 42)},
			Text{TestID: "f-int", ContentFunc: Format("Count: %d", count)},
			Text{TestID: "f-int-memo", ContentFunc: Format("Double: %d", doubled)},
			Text{TestID: "f-int-linked", ContentFunc: Format("%d", linkedInt)},
			Text{TestID: "f-int-fn", ContentFunc: Format("Fn: %d", func() int { return count.Get() + 1 })},
			Text{TestID: "f-uint32", ContentFunc: Format("%d", func() uint32 { return uint32(count.Get()) })},
			Text{TestID: "f-named", ContentFunc: Format("%d/%d", quantity(func() uint32 { return uint32(count.Get()) }), missing)},
			Text{TestID: "f-int64", ContentFunc: Format("Big: %d", big)},
			Text{TestID: "f-int64-memo", ContentFunc: Format("BigM: %d", bigMemo)},
			Text{TestID: "f-int64-linked", ContentFunc: Format("BigL: %d", linkedInt64)},
			Text{TestID: "f-float", ContentFunc: Format("$%.2f USD", price)},
			Text{TestID: "f-float-memo", ContentFunc: Format("$%.2f", priceMemo)},
			Text{TestID: "f-float-linked", ContentFunc: Format("%.2f", linkedFloat)},
			Text{TestID: "f-float-fn", ContentFunc: Format("P=%.2f", func() float64 { return price.Get() / 2 })},
			Text{TestID: "f-float32", ContentFunc: Format("%.2f", ratio)},
			Text{TestID: "f-str", ContentFunc: Format("Hello %s!", name)},
			Text{TestID: "f-str-memo", ContentFunc: Format("%s", upperMemo)},
			Text{TestID: "f-str-linked", ContentFunc: Format("%s", linkedStr)},
			Text{TestID: "f-str-fn", ContentFunc: Format("Hi %s", func() string { return name.Get() })},
			Text{TestID: "f-multi", ContentFunc: Format("%s has %d (active=%v u=%d u64=%d any=%v) %%",
				name, count, active,
				func() uint { return uint(count.Get()) },
				func() uint64 { return uint64(big.Get()) },
				func() any { return name.Get() },
			)},
			// Typed-nil single-arg fast paths.
			Text{TestID: "nil-int-sig", ContentFunc: Format("n=%d", nilIntSig)},
			Text{TestID: "nil-int-memo", ContentFunc: Format("n=%d", nilIntMemo)},
			Text{TestID: "nil-int-linked", ContentFunc: Format("n=%d", nilIntLinked)},
			Text{TestID: "nil-int64-sig", ContentFunc: Format("n=%d", nilInt64Sig)},
			Text{TestID: "nil-int-fn", ContentFunc: Format("n=%d", nilIntFn)},
			Text{TestID: "nil-float-sig", ContentFunc: Format("$%.2f", nilFloatSig)},
			Text{TestID: "nil-float32-sig", ContentFunc: Format("$%.2f", nilFloat32Sig)},
			Text{TestID: "nil-float-fn", ContentFunc: Format("$%.2f", nilFloatFn)},
			Text{TestID: "nil-str-sig", ContentFunc: Format("[%s]", nilStrSig)},
			Text{TestID: "nil-str-memo", ContentFunc: Format("[%s]", nilStrMemo)},
			Text{TestID: "nil-str-linked", ContentFunc: Format("[%s]", nilStrLinked)},
			Text{TestID: "nil-str-fn", ContentFunc: Format("[%s]", nilStrFn)},
			// Typed-nil general path (width specifiers / multi-arg).
			Text{TestID: "nil-pad-sig", ContentFunc: Format("%02d", nilIntSig)},
			Text{TestID: "nil-multi", ContentFunc: Format("%s:%02d:%v:%d:%d:%v", nilStrMemo, nilIntLinked, nilBoolFn, nilUintFn, nilUint64Fn, nilAnyFn)},
			// Works on any *Func string field, e.g. View.LabelFunc.
			View{TestID: "a11y-view", LabelFunc: Format("Items: %d", count)},
		)
	})
	h.commit()

	wantText := func(id, want string) {
		t.Helper()
		if got := h.find(id).text.content; got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}

	wantText("f-zero-plain", "plain")
	wantText("f-zero-pct", "100%")
	wantText("f-static", "plain 42")
	wantText("f-int", "Count: 3")
	wantText("f-int-memo", "Double: 6")
	wantText("f-int-linked", "30")
	wantText("f-int-fn", "Fn: 4")
	wantText("f-uint32", "3")
	wantText("f-named", "3/0")
	wantText("f-int64", "Big: 1000")
	wantText("f-int64-memo", "BigM: 1001")
	wantText("f-int64-linked", "BigL: 2000")
	wantText("f-float", "$12.50 USD")
	wantText("f-float-memo", "$25.00")
	wantText("f-float-linked", "12.75")
	wantText("f-float-fn", "P=6.25")
	wantText("f-float32", "0.75")
	wantText("f-str", "Hello Ada!")
	wantText("f-str-memo", "ADA")
	wantText("f-str-linked", "@Ada")
	wantText("f-str-fn", "Hi Ada")
	wantText("f-multi", "Ada has 3 (active=true u=3 u64=1000 any=Ada) %")
	wantText("nil-int-sig", "n=0")
	wantText("nil-int-memo", "n=0")
	wantText("nil-int-linked", "n=0")
	wantText("nil-int64-sig", "n=0")
	wantText("nil-int-fn", "n=0")
	wantText("nil-float-sig", "$0.00")
	wantText("nil-float32-sig", "$0.00")
	wantText("nil-float-fn", "$0.00")
	wantText("nil-str-sig", "[]")
	wantText("nil-str-memo", "[]")
	wantText("nil-str-linked", "[]")
	wantText("nil-str-fn", "[]")
	wantText("nil-pad-sig", "00")
	wantText("nil-multi", ":00:false:0:0:<nil>")
	if got := h.find("a11y-view").props.Label; got != "Items: 3" {
		t.Errorf("a11y-view Label = %q, want %q", got, "Items: 3")
	}

	// Update signals and verify every reactive binding updates.
	name.Set("Grace")
	count.Set(7)
	big.Set(2500)
	price.Set(99.95)
	ratio.Set(0.25)
	active.Set(false)
	h.commit()

	wantText("f-int", "Count: 7")
	wantText("f-int-memo", "Double: 14")
	wantText("f-int-linked", "70")
	wantText("f-int-fn", "Fn: 8")
	wantText("f-uint32", "7")
	wantText("f-named", "7/0")
	wantText("f-int64", "Big: 2500")
	wantText("f-int64-memo", "BigM: 2501")
	wantText("f-int64-linked", "BigL: 5000")
	wantText("f-float", "$99.95 USD")
	wantText("f-float-memo", "$199.90")
	wantText("f-float-linked", "100.20")
	wantText("f-float-fn", "P=49.98")
	wantText("f-float32", "0.25")
	wantText("f-str", "Hello Grace!")
	wantText("f-str-memo", "GRACE")
	wantText("f-str-linked", "@Grace")
	wantText("f-str-fn", "Hi Grace")
	wantText("f-multi", "Grace has 7 (active=false u=7 u64=2500 any=Grace) %")
	if got := h.find("a11y-view").props.Label; got != "Items: 7" {
		t.Errorf("a11y-view updated Label = %q, want %q", got, "Items: 7")
	}

	// Override LinkedSignal directly, then recompute from source.
	linkedInt.Set(77)
	h.commit()
	wantText("f-int-linked", "77")

	count.Set(8)
	h.commit()
	wantText("f-int-linked", "80")
}

func TestSemanticThemeColorsResolveAndRestyleInPlace(t *testing.T) {
	light := DefaultTheme().Light
	dark := DefaultTheme().Dark

	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		return VStack(Style{Gap: 8},
			View{
				TestID: "card",
				Style: Style{
					Direction:    Row,
					AlignItems:   AlignCenter,
					Gap:          12,
					Padding:      All(16),
					CornerRadius: 12,
					Background:   ColorSurface,
					BorderWidth:  1,
					BorderColor:  ColorBorder,
					Hover:        &Style{Background: ColorSurfaceHover, BorderColor: ColorAccent},
				},
				Children: []Node{
					Text{TestID: "title", Content: "Title", Style: Style{FontSize: 16, FontWeight: FontWeightSemibold, Color: ColorText}},
					Text{TestID: "sub", Content: "Subtitle", Style: Style{FontSize: 13, Color: ColorTextMuted}},
					Text{TestID: "named", Content: "Custom", Style: Style{Color: ThemeColor("inset")}},
					Text{TestID: "faded", Content: "Faded", Style: Style{Color: ColorAccent.Faded(0.5)}},
				},
			},
			View{TestID: "danger", Style: Style{Background: ColorDanger}},
			View{TestID: "warning", Style: Style{Background: ColorWarning}},
			View{TestID: "success", Style: Style{Background: ColorSuccess}},
			View{TestID: "accent", Style: Style{Background: ColorAccent}},
			View{TestID: "accent-hover", Style: Style{Background: ColorAccentHover}},
			View{TestID: "accent-pressed", Style: Style{Background: ColorAccentPressed}},
			View{TestID: "accent-text", Style: Style{Background: ColorAccentText}},
			View{TestID: "surface-pressed", Style: Style{Background: ColorSurfacePressed}},
			View{TestID: "bg", Style: Style{Background: ColorBackground}},
			View{TestID: "selection", Style: Style{Background: ColorSelection}},
			View{TestID: "focus", Style: Style{Background: ColorFocus}},
			View{TestID: "scrollbar", Style: Style{Background: ColorScrollbar}},
		)
	})
	h.commit()

	card := h.find("card")
	title := h.find("title")
	sub := h.find("sub")
	named := h.find("named")
	faded := h.find("faded")

	// Semantic theme colors need zero StyleFunc closures.
	if card.dyn != nil || title.dyn != nil || sub.dyn != nil {
		t.Fatal("semantic theme colors unexpectedly allocated StyleFunc dyn styles")
	}

	checkPalette := func(label string, p Palette) {
		t.Helper()
		if got := card.sent.viewStyle.Background; got != p.Surface {
			t.Errorf("%s card bg = %#x, want %#x", label, got, p.Surface)
		}
		if got := card.sent.viewStyle.BorderColor; got != p.Border {
			t.Errorf("%s card border = %#x, want %#x", label, got, p.Border)
		}
		if card.sent.viewStyle.Interaction == nil || card.sent.viewStyle.Interaction.Hover == nil {
			t.Fatalf("%s card missing InteractionLook hover patch", label)
		}
		if got := card.sent.viewStyle.Interaction.Hover.Background; got != p.SurfaceHover {
			t.Errorf("%s card hover bg = %#x, want %#x", label, got, p.SurfaceHover)
		}
		if got := card.sent.viewStyle.Interaction.Hover.BorderColor; got != p.Accent {
			t.Errorf("%s card hover border = %#x, want %#x", label, got, p.Accent)
		}
		if got := title.text.text.Style.Color; got != p.Text {
			t.Errorf("%s title color = %#x, want %#x", label, got, p.Text)
		}
		if got := sub.text.text.Style.Color; got != p.TextMuted {
			t.Errorf("%s sub color = %#x, want %#x", label, got, p.TextMuted)
		}
		inset, _ := p.Color("inset")
		if got := named.text.text.Style.Color; got != inset {
			t.Errorf("%s named inset color = %#x, want %#x", label, got, inset)
		}
		if got := faded.text.text.Style.Color; got != p.Accent.Faded(0.5) {
			t.Errorf("%s faded accent color = %#x, want %#x", label, got, p.Accent.Faded(0.5))
		}
		checks := []struct {
			id   string
			want Color
		}{
			{"danger", p.Danger},
			{"warning", p.Warning},
			{"success", p.Success},
			{"accent", p.Accent},
			{"accent-hover", p.AccentHover},
			{"accent-pressed", p.AccentPressed},
			{"accent-text", p.AccentText},
			{"surface-pressed", p.SurfacePressed},
			{"bg", p.Background},
			{"selection", p.Selection},
			{"focus", p.Focus},
			{"scrollbar", p.Scrollbar},
		}
		for _, tc := range checks {
			if got := h.find(tc.id).sent.viewStyle.Background; got != tc.want {
				t.Errorf("%s %s bg = %#x, want %#x", label, tc.id, got, tc.want)
			}
		}
	}

	cardID, titleID := card.id, title.id
	checkPalette("light", light)

	// Switch to dark mode: every node re-styles in place with the same IDs.
	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	if h.find("card").id != cardID || h.find("title").id != titleID {
		t.Fatal("appearance switch remounted nodes instead of restyling in place")
	}
	checkPalette("dark", dark)

	// Switch back to light mode.
	h.tree.SetAppearance(AppearanceLight)
	h.commit()
	checkPalette("light-again", light)
}

func TestSemanticThemeSubtreeIsolationAndCustomThemeSwitch(t *testing.T) {
	custom := DefaultTheme().Clone()
	custom.Light.Surface = RGB(0x112233)
	custom.Light.Text = RGB(0x445566)
	custom.Light.SetColor("brand", RGB(0xabcdef))
	custom.Dark.Surface = RGB(0x778899)
	custom.Dark.Text = RGB(0xaabbcc)
	custom.Dark.SetColor("brand", RGB(0x123456))

	var rootScope, sideScope *Scope
	h := newHost(t, Size{Width: 400, Height: 200}, func(cx *Scope) Node {
		rootScope = cx
		return HStack(Style{},
			View{TestID: "main-box", Style: Style{Background: ColorSurface}, Children: []Node{
				Text{TestID: "main-text", Content: "main", Style: Style{Color: ColorText}},
			}},
			Func(func(cx *Scope) Node {
				sideScope = cx
				cx.SetTheme(custom)
				cx.SetSubtreeAppearance(AppearanceDark)
				return View{TestID: "side-box", Style: Style{Background: ColorSurface}, Children: []Node{
					Text{TestID: "side-text", Content: "side", Style: Style{Color: ColorText}},
					View{TestID: "side-brand", Style: Style{Background: ThemeColor("brand")}},
				}}
			}),
		)
	})
	h.commit()

	if got := h.find("main-box").sent.viewStyle.Background; got != DefaultTheme().Light.Surface {
		t.Fatalf("main-box bg = %#x, want %#x", got, DefaultTheme().Light.Surface)
	}
	if got := h.find("side-box").sent.viewStyle.Background; got != custom.Dark.Surface {
		t.Fatalf("side-box bg = %#x, want %#x", got, custom.Dark.Surface)
	}
	if got := h.find("side-text").text.text.Style.Color; got != custom.Dark.Text {
		t.Fatalf("side-text color = %#x, want %#x", got, custom.Dark.Text)
	}
	if got := h.find("side-brand").sent.viewStyle.Background; got != RGB(0x123456) {
		t.Fatalf("side-brand bg = %#x, want 0x123456ff", got)
	}

	// Switching the subtree to light affects only the subtree.
	sideScope.SetSubtreeAppearance(AppearanceLight)
	h.commit()
	if got := h.find("side-box").sent.viewStyle.Background; got != custom.Light.Surface {
		t.Fatalf("side-box light bg = %#x, want %#x", got, custom.Light.Surface)
	}
	if got := h.find("side-brand").sent.viewStyle.Background; got != RGB(0xabcdef) {
		t.Fatalf("side-brand light bg = %#x, want 0xabcdefff", got)
	}

	// Updating the root theme updates main-box without altering side-box.
	rootTheme := DefaultTheme().Clone()
	rootTheme.Light.Surface = RGB(0xf0e0d0)
	rootScope.SetTheme(rootTheme)
	h.commit()
	if got := h.find("main-box").sent.viewStyle.Background; got != RGB(0xf0e0d0) {
		t.Fatalf("main-box after root SetTheme = %#x, want 0xf0e0d0ff", got)
	}
	if got := h.find("side-box").sent.viewStyle.Background; got != custom.Light.Surface {
		t.Fatalf("side-box changed after root SetTheme: %#x", got)
	}
}

func TestSemanticColorsDirectStyleFieldsEffectsAndMerge(t *testing.T) {
	// Semantic colors sit directly on Style Color fields.
	s := Style{Background: ColorSurface, Color: ColorText, BorderWidth: 2, BorderColor: ColorBorder}
	if !s.usesPalette() {
		t.Fatal("semantic Style did not report usesPalette() == true")
	}

	// Merging literal over semantic, semantic over literal, and semantic over CurrentColor.
	litOverSem := s.Merge(Style{Background: RGB(0x112233), Color: RGB(0x445566), BorderColor: RGB(0x778899)})
	if litOverSem.Background != RGB(0x112233) || litOverSem.Color != RGB(0x445566) || litOverSem.BorderColor != RGB(0x778899) || litOverSem.usesPalette() {
		t.Fatalf("lit over semantic merge failed: %+v", litOverSem)
	}
	cur := Style{Background: CurrentColor}
	semOverCur := cur.Merge(Style{Background: ColorSurface})
	if semOverCur.Background != ColorSurface {
		t.Fatalf("semantic over CurrentColor merge = bg:%#x", semOverCur.Background)
	}
	curOverSem := Style{Background: ColorSurface}.Merge(cur)
	if curOverSem.Background != CurrentColor {
		t.Fatalf("CurrentColor over semantic merge = bg:%#x", curOverSem.Background)
	}

	// Direct semantic colors on OutlineColor, TintColor, Ring, BoxShadow, LinearGradient, and PaintColor.
	p := DefaultTheme().Light
	s2 := Style{
		OutlineWidth: 2,
		OutlineColor: ColorFocus,
		TintColor:    ColorAccent,
		Shadows:      []BoxShadow{Ring(2, ColorAccent), {Blur: 6, Color: ColorDanger.Faded(0.5)}},
		Gradients:    []Gradient{LinearGradient(90, ColorSurface, ColorBackground)},
		Fill:         PaintColor(ColorAccent),
	}
	if !s2.usesPalette() || !s2.hasDeferredEffects() || !driver.PaintUsesPalette(s2.Fill) {
		t.Fatalf("s2 palette/effects detection: usesPalette=%v hasDeferredEffects=%v fill=%v", s2.usesPalette(), s2.hasDeferredEffects(), driver.PaintUsesPalette(s2.Fill))
	}
	vs := s2.viewStyleWithPalette(Size{Width: 40, Height: 20}, p.Text, false, p.lookup())
	if vs.Outline.Color != p.Focus {
		t.Errorf("Outline.Color = %#x, want %#x", vs.Outline.Color, p.Focus)
	}
	if vs.TintColor != p.Accent {
		t.Errorf("TintColor = %#x, want %#x", vs.TintColor, p.Accent)
	}
	if vs.Effects == nil || len(vs.Effects.Shadows) != 2 {
		t.Fatalf("Effects.Shadows = %+v, want 2 resolved shadows", vs.Effects)
	}
	if vs.Effects.Shadows[0].Color != p.Accent {
		t.Errorf("Ring shadow color = %#x, want %#x", vs.Effects.Shadows[0].Color, p.Accent)
	}
	if vs.Effects.Shadows[1].Color != p.Danger.Faded(0.5) {
		t.Errorf("Faded shadow color = %#x, want %#x", vs.Effects.Shadows[1].Color, p.Danger.Faded(0.5))
	}
	if len(vs.Effects.Gradients) != 1 || len(vs.Effects.Gradients[0].Stops) < 2 {
		t.Fatalf("Effects.Gradients = %+v", vs.Effects.Gradients)
	}
	if got := vs.Effects.Gradients[0].Stops[0].Color; got != p.Surface {
		t.Errorf("gradient start = %#x, want %#x", got, p.Surface)
	}
	if got := vs.Effects.Gradients[0].Stops[len(vs.Effects.Gradients[0].Stops)-1].Color; got != p.Background {
		t.Errorf("gradient end = %#x, want %#x", got, p.Background)
	}
	if got := driver.ResolvePaintPalette(s2.Fill, p.Text, p.lookup()).Color(p.Text); got != p.Accent {
		t.Errorf("PaintColor(ColorAccent) resolved = %#x, want %#x", got, p.Accent)
	}

	// ThemeColor normalizes built-in camelCase & kebab-case roles and resolves
	// shadcn/ui tokens plus .Faded(alpha) identically across light/dark palettes.
	if ThemeColor("textMuted") != ColorTextMuted || ThemeColor("text-muted") != ColorTextMuted ||
		ThemeColor("surfaceHover") != ColorSurfaceHover || ThemeColor("surface-hover") != ColorSurfaceHover {
		t.Fatalf("ThemeColor did not canonicalize built-in role names")
	}
	th := DefaultTheme()
	for _, tc := range []struct {
		name string
		p    Palette
	}{
		{"light", th.Light},
		{"dark", th.Dark},
	} {
		for _, tok := range []string{"card", "muted-foreground", "destructive", "primary", "ring"} {
			sTok := Style{Background: ThemeColor(tok)}
			got := sTok.viewStyleWithPalette(Size{Width: 10, Height: 10}, tc.p.Text, false, tc.p.lookup()).Background
			want := tc.p.Colors[tok]
			if got != want || want == 0 {
				t.Errorf("%s ThemeColor(%q) = %#x, want %#x", tc.name, tok, got, want)
			}
		}
		sFaded := Style{Background: ColorAccent.Faded(0.5)}
		faded := sFaded.viewStyleWithPalette(Size{Width: 10, Height: 10}, tc.p.Text, false, tc.p.lookup()).Background
		if faded != tc.p.Accent.Faded(0.5) {
			t.Errorf("%s ColorAccent.Faded(0.5) = %#x, want %#x", tc.name, faded, tc.p.Accent.Faded(0.5))
		}
		sFadedShadcn := Style{Background: ThemeColor("card").Faded(0.5)}
		fadedShadcn := sFadedShadcn.viewStyleWithPalette(Size{Width: 10, Height: 10}, tc.p.Text, false, tc.p.lookup()).Background
		if fadedShadcn != tc.p.Colors["card"].Faded(0.5) {
			t.Errorf("%s ThemeColor(card).Faded(0.5) = %#x, want %#x", tc.name, fadedShadcn, tc.p.Colors["card"].Faded(0.5))
		}
	}

	// Literal 32-bit RGBA colors occupy only the low 32 bits with zero collision.
	for _, c := range []Color{0x00000100, 0x01020304, 0xffffffff, RGB(0x123456)} {
		st := Style{Background: c}
		if st.Background != c || st.usesPalette() || st.hasDeferredColorFields() {
			t.Errorf("literal color %#x misclassified: bg=%#x usesPalette=%v", c, st.Background, st.usesPalette())
		}
	}
}

func TestBorderOverrideDirectionsAndSingleEdgeThemeSwitch(t *testing.T) {
	theme := DefaultTheme()
	lit := RGB(0x112233)
	h := newHost(t, Size{Width: 240, Height: 200}, func(cx *Scope) Node {
		cx.SetTheme(theme)
		return VStack(Style{},
			// All 4 per-edge borders with mixed semantic, named, and literal colors.
			View{
				TestID: "edges",
				Style: Style{
					Width:        Pt(100),
					Height:       Pt(40),
					Background:   ColorSurface,
					Borders:      Edges{Top: 1, Right: 4, Bottom: 2, Left: 3},
					BorderColors: EdgeColors{Top: ColorBorder, Right: lit, Bottom: ThemeColor("line"), Left: ColorAccent},
				},
			},
			// Uniform BorderColor with single-edge override preserves other 3 edges.
			View{
				TestID: "uniform-then-edge",
				Style: Style{
					Width:        Pt(80),
					Height:       Pt(30),
					BorderWidth:  1,
					BorderColor:  ColorBorder,
					Borders:      Edges{Top: 2, Right: 1, Bottom: 1, Left: 1},
					BorderColors: EdgeColors{Top: ColorAccent},
				},
			},
			// Uniform border with AllColors resolves to uniform ViewStyle border.
			View{
				TestID: "edge-then-uniform",
				Style: Style{
					Width:        Pt(80),
					Height:       Pt(30),
					Borders:      All(1),
					BorderColors: AllColors(ColorBorder),
				},
			},
		)
	})
	h.commit()

	check := func(mode string, p Palette) {
		t.Helper()
		vs := h.find("edges").viewStyle()
		if vs.Background != p.Surface {
			t.Errorf("%s edges bg = %v, want %v", mode, vs.Background, p.Surface)
		}
		if want := (Edges{Top: 1, Right: 4, Bottom: 2, Left: 3}); vs.Borders != want {
			t.Errorf("%s edges borders = %+v, want %+v", mode, vs.Borders, want)
		}
		wantColors := EdgeColors{Top: p.Border, Right: lit, Bottom: p.Colors["line"], Left: p.Accent}
		if vs.BorderColors != wantColors {
			t.Errorf("%s edges border colors = %+v, want %+v", mode, vs.BorderColors, wantColors)
		}

		vs2 := h.find("uniform-then-edge").viewStyle()
		if wantW := (Edges{Top: 2, Right: 1, Bottom: 1, Left: 1}); vs2.Borders != wantW {
			t.Errorf("%s uniform-then-edge borders = %+v, want %+v", mode, vs2.Borders, wantW)
		}
		if wantC := (EdgeColors{Top: p.Accent, Right: p.Border, Bottom: p.Border, Left: p.Border}); vs2.BorderColors != wantC {
			t.Errorf("%s uniform-then-edge colors = %+v, want %+v", mode, vs2.BorderColors, wantC)
		}

		vs3 := h.find("edge-then-uniform").viewStyle()
		if vs3.BorderWidth != 1 || vs3.BorderColor != p.Border || vs3.Borders != (Edges{}) {
			t.Errorf("%s edge-then-uniform = width:%v color:%#x edges:%+v, want uniform 1 %#x", mode, vs3.BorderWidth, vs3.BorderColor, vs3.Borders, p.Border)
		}
	}

	check("light", theme.Light)
	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	check("dark", theme.Dark)
}

func TestPointerMountingAndCheckTwinsParity(t *testing.T) {
	svg := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M2 2h20v20H2z" fill="currentColor"/></svg>`))
	var caughtView, caughtText, caughtIcon string
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return VStack(Style{},
			&View{TestID: "ptr-view", Class: "p-1", StyleFunc: func() Style { return Style{Height: Pt(10)} }},
			&Text{TestID: "ptr-text", Content: "hi"},
			&Icon{TestID: "ptr-icon", SVG: svg, Style: Style{Width: Pt(16), Height: Pt(16)}},
			(*View)(nil),
			(*Text)(nil),
			(*Icon)(nil),
			Catch{
				Try: func(cx *Scope) Node {
					return &View{TestID: "a", TestIDFunc: func() string { return "b" }}
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtView = err.Error()
					return nil
				},
			},
			Catch{
				Try: func(cx *Scope) Node {
					return &Text{Content: "a", ContentFunc: func() string { return "b" }}
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtText = err.Error()
					return nil
				},
			},
			Catch{
				Try: func(cx *Scope) Node {
					return &Icon{SVG: svg, SVGFunc: func() *SVG { return svg }}
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtIcon = err.Error()
					return nil
				},
			},
		)
	})
	h.commit()

	if h.find("ptr-view") == nil || h.find("ptr-text") == nil || h.find("ptr-icon") == nil {
		t.Fatal("pointer View/Text/Icon did not mount")
	}
	if !strings.Contains(caughtView, "core.View sets both TestID and TestIDFunc") {
		t.Errorf("pointer View checkTwins caught %q", caughtView)
	}
	if !strings.Contains(caughtText, "core.Text sets both Content and ContentFunc") {
		t.Errorf("pointer Text checkTwins caught %q", caughtText)
	}
	if !strings.Contains(caughtIcon, "core.Icon sets both SVG and SVGFunc") {
		t.Errorf("pointer Icon checkTwins caught %q", caughtIcon)
	}
}

func TestIconStaticFastPathReactiveAndThemeSwitch(t *testing.T) {
	svgSmall := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M2 2h20v20H2z" fill="currentColor"/></svg>`))
	svgWide := MustParseSVG([]byte(`<svg viewBox="0 0 48 24"><path d="M2 2h44v20H2z" fill="currentColor"/></svg>`))
	staticAccessor := func() *SVG { return svgSmall }
	theme := DefaultTheme()

	var sig *Signal[*SVG]
	var toggle *Signal[bool]
	pressed := false

	h := newHost(t, Size{Width: 300, Height: 120}, func(cx *Scope) Node {
		cx.SetTheme(theme)
		sig = NewSignal(cx, svgSmall)
		toggle = NewSignal(cx, false)
		return HStack(Style{Gap: 8},
			Icon{
				TestID:  "ptr",
				SVG:     svgSmall,
				Style:   Style{Width: Pt(20), Height: Pt(20), Color: ColorAccent},
				Label:   "Static icon",
				OnPress: func(PressEvent) { pressed = true },
			},
			Icon{
				TestID:  "static-fn",
				SVGFunc: staticAccessor,
				Style:   Style{Width: Pt(16), Height: Pt(16), Color: ThemeColor("info")},
			},
			Icon{TestID: "sig", SVGFunc: sig.Get},
			Icon{
				TestID: "closure",
				SVGFunc: func() *SVG {
					if toggle.Get() {
						return svgWide
					}
					return svgSmall
				},
			},
			Icon{TestID: "nil-svg"},
		)
	})
	h.commit()

	ptrNode := h.find("ptr")
	staticFnNode := h.find("static-fn")
	sigNode := h.find("sig")
	closureNode := h.find("closure")

	// Static func() *SVG (like lucide.Search) must use the zero-overhead fast
	// path: no Signal allocated, staticSVG populated, same state as SVG.
	if ptrNode.icon.svg != nil || ptrNode.icon.staticSVG != svgSmall {
		t.Errorf("Icon{SVG}: svg=%v staticSVG=%v", ptrNode.icon.svg, ptrNode.icon.staticSVG)
	}
	if staticFnNode.icon.svg != nil {
		t.Fatalf("Icon{SVGFunc: staticAccessor} unexpectedly allocated in.svg Signal")
	}
	if staticFnNode.icon.staticSVG != svgSmall {
		t.Errorf("Icon{SVGFunc: staticAccessor} staticSVG = %v, want %v", staticFnNode.icon.staticSVG, svgSmall)
	}
	if ptrNode.frame.Size != (Size{Width: 20, Height: 20}) || ptrNode.props.Label != "Static icon" {
		t.Errorf("ptr size=%+v label=%q", ptrNode.frame.Size, ptrNode.props.Label)
	}
	if got := ptrNode.icon.color.GetUntracked(); got != theme.Light.Accent {
		t.Errorf("ptr light color = %v, want %v", got, theme.Light.Accent)
	}
	if got := staticFnNode.icon.color.GetUntracked(); got != theme.Light.Colors["info"] {
		t.Errorf("static-fn light color = %v, want %v", got, theme.Light.Colors["info"])
	}

	// Theme switch updates icons in place.
	id1, id2 := ptrNode.id, staticFnNode.id
	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	if h.find("ptr").id != id1 || h.find("static-fn").id != id2 {
		t.Fatal("theme switch rebuilt icon nodes instead of restyling in place")
	}
	if got := ptrNode.icon.color.GetUntracked(); got != theme.Dark.Accent {
		t.Errorf("ptr dark color = %v, want %v", got, theme.Dark.Accent)
	}
	if got := staticFnNode.icon.color.GetUntracked(); got != theme.Dark.Colors["info"] {
		t.Errorf("static-fn dark color = %v, want %v", got, theme.Dark.Colors["info"])
	}

	// Reactive sources must allocate in.svg and update + relayout when size changes.
	if sigNode.icon.svg == nil || sigNode.icon.currentSVGUntracked() != svgSmall {
		t.Fatalf("Icon{SVGFunc: sig.Get} initial state: svg=%v cur=%v", sigNode.icon.svg, sigNode.icon.currentSVGUntracked())
	}
	if closureNode.icon.svg == nil || closureNode.icon.currentSVGUntracked() != svgSmall {
		t.Fatalf("Icon{SVGFunc: closure} initial state: svg=%v cur=%v", closureNode.icon.svg, closureNode.icon.currentSVGUntracked())
	}
	initialWidth := closureNode.frame.Size.Width

	sig.Set(svgWide)
	toggle.Set(true)
	h.commit()

	if sigNode.icon.currentSVGUntracked() != svgWide {
		t.Errorf("Icon{SVGFunc: sig.Get} did not update on Set")
	}
	if closureNode.icon.currentSVGUntracked() != svgWide {
		t.Errorf("Icon{SVGFunc: closure} did not update on Set")
	}
	if closureNode.frame.Size.Width <= initialWidth {
		t.Errorf("Icon{SVGFunc: closure} did not relayout on aspect change: width %v -> %v", initialWidth, closureNode.frame.Size.Width)
	}

	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: ptrNode.id})
	if !pressed {
		t.Errorf("Icon OnPress did not fire")
	}
	if h.find("nil-svg") == nil {
		t.Errorf("nil-svg icon did not mount")
	}
}

func TestSemanticThemeDynamicSubtreeInstallAndMigration(t *testing.T) {
	t1 := DefaultTheme().Clone()
	t1.Light.Surface = RGB(0x1111aa)
	t1.Light.Text = RGB(0x2222bb)
	t1.Dark.Surface = RGB(0x3333cc)
	t1.Dark.Text = RGB(0x4444dd)

	t2 := DefaultTheme().Clone()
	t2.Light.Surface = RGB(0xaa1111)
	t2.Light.Text = RGB(0xbb2222)
	t2.Dark.Surface = RGB(0xcc3333)
	t2.Dark.Text = RGB(0xdd4444)

	var subScope *Scope
	h := newHost(t, Size{Width: 300, Height: 200}, func(cx *Scope) Node {
		return VStack(Style{},
			View{TestID: "outer-box", Style: Style{Background: ColorSurface}, Children: []Node{
				Text{TestID: "outer-text", Content: "outer", Style: Style{Color: ColorText}},
			}},
			Func(func(cx *Scope) Node {
				subScope = cx
				// No SetTheme / SetSubtreeAppearance during initial mount:
				// nodes start subscribed to root's palette binding.
				return View{TestID: "inner-box", Style: Style{Background: ColorSurface}, Children: []Node{
					Text{TestID: "inner-text", Content: "inner", Style: Style{Color: ColorText}},
				}}
			}),
		)
	})
	h.commit()

	if got := h.find("inner-box").sent.viewStyle.Background; got != DefaultTheme().Light.Surface {
		t.Fatalf("initial inner-box bg = %#x, want %#x", got, DefaultTheme().Light.Surface)
	}

	// Dynamically install a subtree theme AFTER mount: nodes migrate from root binding to subScope binding.
	subScope.SetTheme(t1)
	h.commit()
	if got := h.find("inner-box").sent.viewStyle.Background; got != t1.Light.Surface {
		t.Fatalf("after dynamic SetTheme(t1): inner-box bg = %#x, want %#x", got, t1.Light.Surface)
	}
	if got := h.find("inner-text").text.text.Style.Color; got != t1.Light.Text {
		t.Fatalf("after dynamic SetTheme(t1): inner-text color = %#x, want %#x", got, t1.Light.Text)
	}
	if got := h.find("outer-box").sent.viewStyle.Background; got != DefaultTheme().Light.Surface {
		t.Fatalf("outer-box changed after subtree SetTheme: %#x", got)
	}

	// Now update that subtree's theme again (would fail if migration dropped paletteNodes membership).
	subScope.SetTheme(t2)
	h.commit()
	if got := h.find("inner-box").sent.viewStyle.Background; got != t2.Light.Surface {
		t.Fatalf("after second SetTheme(t2): inner-box bg = %#x, want %#x", got, t2.Light.Surface)
	}
	if got := h.find("inner-text").text.text.Style.Color; got != t2.Light.Text {
		t.Fatalf("after second SetTheme(t2): inner-text color = %#x, want %#x", got, t2.Light.Text)
	}

	// Dynamically install SetSubtreeAppearance on the same scope AFTER SetTheme.
	subScope.SetSubtreeAppearance(AppearanceDark)
	h.commit()
	if got := h.find("inner-box").sent.viewStyle.Background; got != t2.Dark.Surface {
		t.Fatalf("after dynamic SetSubtreeAppearance(Dark): inner-box bg = %#x, want %#x", got, t2.Dark.Surface)
	}
	if got := h.find("inner-text").text.text.Style.Color; got != t2.Dark.Text {
		t.Fatalf("after dynamic SetSubtreeAppearance(Dark): inner-text color = %#x, want %#x", got, t2.Dark.Text)
	}

	// Flip subtree appearance back to light.
	subScope.SetSubtreeAppearance(AppearanceLight)
	h.commit()
	if got := h.find("inner-box").sent.viewStyle.Background; got != t2.Light.Surface {
		t.Fatalf("after SetSubtreeAppearance(Light): inner-box bg = %#x, want %#x", got, t2.Light.Surface)
	}
}

func TestDeferredColorFadedZeroInternGrowthAndComposition(t *testing.T) {
	pal := DefaultTheme().Light
	lookup := pal.lookup()

	const steps = 10000
	for i := range steps {
		a := float32(i) / float32(steps-1)
		faded := ColorAccent.Faded(a)
		if !faded.IsDeferred() || !driver.ColorUsesPalette(faded) {
			t.Fatalf("step %d: IsDeferred=%v UsesPalette=%v", i, faded.IsDeferred(), driver.ColorUsesPalette(faded))
		}
		got := driver.ResolveColor(faded, pal.Text, lookup)
		want := pal.Accent.Faded(a)
		if got != want {
			t.Fatalf("step %d (a=%v): got %#x, want %#x", i, a, got, want)
		}
	}

	// Composition: .Faded(a).Faded(b) multiplies alphas accurately without intern growth.
	comp := ColorAccent.Faded(0.5).Faded(0.5)
	if got, want := driver.ResolveColor(comp, pal.Text, lookup), pal.Accent.Faded(0.25); got != want {
		t.Fatalf("ColorAccent.Faded(0.5).Faded(0.5) = %#x, want %#x", got, want)
	}
	if compZero := ColorAccent.Faded(0).Faded(0.5); driver.ResolveColor(compZero, pal.Text, lookup) != pal.Accent.Faded(0) {
		t.Fatalf("ColorAccent.Faded(0).Faded(0.5) = %#x, want %#x", driver.ResolveColor(compZero, pal.Text, lookup), pal.Accent.Faded(0))
	}
	if CurrentColor.Faded(0.5) == CurrentColor {
		t.Fatal("CurrentColor.Faded(0.5) == CurrentColor, want distinct faded Color")
	}
	if CurrentColor.Faded(1) != CurrentColor {
		t.Fatal("CurrentColor.Faded(1) != CurrentColor, want identical Color")
	}
	if got, want := driver.ResolveColor(CurrentColor.Faded(0.5), RGB(0x224466), nil), RGB(0x224466).Faded(0.5); got != want {
		t.Fatalf("CurrentColor.Faded(0.5) = %#x, want %#x", got, want)
	}
}

func TestScopeResolveColor(t *testing.T) {
	var gotLit, gotAccent, gotFaded, gotOver, gotCurrent Color
	var runs int
	var app *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		app = cx
		return View{StyleFunc: func() Style {
			runs++
			gotLit = cx.ResolveColor(RGB(0x112233))
			gotAccent = cx.ResolveColor(ColorAccent)
			gotFaded = cx.ResolveColor(ColorAccent.Faded(0.5))
			gotOver = cx.ResolveColor(ColorText.Faded(0.12).Over(ColorSurface))
			gotCurrent = cx.ResolveColor(CurrentColor)
			return Style{Background: gotAccent}
		}}
	})
	h.commit()
	light := DefaultTheme().Light
	if gotLit != RGB(0x112233) {
		t.Errorf("ResolveColor(literal) = %#x, want %#x", gotLit, RGB(0x112233))
	}
	if gotAccent != light.Accent {
		t.Errorf("ResolveColor(ColorAccent) = %#x, want %#x", gotAccent, light.Accent)
	}
	if gotFaded != light.Accent.Faded(0.5) {
		t.Errorf("ResolveColor(ColorAccent.Faded(0.5)) = %#x, want %#x", gotFaded, light.Accent.Faded(0.5))
	}
	if gotOver != light.Text.Faded(0.12).Over(light.Surface) {
		t.Errorf("ResolveColor(Over) = %#x, want %#x", gotOver, light.Text.Faded(0.12).Over(light.Surface))
	}
	if gotCurrent != light.Text {
		t.Errorf("ResolveColor(CurrentColor) = %#x, want %#x", gotCurrent, light.Text)
	}

	app.SetAppearance(AppearanceDark)
	h.commit()
	dark := DefaultTheme().Dark
	if runs < 2 {
		t.Fatalf("Scope.ResolveColor did not subscribe to appearance changes (runs=%d)", runs)
	}
	if gotAccent != dark.Accent || gotFaded != dark.Accent.Faded(0.5) || gotOver != dark.Text.Faded(0.12).Over(dark.Surface) || gotCurrent != dark.Text {
		t.Errorf("dark ResolveColor = accent:%#x faded:%#x over:%#x cur:%#x", gotAccent, gotFaded, gotOver, gotCurrent)
	}
}

func TestSemanticThemeMultiSurfaceRootSetTheme(t *testing.T) {
	root := NewRoot(RootOptions{Post: func(func()) {}})
	defer root.Dispose()

	mainTree := NewTree(root, ApproxTextEngine{})
	mainTree.Resize(Size{Width: 200, Height: 100}, Geometry{})
	mainTree.Mount(func(cx *Scope) Node {
		return View{TestID: "main-box", Style: Style{Background: ColorSurface}}
	})

	secScope := &Scope{}
	root.adopt(secScope)
	secTree := newTree(secScope, ApproxTextEngine{}, 1)
	root.rt.surfaces = append(root.rt.surfaces, secTree)
	secTree.Resize(Size{Width: 200, Height: 100}, Geometry{})
	secTree.Mount(func(cx *Scope) Node {
		return View{TestID: "sec-box", Style: Style{Background: ColorSurface}}
	})

	mainTree.Commit()
	secTree.Commit()

	if got := findByTestID(secTree.view, "sec-box").sent.viewStyle.Background; got != DefaultTheme().Light.Surface {
		t.Fatalf("initial sec-box bg = %#x, want %#x", got, DefaultTheme().Light.Surface)
	}

	// Installing SetTheme on root for the FIRST time after mount updates BOTH main and secondary surfaces.
	custom := DefaultTheme().Clone()
	custom.Light.Surface = RGB(0x224488)
	root.SetTheme(custom)

	mainTree.Commit()
	secTree.Commit()

	if got := findByTestID(mainTree.view, "main-box").sent.viewStyle.Background; got != RGB(0x224488) {
		t.Fatalf("main-box after root SetTheme = %#x, want 0x224488ff", got)
	}
	if got := findByTestID(secTree.view, "sec-box").sent.viewStyle.Background; got != RGB(0x224488) {
		t.Fatalf("sec-box after root SetTheme = %#x, want 0x224488ff", got)
	}

	// A second SetTheme update also propagates to both surfaces.
	custom2 := DefaultTheme().Clone()
	custom2.Light.Surface = RGB(0x884422)
	root.SetTheme(custom2)

	mainTree.Commit()
	secTree.Commit()

	if got := findByTestID(secTree.view, "sec-box").sent.viewStyle.Background; got != RGB(0x884422) {
		t.Fatalf("sec-box after second root SetTheme = %#x, want 0x884422ff", got)
	}
}

func TestStyleDataAndGroupStyleUsesPalette(t *testing.T) {
	ds := Style{Data: []DataStyle{{Name: "active", Style: &Style{Background: ColorAccent}}}}
	if !ds.usesPalette() {
		t.Fatal("Style.Data with palette Color did not report usesPalette() == true")
	}
	gs := Style{GroupStyle: &GroupStyle{Hover: &Style{Background: ColorSurfaceHover}}}
	if !gs.usesPalette() {
		t.Fatal("Style.GroupStyle.Hover with palette Color did not report usesPalette() == true")
	}
	gds := Style{GroupStyle: &GroupStyle{Data: []DataStyle{{Name: "open", Style: &Style{Color: ColorTextMuted}}}}}
	if !gds.usesPalette() {
		t.Fatal("Style.GroupStyle.Data with palette Color did not report usesPalette() == true")
	}
}
