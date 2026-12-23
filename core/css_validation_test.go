package core

import (
	"math"
	"slices"
	"testing"
)

func TestCSSFilterValidation(t *testing.T) {
	for _, bad := range []string{
		"blur(-4px)",
		"blur(-0.5rem)",
		"blur(-1)",
		"blur(NaN)",
		"blur(inf)",
		"blur(3e38rem)",
		"brightness(-1)",
		"brightness(-50%)",
		"brightness(NaN)",
		"brightness(inf)",
		"brightness(-inf)",
		"contrast(-0.5)",
		"contrast(-10%)",
		"contrast(NaN%)",
		"grayscale(-0.5)",
		"grayscale(-10%)",
		"invert(-0.1)",
		"invert(-10%)",
		"opacity(-0.2)",
		"opacity(-20%)",
		"opacity(inf%)",
		"saturate(-2)",
		"saturate(-100%)",
		"sepia(-1)",
		"sepia(-100%)",
		"hue-rotate(NaNdeg)",
		"hue-rotate(3e38turn)",
		"blur(4px) brightness(-0.5)",
	} {
		if got, err := ParseFilters(bad); err == nil {
			t.Errorf("ParseFilters(%q) = %+v, nil; want error", bad, got)
		}
	}

	// Negative angles stay valid for hue-rotate().
	for _, tc := range []struct {
		css  string
		want float32
	}{
		{"hue-rotate(-90deg)", -90},
		{"hue-rotate(-0.25turn)", -90},
	} {
		got, err := ParseFilters(tc.css)
		if err != nil || len(got) != 1 || got[0] != HueRotate(tc.want) {
			t.Errorf("ParseFilters(%q) = (%+v, %v), want [%+v]", tc.css, got, err, HueRotate(tc.want))
		}
	}

	// Zero, empty defaults and >100% clamping for unit-interval filters stay valid.
	got, err := ParseFilters("blur() blur(0px) brightness(0) contrast(0%) saturate(0)")
	if err != nil {
		t.Fatalf("ParseFilters zero/default: %v", err)
	}
	wantZero := []Filter{Blur(0), Blur(0), Brightness(0), Contrast(0), Saturate(0)}
	if !slices.Equal(got, wantZero) {
		t.Errorf("zero/default filters = %+v, want %+v", got, wantZero)
	}

	got, err = ParseFilters("grayscale(0) grayscale(150%) invert(2) opacity(150%) sepia(200%)")
	if err != nil {
		t.Fatalf("ParseFilters clamp: %v", err)
	}
	wantClamp := []Filter{Grayscale(0), Grayscale(1), Invert(1), Fade(1), Sepia(1)}
	if !slices.Equal(got, wantClamp) {
		t.Errorf("clamped filters = %+v, want %+v", got, wantClamp)
	}
}

func TestCSSShadowSyntaxValidation(t *testing.T) {
	// drop-shadow() rejects inset, a 4th spread length (even 0px) and negative blur radii.
	for _, bad := range []string{
		"drop-shadow(inset 2px 2px 4px red)",
		"drop-shadow(inset 2px 2px 4px 8px red)",
		"drop-shadow(2px 2px 4px 8px red)",
		"drop-shadow(2px 2px 4px 0px red)",
		"drop-shadow(2px 2px 4px 0 red)",
		"drop-shadow(2px 2px -4px red)",
		"drop-shadow(2px 2px 4px red) drop-shadow(2px 2px 4px 0px blue)",
	} {
		if got, err := ParseFilters(bad); err == nil {
			t.Errorf("ParseFilters(%q) = %+v, nil; want error", bad, got)
		}
	}
	gotDrop, err := ParseFilters("drop-shadow(-2px -3px 4px red)")
	if err != nil || len(gotDrop) != 1 || gotDrop[0].Kind != FilterDropShadow ||
		gotDrop[0].Shadow.Offset != (Point{X: -2, Y: -3}) || gotDrop[0].Shadow.Blur != 4 || gotDrop[0].Shadow.Color != RGB(0xff0000) {
		t.Errorf("valid drop-shadow = (%+v, %v)", gotDrop, err)
	}

	// box-shadow allows inset, 4 lengths and negative spread, while rejecting negative blur and duplicate inset.
	gotBox, err := ParseBoxShadows("inset -2px 3px 0px -1px red")
	if err != nil || len(gotBox) != 1 || !gotBox[0].Inset ||
		gotBox[0].Offset != (Point{X: -2, Y: 3}) || gotBox[0].Blur != 0 || gotBox[0].Spread != -1 {
		t.Errorf("valid box-shadow = (%+v, %v)", gotBox, err)
	}
	for _, bad := range []string{
		"0 1px -2px red",
		"0 1px -2px 3px red",
		"inset inset 0 1px red",
	} {
		if got, err := ParseBoxShadows(bad); err == nil {
			t.Errorf("ParseBoxShadows(%q) = %+v, nil; want error", bad, got)
		}
	}
}

func TestCSSGradientGeometryValidation(t *testing.T) {
	for _, bad := range []string{
		"linear-gradient(to, red, blue)",
		"linear-gradient(to nowhere, red, blue)",
		"linear-gradient(to top top, red, blue)",
		"linear-gradient(to top bottom, red, blue)",
		"linear-gradient(to left right, red, blue)",
		"linear-gradient(to top left right, red, blue)",
		"linear-gradient(to top right bottom, red, blue)",
		"linear-gradient(45deg garbage, red, blue)",
		"linear-gradient(45deg to right, red, blue)",
		"linear-gradient(45deg 90deg, red, blue)",
		"linear-gradient(0 garbage, red, blue)",
		"linear-gradient(45deg garbage in oklab, red, blue)",
		"linear-gradient(to top bottom in oklch, red, blue)",
		"linear-gradient(in oklab in srgb, red, blue)",
		"radial-gradient(circle garbage, red, blue)",
		"radial-gradient(circle 50px, red, blue)",
		"radial-gradient(circle ellipse, red, blue)",
		"radial-gradient(circle circle, red, blue)",
		"radial-gradient(closest-side farthest-corner, red, blue)",
		"radial-gradient(closest-side closest-side, red, blue)",
		"radial-gradient(circle at, red, blue)",
		"radial-gradient(at, red, blue)",
		"radial-gradient(at 25% 75% circle, red, blue)",
		"radial-gradient(circle at left right, red, blue)",
		"radial-gradient(circle at top bottom, red, blue)",
		"radial-gradient(circle at center garbage, red, blue)",
		"radial-gradient(circle at 25% 75% 50%, red, blue)",
		"radial-gradient(circle at top 25%, red, blue)",
		"radial-gradient(circle at 25% left, red, blue)",
		"radial-gradient(circle at center at top, red, blue)",
		"radial-gradient(in oklab circle garbage, red, blue)",
		"radial-gradient(circle red, blue)",
		"conic-gradient(from, red, blue)",
		"conic-gradient(from garbage, red, blue)",
		"conic-gradient(from 90deg garbage, red, blue)",
		"conic-gradient(from 90deg 45deg, red, blue)",
		"conic-gradient(from 90deg from 45deg, red, blue)",
		"conic-gradient(from 90deg at, red, blue)",
		"conic-gradient(at, red, blue)",
		"conic-gradient(at center from 90deg, red, blue)",
		"conic-gradient(from 90deg at left right, red, blue)",
		"conic-gradient(from 90deg at center garbage, red, blue)",
		"conic-gradient(in oklab from 90deg garbage, red, blue)",
	} {
		if got, err := ParseGradients(bad); err == nil {
			t.Errorf("ParseGradients(%q) = %+v, nil; want error", bad, got)
		}
	}

	for _, valid := range []string{
		"linear-gradient(in oklab, red, blue)",
		"linear-gradient(in oklch, red, blue)",
		"linear-gradient(to top right, red, blue)",
		"linear-gradient(to right top, red, blue)",
		"linear-gradient(45deg, red, blue)",
		"linear-gradient(red, blue)",
		"radial-gradient(circle closest-side at 25% 75%, red, blue)",
		"radial-gradient(closest-side circle at top left, red, blue)",
		"radial-gradient(circle at left 25%, red, blue)",
		"radial-gradient(circle at 25% top, red, blue)",
		"radial-gradient(red 10%, blue)",
		"conic-gradient(from 90deg at center, red, blue)",
		"conic-gradient(at 25% 75%, red, blue)",
		"conic-gradient(red 0deg, blue 180deg)",
	} {
		if _, err := ParseGradients(valid); err != nil {
			t.Errorf("ParseGradients(%q) failed: %v", valid, err)
		}
	}
}

func TestTailwindCSSValueValidation(t *testing.T) {
	allUnknown := func(tw *tailwindTheme, classes ...string) {
		t.Helper()
		for _, c := range classes {
			if got := unknownOf(tw, c); !slices.Equal(got, []string{c}) {
				t.Errorf("%q was accepted (unknown=%q), want unknown", c, got)
			}
		}
	}
	def := defaultTailwindTheme()

	// cubic-bezier() timing functions.
	want(t, "cubic-bezier overshoot", styled(t, "ease-[cubic-bezier(0.3,1.25,0.6,1)]").Transition.Easing,
		Curve{X1: 0.3, Y1: 1.25, X2: 0.6, Y2: 1})
	want(t, "cubic-bezier spaces", styled(t, "ease-[cubic-bezier(0.4,_0,_0.2,_1)]").Transition.Easing,
		Curve{X1: 0.4, Y1: 0, X2: 0.2, Y2: 1})
	allUnknown(def,
		"ease-[cubic-bezier(0.4,0,,0.2,1)]",
		"ease-[cubic-bezier(0.4,0,0.2,1,)]",
		"ease-[cubic-bezier(0.4,oops,0,0.2,1)]",
		"ease-[cubic-bezier(0.4,oops,0.2,1)]",
		"ease-[cubic-bezier(0.4,,0.2,1)]",
		"ease-[cubic-bezier(0.4,0,0.2)]",
		"ease-[cubic-bezier(-0.1,0,0.2,1)]",
		"ease-[cubic-bezier(0.4,0,1.2,1)]",
		"ease-[cubic-bezier(0.4,NaN,0.2,1)]",
		"ease-[cubic-bezier(0.4,Inf,0.2,1)]",
	)

	// Aspect ratios: non-positive, non-finite, underflow/overflow, and invalid theme entries rejected.
	allUnknown(def,
		"aspect-0/1",
		"aspect-[0]",
		"aspect-[0/1]",
		"aspect-[0.0]",
		"aspect-[-1]",
		"aspect-[-1/2]",
		"aspect-[1/-2]",
		"aspect-[-1/-2]",
		"aspect-[1e-50]",
		"aspect-[1e38/1e-38]",
		"aspect-[NaN/1]",
		"aspect-[1/Inf]",
		"aspect-[Inf/1]",
	)
	// An invalid aspect class is reported unknown and does not overwrite an earlier valid one.
	aspectList := def.parse("aspect-video aspect-0/1")
	if !slices.Equal(aspectList.unknown, []string{"aspect-0/1"}) {
		t.Errorf("unknown = %q, want [aspect-0/1]", aspectList.unknown)
	}
	aspectEnv := twEnv()
	aspectStyle, _, _ := aspectList.resolve(&aspectEnv)
	want(t, "invalid aspect keeps prior", aspectStyle.AspectRatio, float32(16.0/9))
	customAspect, err := ParseTailwind([]byte(`{"aspect": {"zero": 0, "neg": -2}}`))
	if err != nil {
		t.Fatal(err)
	}
	allUnknown(customAspect.t, "aspect-zero", "aspect-neg")

	// Flex factors and sizes.
	allUnknown(def,
		"flex-[-1]",
		"flex-[-1_1_0px]",
		"flex-[1_-1_0px]",
		"flex-[1_1_-10px]",
		"flex-[1e40_1_0px]",
		"grow-[-1]",
		"shrink-[-1]",
		"grow-[NaN]",
		"shrink-[Inf]",
		"w-[-10px]",
		"w-[-10%]",
		"w-[Inf%]",
		"w-[NaN%]",
		"w-[1e38rem]",
		"h-[Inf%]",
		"min-w-[Inf%]",
		"max-w-[Inf%]",
		"basis-[Inf%]",
		"top-[NaN%]",
		"top-[Inf%]",
	)
	// Negative insets stay valid.
	want(t, "top-[-10px]", styled(t, "top-[-10px]").Top, Pt(-10))
	want(t, "top-[-10%]", styled(t, "top-[-10%]").Top, Pct(-10))

	// Grid tracks.
	allUnknown(def,
		"grid-cols-[-100px_1fr]",
		"grid-rows-[-1fr]",
		"grid-cols-[minmax(-10px,1fr)]",
		"grid-cols-[fit-content(-10px)]",
	)
	want(t, "auto-rows negative dropped", styled(t, "auto-rows-[-10px]").GridAutoRows, GridTracks(""))
	want(t, "grid-cols zero forms", styled(t, "grid-cols-[0_-0px_0%_-0fr]").GridTemplateColumns, GridTracks("0 -0px 0% -0fr"))

	// Filters and backdrop filters: reject negatives and non-finite, clamp unit-interval filters.
	allUnknown(def,
		"blur[4px]",
		"blur-[-4px]",
		"blur-[-1rem]",
		"blur-[1e38rem]",
		"blur-[NaNpx]",
		"blur-[Infinitypx]",
		"backdrop-blur-[-4px]",
		"backdrop-blur-[-1rem]",
		"backdrop-blur-[1e38rem]",
		"brightness-[-50%]",
		"brightness-[-1]",
		"brightness-[NaN]",
		"brightness-[Infinity]",
		"backdrop-brightness-[-50%]",
		"backdrop-brightness-[-1]",
		"contrast-[-50%]",
		"contrast-[-1]",
		"backdrop-contrast-[-50%]",
		"grayscale-[-50%]",
		"grayscale-[-1]",
		"backdrop-grayscale-[-50%]",
		"invert-[-50%]",
		"invert-[-1]",
		"backdrop-invert-[-50%]",
		"saturate-[-50%]",
		"saturate-[-1]",
		"backdrop-saturate-[-50%]",
		"sepia-[-50%]",
		"sepia-[-1]",
		"backdrop-sepia-[-50%]",
		"backdrop-opacity-[-50%]",
		"backdrop-opacity-[-0.5]",
		"backdrop-opacity-[NaN]",
		"backdrop-opacity-[Infinity]",
		"opacity-[NaN]",
		"opacity-[Infinity]",
		"drop-shadow-[inset_0_1px_2px_red]",
		"drop-shadow-[0_1px_2px_0px_red]",
		"drop-shadow-[0_1px_-2px_red]",
		"shadow-[0_1px_-2px_red]",
		"shadow-[inset_inset_0_1px_red]",
	)
	customBlur, err := ParseTailwind([]byte(`{"blur": {"bad": -4, "": -2}}`))
	if err != nil {
		t.Fatal(err)
	}
	allUnknown(customBlur.t, "blur-bad", "backdrop-blur-bad", "blur", "backdrop-blur")

	// Unit-interval clamping, fractional backdrop-opacity, backdrop-blur-none, negative hue-rotate.
	wantFilters := func(name string, got, exp []Filter) {
		t.Helper()
		if !slices.Equal(got, exp) {
			t.Errorf("%s = %+v, want %+v", name, got, exp)
		}
	}
	wantFilters("grayscale-150", styled(t, "grayscale-150").Filters, []Filter{Grayscale(1)})
	wantFilters("grayscale-[200%]", styled(t, "grayscale-[200%]").Filters, []Filter{Grayscale(1)})
	wantFilters("invert-200", styled(t, "invert-200").Filters, []Filter{Invert(1)})
	wantFilters("sepia-150", styled(t, "sepia-150").Filters, []Filter{Sepia(1)})
	wantFilters("backdrop-grayscale-150", styled(t, "backdrop-grayscale-150").BackdropFilters, []Filter{Grayscale(1)})
	wantFilters("backdrop-invert-200", styled(t, "backdrop-invert-200").BackdropFilters, []Filter{Invert(1)})
	wantFilters("backdrop-sepia-150", styled(t, "backdrop-sepia-150").BackdropFilters, []Filter{Sepia(1)})
	wantFilters("backdrop-opacity-150", styled(t, "backdrop-opacity-150").BackdropFilters, []Filter{Fade(1)})
	wantFilters("backdrop-opacity-2.5", styled(t, "backdrop-opacity-2.5").BackdropFilters, []Filter{Fade(0.025)})
	wantFilters("backdrop-blur-none", styled(t, "backdrop-blur-none").BackdropFilters, []Filter{Blur(0)})
	wantFilters("brightness-150", styled(t, "brightness-150").Filters, []Filter{Brightness(1.5)})
	wantFilters("-hue-rotate-45", styled(t, "-hue-rotate-45").Filters, []Filter{HueRotate(-45)})
	wantFilters("hue-rotate-[-45deg]", styled(t, "hue-rotate-[-45deg]").Filters, []Filter{HueRotate(-45)})
	wantFilters("-backdrop-hue-rotate-30", styled(t, "-backdrop-hue-rotate-30").BackdropFilters, []Filter{HueRotate(-30)})
	wantFilters("backdrop-hue-rotate-[-90deg]", styled(t, "backdrop-hue-rotate-[-90deg]").BackdropFilters, []Filter{HueRotate(-90)})
	// Negating hue-rotate after another filter must not corrupt the other filter.
	wantFilters("hue-rotate override after blur", styled(t, "hue-rotate-90 blur-sm -hue-rotate-45").Filters,
		[]Filter{Blur(8), HueRotate(-45)})
}

func TestLayoutDropsNegativeAndNonFiniteSizesAndFactors(t *testing.T) {
	inf := float32(math.Inf(1))
	nan := float32(math.NaN())
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{Direction: Row, AlignItems: AlignStart, Width: Pt(200), Height: Pt(100)}, Children: []Node{
			// Negative width/maxWidth and infinite minWidth/aspectRatio/flexGrow are dropped;
			// child still lays out to its natural 40x20 child content or sibling share.
			View{
				TestID: "bad-sizes",
				Style: Style{
					Width:       Pt(-10),
					Height:      Pct(-20),
					MinWidth:    Pt(Points(inf)),
					MaxWidth:    Pt(-10),
					MinHeight:   Pt(Points(nan)),
					MaxHeight:   Pct(-5),
					FlexBasis:   Pt(-50),
					FlexGrow:    -2,
					FlexShrink:  Shrink(inf),
					AspectRatio: inf,
				},
				Children: []Node{View{Style: Style{Width: Pt(40), Height: Pt(20)}}},
			},
			// Negative flexGrow on sibling does not steal space; valid grow takes remaining 160pt.
			View{
				TestID: "good-grow",
				Style:  Style{FlexGrow: 1, Height: Pt(20)},
			},
			// Negative inset still offsets as CSS allows.
			View{
				TestID: "neg-inset",
				Style:  Style{Position: Absolute, Left: Pt(-5), Top: Pt(-3), Width: Pt(10), Height: Pt(10)},
			},
		}}
	})
	h.commit()
	if got := h.find("bad-sizes").frame.Size; got != (Size{Width: 40, Height: 20}) {
		t.Errorf("bad-sizes frame = %+v, want {40 20}", got)
	}
	if got := h.find("good-grow").frame.Size; got != (Size{Width: 160, Height: 20}) {
		t.Errorf("good-grow frame = %+v, want {160 20}", got)
	}
	if got := h.find("neg-inset").frame.Origin; got != (Point{X: -5, Y: -3}) {
		t.Errorf("neg-inset origin = %+v, want {-5 -3}", got)
	}
}

func TestLayoutDropsNonFiniteMarginsAndPadding(t *testing.T) {
	inf := Points(math.Inf(1))
	nan := Points(math.NaN())
	box := func(id string, s Style) Node {
		s.Width, s.Height = Pt(40), Pt(20)
		return View{TestID: id, Style: s}
	}
	h := newHost(t, Size{Width: 200, Height: 400}, func(cx *Scope) Node {
		return View{Style: Style{Direction: Column, AlignItems: AlignStart, Width: Pt(200), Height: Pt(400)}, Children: []Node{
			// Auto is NaN, not a margin: the side is 0, and AutoMargin is the auto margin.
			box("auto-margin", Style{Margin: Edges{Top: Auto, Left: Auto}}),
			box("inf-margin", Style{Margin: Edges{Top: inf, Left: -inf, Right: nan, Bottom: inf}}),
			// Negative margins stay valid.
			box("neg-margin", Style{Margin: Edges{Top: -5, Left: -3}}),
			View{TestID: "bad-padding", Style: Style{Padding: Edges{Top: nan, Left: inf, Right: -inf, Bottom: -4}},
				Children: []Node{box("inner", Style{})}},
			View{TestID: "bad-pct-padding", Style: Style{Padding: Edges{Top: inf, Left: nan}, PaddingPercent: SideTop | SideLeft},
				Children: []Node{box("pct-inner", Style{})}},
		}}
	})
	h.commit()
	for _, c := range []struct {
		id   string
		want Bounds
	}{
		{"auto-margin", Bounds{Size: Size{Width: 40, Height: 20}}},
		{"inf-margin", Bounds{Origin: Point{Y: 20}, Size: Size{Width: 40, Height: 20}}},
		{"neg-margin", Bounds{Origin: Point{X: -3, Y: 35}, Size: Size{Width: 40, Height: 20}}},
		{"bad-padding", Bounds{Origin: Point{Y: 55}, Size: Size{Width: 40, Height: 20}}},
		{"inner", Bounds{Size: Size{Width: 40, Height: 20}}},
		{"bad-pct-padding", Bounds{Origin: Point{Y: 75}, Size: Size{Width: 40, Height: 20}}},
		{"pct-inner", Bounds{Size: Size{Width: 40, Height: 20}}},
	} {
		if got := h.find(c.id).frame; got != c.want {
			t.Errorf("%s frame = %+v, want %+v", c.id, got, c.want)
		}
	}
}

func TestInlineSpanDropsNonFinitePadding(t *testing.T) {
	inf := Points(math.Inf(1))
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{AlignItems: AlignStart}, Children: []Node{
			Text{TestID: "plain", Spans: []Span{{Content: "ab"}}},
			Text{TestID: "padded", Spans: []Span{{Content: "ab", Style: Style{Padding: Edges{Left: inf, Right: Auto}}}}},
		}}
	})
	h.commit()
	if got, want := h.find("padded").frame.Size, h.find("plain").frame.Size; got != want {
		t.Errorf("padded span frame = %+v, want %+v", got, want)
	}
}

func TestFollowerDropsNonFiniteMargins(t *testing.T) {
	var r *Ref
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		r = new(Ref)
		return View{Style: Style{Direction: Row, Height: Pt(40)}, Children: []Node{
			View{Ref: r, Style: Style{Width: Pt(60), Height: Pt(40)}},
			View{TestID: "row", Follow: func() *Ref { return r },
				Style: Style{Position: Absolute, Bottom: Pt(0), Height: Pt(4), Margin: Edges{Left: Auto, Right: Points(math.Inf(1))}}},
		}}
	})
	h.commit()
	if got, want := h.find("row").frame, (Bounds{Origin: Point{Y: 36}, Size: Size{Width: 60, Height: 4}}); got != want {
		t.Errorf("follower frame = %+v, want %+v", got, want)
	}
}
