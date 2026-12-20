package core

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSemanticThemeColorsResolveAndRestyleInPlace(t *testing.T) {
	light := DefaultTheme().Light
	dark := DefaultTheme().Dark

	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		return VStack(
			HStack(
				Label("Title").Size(16).Semibold().Color(ColorText).WithTestID("title"),
				Label("Subtitle").Size(13).Color(ColorTextMuted).WithTestID("sub"),
				Label("Custom").Color(NamedColorRole("inset")).WithTestID("named"),
				Label("Faded").Color(ColorAccent.Faded(0.5)).WithTestID("faded"),
			).
				Gap(12).
				Padding(16).
				Bg(ColorSurface).
				Border(1, ColorBorder).
				Rounded(12).
				Hover(Style{}.WithBg(ColorSurfaceHover).WithBorderColor(ColorAccent)).
				WithTestID("card"),
			VStack().Bg(ColorDanger).WithTestID("danger"),
			VStack().Bg(ColorWarning).WithTestID("warning"),
			VStack().Bg(ColorSuccess).WithTestID("success"),
			VStack().Bg(ColorAccent).WithTestID("accent"),
			VStack().Bg(ColorAccentHover).WithTestID("accent-hover"),
			VStack().Bg(ColorAccentPressed).WithTestID("accent-pressed"),
			VStack().Bg(ColorAccentText).WithTestID("accent-text"),
			VStack().Bg(ColorSurfacePressed).WithTestID("surface-pressed"),
			VStack().Bg(ColorBackground).WithTestID("bg"),
			VStack().Bg(ColorSelection).WithTestID("selection"),
			VStack().Bg(ColorFocus).WithTestID("focus"),
			VStack().Bg(ColorScrollbar).WithTestID("scrollbar"),
		).Gap(8)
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
		return HStack(
			VStack(Label("main").Color(ColorText).WithTestID("main-text")).Bg(ColorSurface).WithTestID("main-box"),
			Func(func(cx *Scope) Node {
				sideScope = cx
				cx.SetTheme(custom)
				cx.SetSubtreeAppearance(AppearanceDark)
				return VStack(
					Label("side").Color(ColorText).WithTestID("side-text"),
					VStack().Bg(NamedColorRole("brand")).WithTestID("side-brand"),
				).Bg(ColorSurface).WithTestID("side-box")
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

func TestStyleHelpersWithColorSourceAndOverrides(t *testing.T) {
	// Literal overrides semantic role and vice versa cleanly.
	s := Style{}.WithBg(ColorSurface).WithColor(ColorText).WithBorder(2, ColorBorder)
	if s.Background != 0 || s.DeferredColors == nil || !s.DeferredColors.Background.UsesPalette() {
		t.Fatalf("WithBg(ColorSurface) = bg:%#x deferred:%+v", s.Background, s.DeferredColors)
	}
	s = s.WithBg(RGB(0x112233))
	if s.Background != RGB(0x112233) || s.DeferredColors.Background.IsSet() {
		t.Fatalf("WithBg(literal) did not clear deferred background: bg:%#x deferred:%+v", s.Background, s.DeferredColors)
	}
	s = s.WithColor(RGB(0x445566)).WithBorderColor(RGB(0x778899))
	if s.DeferredColors != nil {
		t.Fatalf("clearing all deferred fields left non-nil DeferredColors: %+v", s.DeferredColors)
	}

	// OutlineColor and TintColor accept semantic roles too.
	s2 := Style{OutlineWidth: 2}.WithOutlineColor(ColorFocus).WithTintColor(ColorAccent)
	p := DefaultTheme().Light
	vs := s2.viewStyleWithPalette(Size{Width: 40, Height: 20}, p.Text, false, p.lookup())
	if vs.Outline.Color != p.Focus {
		t.Errorf("Outline.Color = %#x, want %#x", vs.Outline.Color, p.Focus)
	}
	if vs.TintColor != p.Accent {
		t.Errorf("TintColor = %#x, want %#x", vs.TintColor, p.Accent)
	}

	// Color remains strictly literal with zero marker bits.
	for _, c := range []Color{0x00000100, 0x01020304, 0xffffffff, RGB(0x123456)} {
		v := VStack().Bg(c)
		if v.Style.Background != c || v.Style.DeferredColors != nil {
			t.Errorf("literal color %#x altered: bg=%#x deferred=%+v", c, v.Style.Background, v.Style.DeferredColors)
		}
	}
}

func TestZStackOverlaySizingAndAlignment(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		return VStack(
			// 1. Auto-sized ZStack sizes to largest child (100x80), and unsized bg stretches to match.
			ZStack(
				VStack().Bg(ColorSurface).WithTestID("auto-bg"),
				VStack().Size(100, 60).WithTestID("auto-wide"),
				VStack().Size(40, 80).WithTestID("auto-tall"),
			).WithTestID("z-auto"),

			// 2. Centered ZStack centers smaller child inside largest child.
			ZStack(
				VStack().Size(100, 80).WithTestID("center-big"),
				VStack().Size(20, 20).WithTestID("center-small"),
			).Center().WithTestID("z-center"),

			// 3. Explicit-size ZStack with Center centers every child inside the explicit box.
			ZStack(
				VStack().Size(40, 20).WithTestID("fixed-child"),
			).Size(200, 100).Center().WithTestID("z-fixed"),

			// 4. AlignEnd + JustifyEnd pins smaller child to bottom-right.
			ZStack(
				VStack().Size(100, 80).WithTestID("end-big"),
				VStack().Size(20, 16).WithTestID("end-badge"),
			).AlignEnd().JustifyEnd().WithTestID("z-end"),

			// 5. Transparent regions (Group/Show) still overlay in cell (1,1), with padding.
			ZStack(
				VStack().Size(60, 40).WithTestID("pad-base"),
				Group{
					Show{When: func() bool { return true }, Then: func(*Scope) Node {
						return VStack().Size(20, 10).AlignSelf(AlignEnd).WithTestID("pad-over")
					}},
				},
			).Padding(10).WithTestID("z-pad"),
		).AlignStart()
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
}

func TestLabelAndLabelfReactivity(t *testing.T) {
	var name *Signal[string]
	var count *Signal[int]
	var price *Signal[float64]
	var active *Signal[bool]

	h := newHost(t, Size{Width: 300, Height: 200}, func(cx *Scope) Node {
		name = NewSignal(cx, "Ada")
		count = NewSignal(cx, 3)
		price = NewSignal(cx, 12.5)
		active = NewSignal(cx, true)
		doubled := NewMemo(cx, func() int { return count.Get() * 2 })
		return VStack(
			Label("static").WithTestID("l-static"),
			Label(name).WithTestID("l-sig"),
			Label(func() string { return "hi " + name.Get() }).WithTestID("l-fn"),
			Label((*Signal[string])(nil)).WithTestID("l-nil"),
			Labelf("plain %d", 42).WithTestID("f-static"),
			Labelf("Count: %d", count).WithTestID("f-int"),
			Labelf("$%.2f USD", price).WithTestID("f-float"),
			Labelf("Hello %s!", name).WithTestID("f-str"),
			Labelf("Double: %d", doubled).WithTestID("f-memo"),
			Labelf("%s has %d (active=%v) %%", name, count, active).WithTestID("f-multi"),
		)
	})
	h.commit()

	wantText := func(id, want string) {
		t.Helper()
		if got := h.find(id).text.content; got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}

	wantText("l-static", "static")
	wantText("l-sig", "Ada")
	wantText("l-fn", "hi Ada")
	wantText("l-nil", "")
	wantText("f-static", "plain 42")
	wantText("f-int", "Count: 3")
	wantText("f-float", "$12.50 USD")
	wantText("f-str", "Hello Ada!")
	wantText("f-memo", "Double: 6")
	wantText("f-multi", "Ada has 3 (active=true) %")

	name.Set("Grace")
	count.Set(7)
	price.Set(99.95)
	active.Set(false)
	h.commit()

	wantText("l-sig", "Grace")
	wantText("l-fn", "hi Grace")
	wantText("f-int", "Count: 7")
	wantText("f-float", "$99.95 USD")
	wantText("f-str", "Hello Grace!")
	wantText("f-memo", "Double: 14")
	wantText("f-multi", "Grace has 7 (active=false) %")
}

func TestFluentMethodsAndCustomUserHelpers(t *testing.T) {
	// Custom user helpers returning *View / *Text automatically inherit all fluent methods.
	card := func(children ...Node) *View {
		return VStack(children...).Padding(16).Bg(ColorSurface).Rounded(12).Border(1, ColorBorder)
	}
	heading := func(s string) *Text {
		return Label(s).Size(18).Bold().Color(ColorText)
	}

	pressed := false
	textPressed := false
	v := card(
		heading("Hello").
			Lines(2).
			AlignCenter().
			Tabular().
			Grow(2).
			With(Style{LetterSpacing: 1}).
			WithClass("tracking-tight").
			WithClass("italic").
			WithOnPress(func(PressEvent) { textPressed = true }).
			WithTestID("h"),
		Spacer(),
		HStack(
			Label("med").Medium().AlignEnd().Weight(FontWeightMedium),
			Label("semi").Semibold(),
		).
			Padding(4, 8).
			Margin(2, 4, 6, 8).
			MinWidth(10).MinHeight(12).MaxWidth(200).MaxHeight(100).
			WidthPct(50).HeightPct(25).
			NoShrink().
			AlignStretch().
			JustifyBetween().
			Wrap().
			Shadow(2).
			Opacity(0.8).
			Clip().
			With(Style{ZIndex: 3}).
			WithClass("p-1").
			WithClass("m-1").
			WithOnPress(func(PressEvent) { pressed = true }).
			WithTestID("row"),
		VStack().PaddingEdges(Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}).Fill().Grow().WithTestID("fill"),
	).Shadow(1).WithTestID("card")

	if v.Style.Padding != All(16) || v.Style.CornerRadius != 12 || len(v.Style.Shadows) != 2 {
		t.Fatalf("card style = %+v", v.Style)
	}

	// Verify 1/2/3/4 arg Padding/Margin shorthand.
	if got := VStack().Padding(10).Style.Padding; got != All(10) {
		t.Errorf("Padding(10) = %+v", got)
	}
	if got := VStack().Padding(4, 8).Style.Padding; got != Symmetric(4, 8) {
		t.Errorf("Padding(4, 8) = %+v", got)
	}
	if got := VStack().Padding(1, 2, 3).Style.Padding; got != (Edges{Top: 1, Right: 2, Bottom: 3, Left: 2}) {
		t.Errorf("Padding(1, 2, 3) = %+v", got)
	}
	if got := VStack().Margin(1, 2, 3, 4).Style.Margin; got != (Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}) {
		t.Errorf("Margin(1, 2, 3, 4) = %+v", got)
	}

	// Verify Shadow(0) clears.
	if got := VStack().Shadow(3).Shadow(0).Style.Shadows; got != nil {
		t.Errorf("Shadow(0) = %+v, want nil", got)
	}

	// Mount everything and verify handlers, TestID, Class, and StyleFunc work end-to-end.
	var dyn *Signal[Points]
	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		dyn = NewSignal(cx, Points(10))
		return VStack(
			v,
			VStack().WithStyleFunc(func() Style { return Style{Width: Pt(dyn.Get()), Height: Pt(20)} }).WithTestID("dyn"),
			(*View)(nil),
			(*Text)(nil),
		)
	})
	h.commit()

	if h.find("card") == nil || h.find("h") == nil || h.find("row") == nil || h.find("fill") == nil {
		t.Fatal("fluent views/texts did not mount with expected TestIDs")
	}
	if got := h.find("h").text.maxLines; got != 2 {
		t.Errorf("heading maxLines = %d, want 2", got)
	}
	if got := h.find("dyn").frame.Size.Width; got != 10 {
		t.Errorf("dyn initial width = %v, want 10", got)
	}
	dyn.Set(55)
	h.commit()
	if got := h.find("dyn").frame.Size.Width; got != 55 {
		t.Errorf("dyn updated width = %v, want 55", got)
	}

	// Press handlers mounted via WithOnPress fire cleanly.
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("row").id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("h").id})
	if !pressed || !textPressed {
		t.Errorf("press handlers: view=%v text=%v, want true/true", pressed, textPressed)
	}
}

func TestPointerCheckTwinsParity(t *testing.T) {
	var caughtView, caughtText string
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return VStack(
			// Stacking twins on pointer forms are allowed.
			VStack().WithClass("p-1").WithStyleFunc(func() Style { return Style{Height: Pt(10)} }).WithTestID("ok"),
			Catch{
				Try: func(cx *Scope) Node {
					v := VStack().WithTestID("a")
					v.TestIDFunc = func() string { return "b" }
					return v
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtView = err.Error()
					return nil
				},
			},
			Catch{
				Try: func(cx *Scope) Node {
					tx := Label("a")
					tx.ContentFunc = func() string { return "b" }
					return tx
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtText = err.Error()
					return nil
				},
			},
		)
	})
	h.commit()

	if h.find("ok") == nil {
		t.Fatal("pointer View with stacking twins did not mount")
	}
	if !strings.Contains(caughtView, "core.View sets both TestID and TestIDFunc") {
		t.Errorf("pointer View checkTwins caught %q", caughtView)
	}
	if !strings.Contains(caughtText, "core.Text sets both Content and ContentFunc") {
		t.Errorf("pointer Text checkTwins caught %q", caughtText)
	}
}

func TestViewAdd(t *testing.T) {
	card := func() *View {
		return VStack().Gap(8).Padding(12).Bg(ColorSurface).Rounded(10)
	}

	// Single Add with styles first, children below.
	single := card().Add(
		Label("Title").WithTestID("title"),
		Label("Subtitle").WithTestID("sub"),
	)
	if len(single.Children) != 2 {
		t.Fatalf("single Add children = %d, want 2", len(single.Children))
	}

	// Empty Add and all-nil Add are no-ops.
	empty := VStack().Add().Add(nil, nil)
	if len(empty.Children) != 0 {
		t.Fatalf("empty/nil Add children = %d, want 0", len(empty.Children))
	}

	// Combining constructor children with repeated Add calls and nil skipping.
	var showBadge bool
	var maybeBadge Node
	if showBadge {
		maybeBadge = Label("Badge")
	}
	h := newHost(t, Size{Width: 300, Height: 200}, func(cx *Scope) Node {
		return card().WithTestID("root").Add(
			HStack(Label("first").WithTestID("c1")).
				Gap(6).
				Add(nil, Label("second").WithTestID("c2"), maybeBadge).
				Add(Label("third").WithTestID("c3"), nil),
		)
	})
	h.commit()

	root := h.find("root")
	if root == nil || len(root.children) != 1 {
		t.Fatalf("root children = %d, want 1", len(root.children))
	}
	row := root.children[0]
	if len(row.children) != 3 {
		t.Fatalf("row children = %d, want 3 (nil entries must be skipped)", len(row.children))
	}
	wantIDs := []string{"c1", "c2", "c3"}
	wantText := []string{"first", "second", "third"}
	for i, child := range row.children {
		if child.props.TestID != wantIDs[i] {
			t.Errorf("child %d TestID = %q, want %q", i, child.props.TestID, wantIDs[i])
		}
		if child.text == nil || child.text.content != wantText[i] {
			t.Errorf("child %d text = %v, want %q", i, child.text, wantText[i])
		}
	}
}

func TestFluentSingleEdgeBordersAndThemeSwitch(t *testing.T) {
	theme := DefaultTheme()
	lit := RGB(0x112233)
	h := newHost(t, Size{Width: 240, Height: 120}, func(cx *Scope) Node {
		cx.SetTheme(theme)
		return VStack().Add(
			VStack().Size(100, 40).Bg(ColorSurface).
				BorderTop(1, ColorBorder).
				BorderBottom(2, NamedColorRole("line")).
				BorderLeft(3, ColorAccent).
				BorderRight(4, lit).
				WithTestID("edges"),
			VStack().Size(100, 40).
				Border(1, ColorBorder).
				BorderBottom(2, ColorAccent).
				WithTestID("mixed"),
		)
	})
	h.commit()

	checkEdges := func(mode string, p Palette) {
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

		mvs := h.find("mixed").viewStyle()
		if want := (Edges{Top: 1, Right: 1, Bottom: 2, Left: 1}); mvs.Borders != want {
			t.Errorf("%s mixed borders = %+v, want %+v", mode, mvs.Borders, want)
		}
		wantMixed := EdgeColors{Top: p.Border, Right: p.Border, Bottom: p.Accent, Left: p.Border}
		if mvs.BorderColors != wantMixed {
			t.Errorf("%s mixed border colors = %+v, want %+v", mode, mvs.BorderColors, wantMixed)
		}
	}

	checkEdges("light", theme.Light)
	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	checkEdges("dark", theme.Dark)
}

func TestFluentViewErgonomicsAndStateStyles(t *testing.T) {
	theme := DefaultTheme()
	var sel, exp *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 160}, func(cx *Scope) Node {
		cx.SetTheme(theme)
		sel = NewSignal(cx, false)
		exp = NewSignal(cx, true)
		return HStack().AlignBaseline().Add(
			VStack().Size(80, 32).
				Bg(ColorSurface).
				RoundedContinuous(14).
				Active(Style{}.WithBg(ColorSurfacePressed)).
				SelectedStyle(Style{}.WithBg(ColorAccent)).
				FocusVisible(Style{OutlineWidth: 2}.WithOutlineColor(ColorFocus)).
				WithRole(RoleButton).
				WithLabel("Toggle item").
				WithSelected(sel.Get).
				WithExpanded(exp.Get).
				WithOnPress(func(PressEvent) {}).
				WithTestID("item"),
		).WithTestID("row")
	})
	h.commit()

	row := h.find("row")
	if row.style.AlignItems != AlignBaseline {
		t.Errorf("AlignBaseline set AlignItems = %v", row.style.AlignItems)
	}
	item := h.find("item")
	vs := item.viewStyle()
	if !vs.ContinuousCorners || vs.CornerRadius != 14 {
		t.Errorf("RoundedContinuous: ContinuousCorners=%v CornerRadius=%v", vs.ContinuousCorners, vs.CornerRadius)
	}
	if item.props.Role != RoleButton || item.props.Label != "Toggle item" {
		t.Errorf("accessibility props: Role=%v Label=%q", item.props.Role, item.props.Label)
	}
	if !item.props.Expanded {
		t.Errorf("WithExpanded: Expanded = false, want true")
	}
	if item.style.FocusVisible == nil || item.style.FocusVisible.OutlineWidth != 2 {
		t.Errorf("FocusVisible style missing: %+v", item.style.FocusVisible)
	}
	if look := item.interactionLook(vs); look == nil || look.Active == nil || !look.Active.HasBackground || look.Active.Background != theme.Light.SurfacePressed {
		t.Errorf("Active interactionLook light = %+v, want %v", look, theme.Light.SurfacePressed)
	}
	if vs.Background != theme.Light.Surface {
		t.Errorf("unselected bg = %v, want %v", vs.Background, theme.Light.Surface)
	}

	// Flipping Selected applies SelectedStyle and follows Light/Dark switch.
	sel.Set(true)
	exp.Set(false)
	h.commit()
	if !item.props.Selected || item.props.Expanded {
		t.Errorf("after signal flip: Selected=%v Expanded=%v", item.props.Selected, item.props.Expanded)
	}
	if got := item.viewStyle().Background; got != theme.Light.Accent {
		t.Errorf("selected light bg = %v, want %v", got, theme.Light.Accent)
	}

	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	if got := item.viewStyle().Background; got != theme.Dark.Accent {
		t.Errorf("selected dark bg = %v, want %v", got, theme.Dark.Accent)
	}
}

func TestFluentTextErgonomics(t *testing.T) {
	h := newHost(t, Size{Width: 300, Height: 120}, func(cx *Scope) Node {
		return VStack().Add(
			Label("Heading").
				Size(18).
				LineHeight(26).
				FontFamily("Menlo").
				Padding(4, 10).
				Width(180).
				WithRole(RoleHeader).
				WithTestID("heading"),
		)
	})
	h.commit()

	tx := h.find("heading")
	if tx == nil {
		t.Fatal("missing heading node")
	}
	if tx.style.LineHeight != 26 || tx.style.FontFamily != "Menlo" {
		t.Errorf("LineHeight=%v FontFamily=%q", tx.style.LineHeight, tx.style.FontFamily)
	}
	if tx.style.Padding != Symmetric(4, 10) {
		t.Errorf("Padding = %+v, want Symmetric(4, 10)", tx.style.Padding)
	}
	if tx.frame.Size.Width != 180 {
		t.Errorf("Width = %v, want 180", tx.frame.Size.Width)
	}
	if tx.props.Role != RoleHeader {
		t.Errorf("Role = %v, want RoleHeader", tx.props.Role)
	}
}

func TestFluentGlyphAndIconPointerMounting(t *testing.T) {
	svg1 := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M2 2h20v20H2z" fill="currentColor"/></svg>`))
	svg2 := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8" fill="currentColor"/></svg>`))
	theme := DefaultTheme()

	var cur *Signal[*SVG]
	pressed := false
	var caughtTwin string
	h := newHost(t, Size{Width: 200, Height: 120}, func(cx *Scope) Node {
		cx.SetTheme(theme)
		cur = NewSignal(cx, svg1)
		return HStack().Gap(8).Add(
			Glyph(svg1).Size(20).Color(ColorAccent).WithLabel("Static icon").WithClass("shrink-0").
				WithOnPress(func(PressEvent) { pressed = true }).WithTestID("g1"),
			GlyphFunc(cur.Get).Size(16).Color(NamedColorRole("info")).WithTestID("g2"),
			Catch{
				Try: func(cx *Scope) Node {
					ic := Glyph(svg1)
					ic.SVGFunc = cur.Get
					return ic
				},
				Fallback: func(cx *Scope, err error, _ func()) Node {
					caughtTwin = err.Error()
					return nil
				},
			},
		)
	})
	h.commit()

	g1 := h.find("g1")
	g2 := h.find("g2")
	if g1 == nil || g2 == nil || g1.icon == nil || g2.icon == nil {
		t.Fatalf("missing glyph nodes: g1=%v g2=%v", g1, g2)
	}
	if g1.frame.Size != (Size{Width: 20, Height: 20}) {
		t.Errorf("g1 size = %+v, want 20x20", g1.frame.Size)
	}
	if g2.frame.Size != (Size{Width: 16, Height: 16}) {
		t.Errorf("g2 size = %+v, want 16x16", g2.frame.Size)
	}
	if g1.props.Label != "Static icon" {
		t.Errorf("g1 label = %q, want Static icon", g1.props.Label)
	}
	if got := g1.icon.color.GetUntracked(); got != theme.Light.Accent {
		t.Errorf("g1 light color = %v, want %v", got, theme.Light.Accent)
	}
	if got := g2.icon.color.GetUntracked(); got != theme.Light.Colors["info"] {
		t.Errorf("g2 light color = %v, want %v", got, theme.Light.Colors["info"])
	}

	// Theme switch updates both icons in place.
	id1, id2 := g1.id, g2.id
	h.tree.SetAppearance(AppearanceDark)
	h.commit()
	if h.find("g1").id != id1 || h.find("g2").id != id2 {
		t.Fatal("theme switch rebuilt icon nodes instead of restyling in place")
	}
	if got := g1.icon.color.GetUntracked(); got != theme.Dark.Accent {
		t.Errorf("g1 dark color = %v, want %v", got, theme.Dark.Accent)
	}
	if got := g2.icon.color.GetUntracked(); got != theme.Dark.Colors["info"] {
		t.Errorf("g2 dark color = %v, want %v", got, theme.Dark.Colors["info"])
	}

	// Reactive SVGFunc updates and WithOnPress fires.
	cur.Set(svg2)
	h.commit()
	if g2.icon.currentSVGUntracked() != svg2 {
		t.Errorf("GlyphFunc did not update SVG")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: g1.id})
	if !pressed {
		t.Errorf("Glyph WithOnPress did not fire")
	}
	if !strings.Contains(caughtTwin, "core.Icon sets both SVG and SVGFunc") {
		t.Errorf("pointer Icon checkTwins caught %q", caughtTwin)
	}
}
