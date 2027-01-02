package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func testContrastColorsDesert() core.ContrastColors {
	return core.ContrastColors{
		Window:        core.RGB(0xfffaef),
		WindowText:    core.RGB(0x3d3d3d),
		Highlight:     core.RGB(0x903909),
		HighlightText: core.RGB(0xfff5e3),
		ButtonFace:    core.RGB(0xfffaef),
		ButtonText:    core.RGB(0x202020),
		DisabledText:  core.RGB(0x676767),
		Link:          core.RGB(0x1c5e75),
	}
}

func testContrastColorsAquatic() core.ContrastColors {
	return core.ContrastColors{
		Window:        core.RGB(0x202020),
		WindowText:    core.RGB(0xffffff),
		Highlight:     core.RGB(0x8ee3f0),
		HighlightText: core.RGB(0x262626),
		ButtonFace:    core.RGB(0x202020),
		ButtonText:    core.RGB(0xffffff),
		DisabledText:  core.RGB(0xa6a6a6),
		Link:          core.RGB(0x75e9fc),
	}
}

func TestContrastColorsFollowTheSystem(t *testing.T) {
	type read struct {
		colors core.ContrastColors
		ok     bool
	}
	var got read
	runs := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			runs++
			got.colors, got.ok = cx.Env().ContrastColors()
		})
		return core.View{}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSWindows}))

	if got.ok || got.colors != (core.ContrastColors{}) {
		t.Fatalf("without contrast theme, ContrastColors() = %+v, %v; want zero, false", got.colors, got.ok)
	}
	if runs != 1 {
		t.Fatalf("initial effect ran %d times, want 1", runs)
	}

	desert := testContrastColorsDesert()
	copied := desert
	app.SetContrastColors(&copied)
	// Mutating the caller's struct must not affect Env.
	copied.Window = core.RGB(0x123456)
	if !got.ok || got.colors != desert {
		t.Fatalf("ContrastColors() = %+v, %v; want desert %+v, true", got.colors, got.ok, desert)
	}
	if runs != 2 {
		t.Fatalf("effect ran %d times after enabling contrast theme, want 2", runs)
	}

	// Setting an equal value again must not re-run reactive readers.
	same := desert
	app.SetContrastColors(&same)
	if runs != 2 {
		t.Fatalf("effect ran %d times after setting identical contrast colors, want 2", runs)
	}

	// Switching to another contrast theme updates live.
	aquatic := testContrastColorsAquatic()
	app.SetContrastColors(&aquatic)
	if !got.ok || got.colors != aquatic {
		t.Fatalf("ContrastColors() = %+v, %v; want aquatic %+v, true", got.colors, got.ok, aquatic)
	}
	if runs != 3 {
		t.Fatalf("effect ran %d times after switching contrast theme, want 3", runs)
	}

	// Turning contrast themes off clears them.
	app.SetContrastColors(nil)
	if got.ok || got.colors != (core.ContrastColors{}) {
		t.Fatalf("after clearing, ContrastColors() = %+v, %v; want zero, false", got.colors, got.ok)
	}
	if runs != 4 {
		t.Fatalf("effect ran %d times after clearing contrast colors, want 4", runs)
	}
}

func TestContrastColorsInitialEnvironment(t *testing.T) {
	desert := testContrastColorsDesert()
	var got core.ContrastColors
	var ok bool
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		got, ok = cx.Env().ContrastColors()
		return core.View{}
	}, nsgotest.Environment(driver.Environment{
		OS:               driver.OSWindows,
		IncreaseContrast: true,
		ContrastColors:   &desert,
	}))
	if !ok || got != desert {
		t.Fatalf("initial ContrastColors() = %+v, %v; want %+v, true", got, ok, desert)
	}
}

// TestContrastColorsBuildAppPalette verifies the accessibility guide pattern:
// building a theme palette from Env.ContrastColors and restyling in place as
// the user switches contrast themes or turns them off.
func TestContrastColorsBuildAppPalette(t *testing.T) {
	contrastPalette := func(base core.Palette, c core.ContrastColors) core.Palette {
		p := base
		p.Background = c.Window
		p.Surface = c.ButtonFace
		p.SurfaceHover = c.Highlight
		p.SurfacePressed = c.Highlight
		p.Border = c.ButtonText
		p.Text = c.WindowText
		p.TextMuted = c.DisabledText
		p.Accent = c.Highlight
		p.AccentHover = c.Highlight
		p.AccentPressed = c.Highlight
		p.AccentText = c.HighlightText
		p.Selection = c.Highlight
		p.Focus = c.Link
		p.Scrollbar = c.ButtonText
		p.SetColor("link", c.Link)
		return p
	}

	renders := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		renders++
		base := core.DefaultTheme()
		cx.Effect(func() {
			if c, ok := cx.Env().ContrastColors(); ok {
				theme := base.Clone()
				theme.Light = contrastPalette(theme.Light, c)
				theme.Dark = contrastPalette(theme.Dark, c)
				cx.SetTheme(theme)
				return
			}
			cx.SetTheme(base)
		})
		return core.View{
			TestID: "page",
			Style: core.Style{
				Background:  core.ColorBackground,
				BorderColor: core.ColorBorder,
				Color:       core.ColorText,
			},
			Children: []core.Node{
				core.View{
					TestID: "link",
					Style:  core.Style{Background: core.ThemeColor("link")},
				},
			},
		}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSWindows}))

	pageBG := func() core.Color { return app.FindMounted("id:page").Style.Background }
	linkColor := func() core.Color { return app.FindMounted("id:link").Style.Background }

	if got, want := pageBG(), core.DefaultTheme().Light.Background; got != want {
		t.Fatalf("page background = %08x, want default %08x", got, want)
	}

	desert := testContrastColorsDesert()
	app.SetContrastColors(&desert)
	if got := pageBG(); got != desert.Window {
		t.Fatalf("page background = %08x, want desert Window %08x", got, desert.Window)
	}
	if got := linkColor(); got != desert.Link {
		t.Fatalf("link color = %08x, want desert Link %08x", got, desert.Link)
	}

	aquatic := testContrastColorsAquatic()
	app.SetContrastColors(&aquatic)
	if got := pageBG(); got != aquatic.Window {
		t.Fatalf("page background = %08x, want aquatic Window %08x", got, aquatic.Window)
	}
	if got := linkColor(); got != aquatic.Link {
		t.Fatalf("link color = %08x, want aquatic Link %08x", got, aquatic.Link)
	}

	app.SetContrastColors(nil)
	if got, want := pageBG(), core.DefaultTheme().Light.Background; got != want {
		t.Fatalf("page background after turning contrast off = %08x, want default %08x", got, want)
	}
	if renders != 1 {
		t.Fatalf("app built %d times; contrast theme changes should restyle in place", renders)
	}
}
