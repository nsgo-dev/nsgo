package core

import (
	"hash/maphash"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLiteralColorsNeverAliasDeferredMarkers(t *testing.T) {
	red := RGB(0xff0000)
	drawnBG := func(c Color) Color {
		s := Style{Background: c}
		return s.viewStyle(Size{Width: 20, Height: 20}, red, false).Background
	}
	drawnBorder := func(c Color) Color {
		s := Style{BorderWidth: 2, BorderColor: c}
		return s.viewStyle(Size{Width: 20, Height: 20}, red, false).BorderColor
	}

	// Exact reproduction values from #4296 before parsing any mix.
	literal, err := ParseColor("#010203")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		c    Color
		want Color
	}{
		{"ParseColor(#010203)", literal, 0x010203ff},
		{"RGB(0x010203)", RGB(0x010203), 0x010203ff},
		{"RGBA(0x010203, 0.5)", RGBA(0x010203, 0.5), 0x01020380},
		{"RGBA(0, 1/255)", RGBA(0, 1.0/255), 0x00000001},
		{"Color(0x7f000000)", Color(0x7f000000), 0x7f000000},
		{"Color(0x7f000100)", Color(0x7f000100), 0x7f000100},
		{"Color(0x7fffff00)", Color(0x7fffff00), 0x7fffff00},
	}

	// Parse deferred mixes via both ParseColor (must error) and ParseColorValue
	// (must return self-contained deferred values without touching literals).
	if _, err := ParseColor("color-mix(in srgb, currentColor, white)"); err == nil {
		t.Fatal("ParseColor accepted deferred color-mix")
	}
	mix, err := ParseColorValue("color-mix(in srgb, currentColor, white)")
	if err != nil || !mix.IsDeferred() || mix.Color != 0 {
		t.Fatalf("ParseColorValue(mix) = %+v, %v", mix, err)
	}
	if _, err := ParseColorValue("color-mix(in oklab, currentColor 25%, blue)"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range cases {
		if got := drawnBG(tc.c); got != tc.want {
			t.Errorf("%s background = %08x, want %08x", tc.name, uint32(got), uint32(tc.want))
		}
		if got := drawnBorder(tc.c); got != tc.want {
			t.Errorf("%s border = %08x, want %08x", tc.name, uint32(got), uint32(tc.want))
		}
		sideStyle := Style{Borders: All(1), BorderColors: EdgeColors{Top: tc.c, Right: tc.c, Bottom: tc.c, Left: tc.c}}
		if got := sideStyle.viewStyle(Size{Width: 20, Height: 20}, red, false).BorderColor; got != tc.want {
			t.Errorf("%s per-side border = %08x, want %08x", tc.name, uint32(got), uint32(tc.want))
		}
		outlineStyle := Style{OutlineWidth: 2, OutlineColor: tc.c}
		vsOutline := outlineStyle.viewStyle(Size{Width: 20, Height: 20}, red, false)
		if tc.want&0xff != 0 && vsOutline.Outline.Color != tc.want {
			t.Errorf("%s outline = %08x, want %08x", tc.name, uint32(vsOutline.Outline.Color), uint32(tc.want))
		}
		if tc.want&0xff == 0 && vsOutline.Outline.Color != 0 {
			t.Errorf("%s transparent outline drew %08x", tc.name, uint32(vsOutline.Outline.Color))
		}
		extra := Style{
			ShadowColor: tc.c,
			TintColor:   tc.c,
			Shadows:     []BoxShadow{{Blur: 4, Color: tc.c}},
			Gradients:   []Gradient{LinearGradient(90, tc.c, RGB(0xffffff))},
			Filters:     []Filter{DropShadow(Point{}, 2, tc.c)},
		}
		vsExtra := extra.viewStyle(Size{Width: 20, Height: 20}, red, false)
		if vsExtra.ShadowColor != tc.want {
			t.Errorf("%s ShadowColor = %08x, want %08x", tc.name, uint32(vsExtra.ShadowColor), uint32(tc.want))
		}
		if vsExtra.TintColor != tc.want {
			t.Errorf("%s TintColor = %08x, want %08x", tc.name, uint32(vsExtra.TintColor), uint32(tc.want))
		}
		if tc.want&0xff != 0 {
			if len(vsExtra.Effects.Shadows) != 1 || vsExtra.Effects.Shadows[0].Color != tc.want {
				t.Errorf("%s box shadow = %+v, want %08x", tc.name, vsExtra.Effects.Shadows, uint32(tc.want))
			}
		} else if len(vsExtra.Effects.Shadows) != 0 {
			t.Errorf("%s transparent box shadow kept %+v", tc.name, vsExtra.Effects.Shadows)
		}
		if got := vsExtra.Effects.Gradients[0].Stops[0].Color; got != tc.want {
			t.Errorf("%s gradient stop = %08x, want %08x", tc.name, uint32(got), uint32(tc.want))
		}
		if got := vsExtra.Effects.Filters[0].Shadow.Color; got != tc.want {
			t.Errorf("%s drop shadow = %08x, want %08x", tc.name, uint32(got), uint32(tc.want))
		}
	}

	// Tailwind arbitrary literal #010203 also stays literal even alongside red text.
	tw := styled(t, "text-red-500 bg-[#010203] border-2 border-[#010203]")
	vs := tw.viewStyle(Size{Width: 20, Height: 20}, red, false)
	want(t, "tw bg-[#010203]", vs.Background, Color(0x010203ff))
	want(t, "tw border-[#010203]", vs.BorderColor, Color(0x010203ff))
}

func TestDeferredMixDoesNotLeakAcrossStylesOrEngines(t *testing.T) {
	var textA, textB *Signal[Color]
	hostA := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		textA = NewSignal(cx, RGB(0xff0000))
		return View{
			StyleFunc: func() Style { return Style{Color: textA.Get()} },
			Children: []Node{
				View{TestID: "lit-zero-mix", Style: Style{Background: Color(0x7f000000), BorderWidth: 1, BorderColor: RGBA(0, 1.0/255)}},
				View{TestID: "lit-tw", Class: "bg-[#010203] border border-[#010203]"},
			},
		}
	})
	hostA.commit()

	// Second independent engine parses multiple deferred mixes.
	hostB := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		textB = NewSignal(cx, RGB(0xff0000))
		return View{
			StyleFunc: func() Style { return Style{Color: textB.Get()} },
			Children: []Node{
				View{TestID: "mix-simple", Class: "bg-[color-mix(in_srgb,currentColor,white)]"},
				View{TestID: "mix-nested", Class: "bg-[color-mix(in_srgb,color-mix(in_oklab,currentColor_40%,#0000ff),white_25%)]"},
			},
		}
	})
	hostB.commit()

	// Engine B's deferred mixes resolve against Engine B's text color.
	if got := hostB.find("mix-simple").sent.viewStyle.Background; got != 0xff8080ff {
		t.Errorf("hostB mix-simple (red) = %08x, want ff8080ff", uint32(got))
	}
	wantNestedRed := driver.MixColors(driver.MixColors(RGB(0xff0000), RGB(0x0000ff), 0.6, ColorSpaceOklab), RGB(0xffffff), 0.25, ColorSpaceSRGB)
	if got := hostB.find("mix-nested").sent.viewStyle.Background; got != wantNestedRed {
		t.Errorf("hostB mix-nested (red) = %08x, want %08x", uint32(got), uint32(wantNestedRed))
	}

	// Re-committing Engine A with a new text color never mutates its literals.
	textA.Set(RGB(0x00ff00))
	hostA.commit()
	litA := hostA.find("lit-zero-mix").sent.viewStyle
	if litA.Background != Color(0x7f000000) || litA.BorderColor != Color(0x00000001) {
		t.Errorf("hostA literal view = bg:%08x border:%08x, want 7f000000/00000001", uint32(litA.Background), uint32(litA.BorderColor))
	}
	twA := hostA.find("lit-tw").sent.viewStyle
	if twA.Background != Color(0x010203ff) || twA.BorderColor != Color(0x010203ff) {
		t.Errorf("hostA tw literal = bg:%08x border:%08x, want 010203ff/010203ff", uint32(twA.Background), uint32(twA.BorderColor))
	}

	// Engine B updates cleanly when its own text color changes.
	textB.Set(RGB(0x0000ff))
	hostB.commit()
	if got := hostB.find("mix-simple").sent.viewStyle.Background; got != 0x8080ffff {
		t.Errorf("hostB mix-simple (blue) = %08x, want 8080ffff", uint32(got))
	}
}

func TestDeferredColorsResolveAgainstInheritedTextColor(t *testing.T) {
	var ink *Signal[Color]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		ink = NewSignal(cx, RGB(0xff0000))
		return View{
			StyleFunc: func() Style { return Style{Color: ink.Get()} },
			Children: []Node{
				View{TestID: "explicit-cur", Style: Style{DeferredColors: &DeferredColors{Background: CurrentColor}}},
				View{TestID: "tw-alpha", Class: "bg-current/50 border-2 border-current/50 outline-2 outline-current/50"},
				View{TestID: "tw-sides", Class: "border-t-2 border-t-current/50 border-b-2 border-b-[#010203]"},
				View{TestID: "tw-effects", Class: "ring-2 ring-current/50 shadow-md shadow-current/50 drop-shadow-md drop-shadow-current/50 bg-linear-to-r from-current/50 to-blue-500"},
				View{TestID: "tw-mix-alpha", Class: "bg-[color-mix(in_srgb,currentColor,white)]/50"},
				Text{TestID: "tw-text", Content: "hi", Class: "text-current/50 underline decoration-current/50", Spans: []Span{{Content: "s", Class: "bg-current/50"}}},
				Input{TestID: "tw-input", Value: func() string { return "x" }, Class: "caret-current/50 placeholder:text-current/50 selection:bg-current/50"},
				Canvas{TestID: "tw-canvas", Class: "fill-current/50 stroke-current/50", Draw: func(d *Drawing, _ Size) {
					d.FillFromView(PaintNone).FillRect(0, 0, 10, 10)
					d.StrokeFromView(PaintNone).StrokeRect(0, 0, 10, 10)
				}},
			},
		}
	})

	check := func(base Color) {
		t.Helper()
		half := base.Faded(0.5)
		want(t, "explicit-cur", h.find("explicit-cur").sent.viewStyle.Background, base)

		twAlpha := h.find("tw-alpha").sent.viewStyle
		want(t, "tw-alpha bg", twAlpha.Background, half)
		want(t, "tw-alpha border", twAlpha.BorderColor, half)
		want(t, "tw-alpha outline", twAlpha.Outline.Color, half)

		twSides := h.find("tw-sides").sent.viewStyle
		want(t, "tw-sides top", twSides.BorderColors.Top, half)
		want(t, "tw-sides bottom literal", twSides.BorderColors.Bottom, Color(0x010203ff))

		twEff := h.find("tw-effects").sent.viewStyle.Effects
		if twEff == nil || len(twEff.Shadows) < 2 || len(twEff.Filters) < 1 || len(twEff.Gradients) < 1 {
			t.Fatalf("tw-effects missing effects: %+v", twEff)
		}
		want(t, "tw-effects ring", twEff.Shadows[0].Color, half)
		want(t, "tw-effects shadow", twEff.Shadows[1].Color, half)
		want(t, "tw-effects drop-shadow", twEff.Filters[0].Shadow.Color, half)
		want(t, "tw-effects gradient from", twEff.Gradients[0].Stops[0].Color, half)

		wantMixHalf := driver.MixColors(base, RGB(0xffffff), 0.5, ColorSpaceSRGB).Faded(0.5)
		want(t, "tw-mix-alpha", h.find("tw-mix-alpha").sent.viewStyle.Background, wantMixHalf)

		tx := h.find("tw-text").text.text
		want(t, "tw-text color", tx.Style.Color, half)
		// decoration-current/50 resolves against the text's own color (half) -> 25% alpha.
		want(t, "tw-text decoration", tx.Style.DecorationColor, half.Faded(0.5))
		want(t, "tw-text span bg", tx.Spans[0].Background.Color, half.Faded(0.5))

		in := h.find("tw-input").input.config
		want(t, "tw-input caret", in.CaretColor, half)
		want(t, "tw-input placeholder", in.PlaceholderColor, half)
		want(t, "tw-input selection", in.SelectionColor, half)

		cn := h.find("tw-canvas").canvas
		want(t, "tw-canvas fill", cn.paint.Fill.Color(base), half)
		want(t, "tw-canvas stroke", cn.paint.Stroke.Color(base), half)
	}

	h.commit()
	check(RGB(0xff0000))

	ink.Set(RGB(0x00ff00))
	h.commit()
	check(RGB(0x00ff00))
}

func TestDeferredColorMergeCacheAndInteractionLook(t *testing.T) {
	// Literal over deferred clears deferred; deferred over literal clears literal.
	defBG := Style{DeferredColors: &DeferredColors{Background: CurrentColor}}
	litBG := Style{Background: RGB(0x010203)}

	overLit := defBG.Merge(litBG)
	if overLit.DeferredColors != nil || overLit.Background != RGB(0x010203) {
		t.Fatalf("def.Merge(lit) = bg:%#x deferred:%+v", overLit.Background, overLit.DeferredColors)
	}
	overDef := litBG.Merge(defBG)
	if overDef.Background != 0 || overDef.DeferredColors == nil || !overDef.DeferredColors.Background.IsCurrentColor() {
		t.Fatalf("lit.Merge(def) = bg:%#x deferred:%+v", overDef.Background, overDef.DeferredColors)
	}

	// Side-by-side border colors merge literal and deferred per side.
	a := Style{Borders: All(1), BorderColors: EdgeColors{Top: RGB(0x010203)}, DeferredColors: &DeferredColors{BorderColors: DeferredEdgeColors{Bottom: CurrentColor}}}
	b := Style{DeferredColors: &DeferredColors{BorderColors: DeferredEdgeColors{Top: CurrentColor.WithAlpha(0.5)}}}
	merged := mergeStyles(a, b)
	vs := merged.viewStyle(Size{Width: 10, Height: 10}, RGB(0x00ff00), false)
	want(t, "merged top", vs.BorderColors.Top, RGB(0x00ff00).Faded(0.5))
	want(t, "merged bottom", vs.BorderColors.Bottom, RGB(0x00ff00))

	// Hover state with deferred background hides base gradient and builds visual patch.
	grad := styled(t, "bg-linear-to-b from-zinc-700 to-zinc-800 hover:bg-current/50")
	if grad.Hover == nil || grad.Hover.Gradients == nil || len(grad.Hover.Gradients) != 0 {
		t.Fatalf("hover:bg-current/50 did not hide base gradient: %+v", grad.Hover)
	}
	hoverOnly := styled(t, "bg-white hover:bg-current/50")
	restVS := hoverOnly.viewStyle(Size{Width: 20, Height: 20}, RGB(0x0000ff), false)
	patch := diffVisualPatch(hoverOnly, hoverOnly.Hover, restVS, Size{Width: 20, Height: 20}, RGB(0x0000ff), false, nil)
	if patch == nil || !patch.HasBackground || patch.Background != RGB(0x0000ff).Faded(0.5) {
		t.Fatalf("diffVisualPatch(hover:bg-current/50) = %+v", patch)
	}

	// sameStyle, hashStyle and internStyle handle structural equality and zero DeferredColors.
	mix1, _ := ParseColorValue("color-mix(in srgb, currentColor, white)")
	mix2, _ := ParseColorValue("color-mix(in srgb, currentColor, white)")
	s1 := Style{DeferredColors: &DeferredColors{Background: mix1.Deferred}}
	s2 := Style{DeferredColors: &DeferredColors{Background: mix2.Deferred}}
	if !sameStyle(&s1, &s2) {
		t.Error("sameStyle = false for structurally equal deferred mixes")
	}
	seed := maphash.MakeSeed()
	if hashStyle(seed, &s1) != hashStyle(seed, &s2) {
		t.Error("hashStyle differed for structurally equal deferred mixes")
	}
	rt := &runtime{}
	p1, p2 := rt.internStyle(&s1), rt.internStyle(&s2)
	if p1 != p2 {
		t.Error("internStyle did not deduplicate structurally equal deferred styles")
	}
	// Mutating caller's DeferredColors after interning does not corrupt interned style.
	s1.DeferredColors.Background = CurrentColor
	if !p1.DeferredColors.Background.Equal(mix2.Deferred) {
		t.Error("caller mutation corrupted interned DeferredColors")
	}
	// Empty DeferredColors compares equal to zeroStyle.
	empty := Style{DeferredColors: &DeferredColors{}}
	if !sameStyle(&empty, &zeroStyle) || !isZeroStyle(&empty) {
		t.Error("Style with all-zero DeferredColors should equal zeroStyle")
	}

	// Independently constructed deferred colors deduplicate inside textFieldCache.
	tf1 := (&Style{
		DeferredColors: &DeferredColors{
			SelectionColor:      CurrentColor.WithAlpha(0.5),
			TextDecorationColor: mix1.Deferred,
		},
		Fill: PaintDeferred(mix1.Deferred),
	}).inherit(textFields{Color: RGB(0xff0000)})
	tf2 := (&Style{
		DeferredColors: &DeferredColors{
			SelectionColor:      CurrentColor.WithAlpha(0.5),
			TextDecorationColor: mix2.Deferred,
		},
		Fill: PaintDeferred(mix2.Deferred),
	}).inherit(textFields{Color: RGB(0xff0000)})
	if tf1 != tf2 {
		t.Error("structurally equal deferred textFields did not compare == equal")
	}
	if rt.internTextFields(tf1) != rt.internTextFields(tf2) {
		t.Error("internTextFields did not deduplicate structurally equal deferred textFields")
	}
}

func TestDeferredTextColorZeroAlphaAndInheritedSelectionFastPath(t *testing.T) {
	var textSig *Signal[Color]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		textSig = NewSignal(cx, RGB(0xff0000))
		return View{
			Style: Style{Color: RGB(0x000000)},
			Children: []Node{
				// text-current/0 on opaque black must stay transparent on descendants, not reset to Palette.Text.
				View{
					Class: "text-current/0",
					Children: []Node{
						Text{TestID: "zero-alpha-child", Content: "hidden"},
					},
				},
				// Text-color-only StyleFunc updates must still refresh inherited deferred SelectionColor.
				View{
					Class: "selection:bg-current/50",
					Children: []Node{
						Text{
							TestID:  "sel-fast",
							Content: "select me",
							StyleFunc: func() Style {
								return Style{Color: textSig.Get()}
							},
						},
					},
				},
				// scrolledOver resolves deferred backgrounds.
				View{
					Style: Style{Color: RGB(0x00ff00), DeferredColors: &DeferredColors{Background: CurrentColor.WithAlpha(0.5)}},
					Children: []Node{
						Scroll{TestID: "scroll-bg", Children: []Node{Text{Content: "row"}}},
					},
				},
			},
		}
	})
	h.commit()

	zeroChild := h.find("zero-alpha-child").text.text.Style.Color
	if zeroChild&0xff != 0 {
		t.Errorf("zero-alpha descendant text color = %08x, want alpha 0 (not Palette.Text)", uint32(zeroChild))
	}

	selNode := h.find("sel-fast")
	want(t, "initial inherited deferred selection", selNode.props.SelectionColor, RGB(0xff0000).Faded(0.5))
	textSig.Set(RGB(0x0000ff))
	h.commit()
	want(t, "updated inherited deferred selection", selNode.props.SelectionColor, RGB(0x0000ff).Faded(0.5))

	scNode := h.find("scroll-bg")
	want(t, "scrolledOver deferred bg", h.tree.scrolledOver(scNode), RGB(0x00ff00).Faded(0.5))
}
