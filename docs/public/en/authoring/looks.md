---
title: Looks and themes
description: Take colors from the theme, and give a component variants and sizes.
group: Writing components
order: 102
---

A styled component wraps an unstyled one, in its own package such as `chipsui`, and only chooses styles.

## Colors from the theme

Place semantic theme colors (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, composed with `ui.Alpha` or `ui.Mix`) directly on `core.Style` so views follow theme and appearance changes; use `cx.ResolveColor`, `ui.ColorsOf(cx)` or `ui.FinOf(cx)` only for signal-driven `StyleFunc`, finishes or `Canvas.Draw`. Never hard-code a color: it breaks in dark mode.

```go
// Toggle is chips.Toggle in the theme's colors.
type Toggle struct {
	On       func() bool
	OnChange func(bool)
	Label    string
}

func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	return chips.Toggle{On: t.On, OnChange: t.OnChange, Label: t.Label,
		Class: "flex-row items-center gap-2 rounded-full px-3 py-1",
		StyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: core.ColorAccent}
			}
			return core.Style{Background: ui.ColorInset}
		},
		DotClass: "size-2 rounded-full",
		DotStyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: core.ColorAccentText}
			}
			return core.Style{Background: ui.ColorFaint}
		},
		Children: []core.Node{core.Text{Content: t.Label, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium}}},
	}
}
```

## Roles of your own

A color the palette lacks goes in `Palette.Colors` under your own name, in both appearances. Apps can override it:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Reference it semantically with `core.ThemeColor("chip")`, or read it directly with `cx.Palette().Color("chip")`, which says whether the theme has it so you can fall back to a role.

## Variants

Several looks take `Variant`, a type of the component's own whose zero value is the default, never booleans or a shared color type:

```go
// ToggleVariant is a toggle's look.
type ToggleVariant uint8

const (
	// ToggleSolid fills the pill with the accent when on.
	ToggleSolid ToggleVariant = iota
	// ToggleOutline draws its edge in the accent instead.
	ToggleOutline
)
```

## Sizes

Most components need one size. One that needs more takes `Size`, a `ui.Size` of default, small or large, matching `ui.Button`; `Size.Height()` gives its height. A shape such as an avatar takes `Size` in points.
