package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAccentColorFollowsTheSystem(t *testing.T) {
	var got core.Color
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			got = cx.Env().AccentColor()
		})
		return core.View{}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSLinux}))
	if got != 0 {
		t.Fatalf("initial AccentColor() = %08x, want 0", got)
	}
	orange := core.RGB(0xed5b00)
	app.SetAccentColor(orange)
	if got != orange {
		t.Fatalf("AccentColor() = %08x, want %08x", got, orange)
	}
	app.SetAccentColor(0)
	if got != 0 {
		t.Fatalf("AccentColor() after clearing = %08x, want 0", got)
	}
}

// DefaultTheme adopts the system accent color and updates reactively in place
// without rebuilding the app; clearing it falls back to the built-in blue.
func TestDefaultThemeAdoptsSystemAccentInPlace(t *testing.T) {
	renders := 0
	var lastPalette core.Palette
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		renders++
		return core.View{TestID: "box", StyleFunc: func() core.Style {
			lastPalette = cx.Palette()
			return core.Style{Background: lastPalette.Accent}
		}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSLinux}))

	def := core.DefaultTheme()
	bg := func() core.Color { return app.FindMounted("id:box").Style.Background }
	if got := bg(); got != def.Light.Accent {
		t.Fatalf("default background = %08x, want default blue %08x", got, def.Light.Accent)
	}

	orange := core.RGB(0xed5b00)
	app.SetAccentColor(orange)
	if got := bg(); got != orange {
		t.Fatalf("light background = %08x, want %08x", got, orange)
	}
	if want := core.RGB(0x000000).Faded(0.12).Over(orange); lastPalette.AccentHover != want {
		t.Fatalf("light AccentHover = %08x, want %08x", lastPalette.AccentHover, want)
	}
	if want := core.RGB(0x000000).Faded(0.25).Over(orange); lastPalette.AccentPressed != want {
		t.Fatalf("light AccentPressed = %08x, want %08x", lastPalette.AccentPressed, want)
	}
	if lastPalette.AccentText != core.RGB(0xffffff) {
		t.Fatalf("light AccentText on orange = %08x, want white", lastPalette.AccentText)
	}
	if lastPalette.Selection != orange.Faded(0.22) {
		t.Fatalf("light Selection = %08x, want %08x", lastPalette.Selection, orange.Faded(0.22))
	}
	if lastPalette.Focus != orange.Faded(0.55) {
		t.Fatalf("light Focus = %08x, want %08x", lastPalette.Focus, orange.Faded(0.55))
	}
	if fill, ok := lastPalette.Color("accentFill"); !ok || fill != orange {
		t.Fatalf("light accentFill = %08x (%v), want %08x", fill, ok, orange)
	}
	if lastPalette.Background != def.Light.Background || lastPalette.Text != def.Light.Text || lastPalette.Danger != def.Light.Danger {
		t.Fatalf("neutral or semantic roles changed: %+v", lastPalette)
	}

	// Switch to dark mode with the same accent: hover lightens, pressed darkens, alphas match dark defaults.
	app.SetEnvironment(driver.Environment{OS: driver.OSLinux, Dark: true, AccentColor: orange})
	if got := bg(); got != orange {
		t.Fatalf("dark background = %08x, want %08x", got, orange)
	}
	if want := core.RGB(0xffffff).Faded(0.12).Over(orange); lastPalette.AccentHover != want {
		t.Fatalf("dark AccentHover = %08x, want %08x", lastPalette.AccentHover, want)
	}
	if want := core.RGB(0x000000).Faded(0.12).Over(orange); lastPalette.AccentPressed != want {
		t.Fatalf("dark AccentPressed = %08x, want %08x", lastPalette.AccentPressed, want)
	}
	if lastPalette.Selection != orange.Faded(0.24) {
		t.Fatalf("dark Selection = %08x, want %08x", lastPalette.Selection, orange.Faded(0.24))
	}
	if lastPalette.Focus != orange.Faded(0.8) {
		t.Fatalf("dark Focus = %08x, want %08x", lastPalette.Focus, orange.Faded(0.8))
	}
	if fill, ok := lastPalette.Color("accentFill"); !ok || fill != orange {
		t.Fatalf("dark accentFill = %08x (%v), want %08x", fill, ok, orange)
	}

	// Bright yellow accent picks dark foreground text for readability.
	yellow := core.RGB(0xffd60a)
	app.SetEnvironment(driver.Environment{OS: driver.OSLinux, Dark: true, AccentColor: yellow})
	if lastPalette.AccentText != core.RGB(0x1f1f1f) {
		t.Fatalf("AccentText on bright yellow = %08x, want dark ink %08x", lastPalette.AccentText, core.RGB(0x1f1f1f))
	}

	// Clearing the system accent returns to the built-in dark blue.
	app.SetEnvironment(driver.Environment{OS: driver.OSLinux, Dark: true, AccentColor: 0})
	if got := bg(); got != def.Dark.Accent {
		t.Fatalf("cleared dark background = %08x, want default dark blue %08x", got, def.Dark.Accent)
	}
	if renders != 1 {
		t.Fatalf("app built %d times, want 1 (restyle in place)", renders)
	}
}

// Passing DefaultTheme's built-in blues through system-accent derivation
// matches DefaultTheme's hand-tuned light and dark accent roles (within 1 LSB
// from 8-bit alpha quantization on blended hover/pressed states).
func TestSystemAccentMatchesDefaultBlueRoles(t *testing.T) {
	def := core.DefaultTheme()
	var lightP, darkP core.Palette
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{StyleFunc: func() core.Style {
			if cx.Dark() {
				darkP = cx.Palette()
			} else {
				lightP = cx.Palette()
			}
			return core.Style{}
		}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSMacOS, AccentColor: def.Light.Accent}))

	near := func(a, b core.Color) bool {
		for shift := uint(0); shift < 32; shift += 8 {
			da := int(a>>shift&0xff) - int(b>>shift&0xff)
			if da < -1 || da > 1 {
				return false
			}
		}
		return true
	}
	if lightP.Accent != def.Light.Accent || !near(lightP.AccentHover, def.Light.AccentHover) ||
		!near(lightP.AccentPressed, def.Light.AccentPressed) || lightP.AccentText != def.Light.AccentText ||
		lightP.Selection != def.Light.Selection || lightP.Focus != def.Light.Focus {
		t.Fatalf("derived light blue = %+v, want %+v", lightP, def.Light)
	}
	app.SetEnvironment(driver.Environment{OS: driver.OSMacOS, Dark: true, AccentColor: def.Dark.Accent})
	if darkP.Accent != def.Dark.Accent || !near(darkP.AccentHover, def.Dark.AccentHover) ||
		!near(darkP.AccentPressed, def.Dark.AccentPressed) || darkP.AccentText != def.Dark.AccentText ||
		darkP.Selection != def.Dark.Selection || darkP.Focus != def.Dark.Focus {
		t.Fatalf("derived dark blue = %+v, want %+v", darkP, def.Dark)
	}
}

// An app that sets an explicit theme keeps its theme's accent untouched even
// when the system reports a different accent color, and resets to following
// the system accent if it later clears its theme with SetTheme(nil).
func TestExplicitThemePreservesAccent(t *testing.T) {
	custom := core.DefaultTheme()
	custom.Light.Accent = core.RGB(0x9141ac)
	var root *core.Scope
	var accent core.Color
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		cx.SetTheme(custom)
		return core.View{TestID: "box", StyleFunc: func() core.Style {
			accent = cx.Palette().Accent
			return core.Style{Background: accent}
		}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSLinux, AccentColor: core.RGB(0xed5b00)}))

	if accent != custom.Light.Accent {
		t.Fatalf("explicit theme accent = %08x, want %08x", accent, custom.Light.Accent)
	}
	app.SetAccentColor(core.RGB(0x3a944a))
	if accent != custom.Light.Accent {
		t.Fatalf("explicit theme accent after system change = %08x, want %08x", accent, custom.Light.Accent)
	}
	// Clearing the explicit theme returns to DefaultTheme following the system accent.
	root.Post(func() { root.SetTheme(nil) })
	app.Settle()
	if accent != core.RGB(0x3a944a) {
		t.Fatalf("accent after SetTheme(nil) = %08x, want system accent %08x", accent, core.RGB(0x3a944a))
	}
}

// Tailwind classes and Input theme selection follow the system accent reactively.
func TestTailwindAndInputFollowSystemAccent(t *testing.T) {
	orange := core.RGB(0xed5b00)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "tw", Class: "bg-accent"},
			core.Input{TestID: "in", Value: func() string { return "hello" }},
		}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSLinux, AccentColor: orange}))

	if got := app.FindMounted("id:tw").Style.Background; got != orange {
		t.Fatalf("bg-accent = %08x, want %08x", got, orange)
	}
	if in := app.FindMounted("id:in").Input; in.AccentColor != orange || in.SelectionColor != orange.Faded(0.22) || in.CaretColor != orange {
		t.Fatalf("input colors = (accent=%08x sel=%08x caret=%08x), want (%08x, %08x, %08x)",
			in.AccentColor, in.SelectionColor, in.CaretColor, orange, orange.Faded(0.22), orange)
	}
	green := core.RGB(0x3a944a)
	app.SetAccentColor(green)
	if got := app.FindMounted("id:tw").Style.Background; got != green {
		t.Fatalf("bg-accent after change = %08x, want %08x", got, green)
	}
	if in := app.FindMounted("id:in").Input; in.AccentColor != green || in.SelectionColor != green.Faded(0.22) || in.CaretColor != green {
		t.Fatalf("input colors after change = (accent=%08x sel=%08x caret=%08x), want (%08x, %08x, %08x)",
			in.AccentColor, in.SelectionColor, in.CaretColor, green, green.Faded(0.22), green)
	}
}
