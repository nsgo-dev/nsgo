package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// testDynamicColors is a scheme whose every role differs, by appearance too.
func testDynamicColors() core.DynamicColors {
	scheme := func(base uint32) core.ColorScheme {
		next := base
		c := func() core.Color { next += 0x010203; return core.RGB(next) }
		return core.ColorScheme{
			Primary: c(), OnPrimary: c(), PrimaryContainer: c(), OnPrimaryContainer: c(),
			Secondary: c(), OnSecondary: c(), SecondaryContainer: c(), OnSecondaryContainer: c(),
			Tertiary: c(), OnTertiary: c(), TertiaryContainer: c(), OnTertiaryContainer: c(),
			Surface: c(), OnSurface: c(), SurfaceVariant: c(), OnSurfaceVariant: c(),
			SurfaceDim: c(), SurfaceBright: c(),
			SurfaceContainerLowest: c(), SurfaceContainerLow: c(), SurfaceContainer: c(),
			SurfaceContainerHigh: c(), SurfaceContainerHighest: c(),
			Outline: c(), OutlineVariant: c(),
		}
	}
	return core.DynamicColors{Light: scheme(0x406080), Dark: scheme(0x204060)}
}

func TestDynamicColorsFollowTheSystem(t *testing.T) {
	type read struct {
		colors core.DynamicColors
		ok     bool
	}
	var got read
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			got.colors, got.ok = cx.Env().DynamicColors()
		})
		return core.View{}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSAndroid}))
	if got.ok {
		t.Fatalf("a device without dynamic colors reported %+v", got.colors)
	}
	colors := testDynamicColors()
	app.SetDynamicColors(&colors)
	if !got.ok || got.colors != colors {
		t.Fatalf("DynamicColors() = %+v, %v; want the system's", got.colors, got.ok)
	}
	app.SetDynamicColors(nil)
	if got.ok {
		t.Fatal("dynamic colors stayed after the system dropped them")
	}
}

// A dynamic theme restyles in place as the wallpaper changes, in both appearances, and keeps its own colors where the device has none.
func TestDynamicThemeRestylesInPlace(t *testing.T) {
	renders := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		renders++
		theme := core.DefaultTheme()
		theme.Dynamic = true
		cx.SetTheme(theme)
		return core.View{TestID: "page", StyleFunc: func() core.Style {
			return core.Style{Background: cx.Palette().Accent}
		}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSAndroid}))
	background := func() core.Color { return app.FindMounted("id:page").Style.Background }
	if got, want := background(), core.DefaultTheme().Light.Accent; got != want {
		t.Fatalf("background %08x without dynamic colors, want the theme's accent %08x", got, want)
	}
	colors := testDynamicColors()
	app.SetDynamicColors(&colors)
	if got := background(); got != colors.Light.Primary {
		t.Fatalf("background %08x, want the light primary %08x", got, colors.Light.Primary)
	}
	app.SetEnvironment(driver.Environment{OS: driver.OSAndroid, Dark: true, DynamicColors: &colors})
	if got := background(); got != colors.Dark.Primary {
		t.Fatalf("background %08x in dark, want the dark primary %08x", got, colors.Dark.Primary)
	}
	other := testDynamicColors()
	other.Dark.Primary = core.RGB(0xabcdef)
	app.SetDynamicColors(&other)
	if got := background(); got != other.Dark.Primary {
		t.Fatalf("background %08x after a new wallpaper, want %08x", got, other.Dark.Primary)
	}
	app.SetDynamicColors(nil)
	if got, want := background(), core.DefaultTheme().Dark.Accent; got != want {
		t.Fatalf("background %08x without dynamic colors again, want the theme's accent %08x", got, want)
	}
	if renders != 1 {
		t.Fatalf("the app built %d times; a new scheme should restyle it in place", renders)
	}
}

// A theme that does not ask for dynamic colors keeps its own.
func TestThemeIgnoresDynamicColorsUnlessAsked(t *testing.T) {
	colors := testDynamicColors()
	var accent core.Color
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(core.DefaultTheme())
		accent = cx.Palette().Accent
		return core.View{}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSAndroid, DynamicColors: &colors}))
	if want := core.DefaultTheme().Light.Accent; accent != want {
		t.Fatalf("accent %08x, want the theme's own %08x", accent, want)
	}
}

func TestDynamicThemeMapsTheRoles(t *testing.T) {
	colors := testDynamicColors()
	base := core.DefaultTheme()
	base.Radius = 20
	base.Dynamic = true
	var theme *core.Theme
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(base)
		theme = cx.Theme()
		return core.View{}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSAndroid, DynamicColors: &colors}))
	if theme == base || theme.Radius != 20 {
		t.Fatalf("theme %p radius %v, want a copy of %p with its radius", theme, theme.Radius, base)
	}
	for _, c := range []struct {
		p      core.Palette
		s      core.ColorScheme
		danger core.Color
	}{{theme.Light, colors.Light, base.Light.Danger}, {theme.Dark, colors.Dark, base.Dark.Danger}} {
		if c.p.Accent != c.s.Primary || c.p.AccentText != c.s.OnPrimary || c.p.Background != c.s.Surface ||
			c.p.Text != c.s.OnSurface || c.p.TextMuted != c.s.OnSurfaceVariant || c.p.Border != c.s.OutlineVariant {
			t.Fatalf("palette %+v does not take the scheme %+v", c.p, c.s)
		}
		if c.p.Danger != c.danger {
			t.Fatalf("danger %08x, want the base theme's %08x", c.p.Danger, c.danger)
		}
		for name, want := range map[string]core.Color{
			"tabBarIndicator": c.s.SecondaryContainer, "switchThumbOff": c.s.Outline,
			"primary": c.s.Primary, "accentFill": c.s.Primary,
		} {
			if got, _ := c.p.Color(name); got != want {
				t.Fatalf("%s = %08x, want %08x", name, got, want)
			}
		}
	}
	if base.Light.Accent != core.DefaultTheme().Light.Accent {
		t.Fatal("the dynamic colors changed the theme the app set")
	}
}
