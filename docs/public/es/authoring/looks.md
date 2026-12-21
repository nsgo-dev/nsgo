---
title: Aspectos y temas
description: Toma los colores del tema y da variantes y tamaños a un componente.
group: Escribir componentes
order: 102
---

Un componente con estilo envuelve uno sin estilo, en su propio paquete como `chipsui`, y solo elige estilos.

## Colores del tema

Coloca colores semánticos del tema (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, compuestos con `ui.Alpha` o `ui.Mix`) directamente en `core.Style` para que las vistas sigan los cambios de tema y apariencia; usa `cx.ResolveColor`, `ui.ColorsOf(cx)` o `ui.FinOf(cx)` solo para `StyleFunc` guiados por señales, acabados o `Canvas.Draw`. Nunca fijes un color en el código: falla en modo oscuro.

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

## Roles propios

Un color que falta en la paleta va en `Palette.Colors` con un nombre propio, en ambas apariencias. Las apps pueden sustituirlo:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Referéncialo de forma semántica con `core.ThemeColor("chip")`, o léelo directamente con `cx.Palette().Color("chip")`, que dice si el tema lo tiene, para recurrir a un rol si no.

## Variantes

Varios aspectos toman `Variant`, un tipo propio del componente cuyo valor cero es el predeterminado, nunca booleanos ni un tipo de color compartido:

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

## Tamaños

La mayoría de componentes necesitan un solo tamaño. Uno que necesita más toma `Size`, un `ui.Size` predeterminado, pequeño o grande, como `ui.Button`; `Size.Height()` da su altura. Una forma como un avatar toma `Size` en puntos.
