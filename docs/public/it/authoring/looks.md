---
title: Aspetti e temi
description: Prendi i colori dal tema e dai varianti e dimensioni a un componente.
group: Scrivere componenti
order: 102
---

Un componente stilizzato ne avvolge uno senza stile, in un package proprio come `chipsui`, e sceglie solo gli stili.

## Colori dal tema

Imposta i colori semantici del tema (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, composti con `ui.Alpha` o `ui.Mix`) direttamente su `core.Style` così le viste seguono i cambi di tema e aspetto; usa `cx.ResolveColor`, `ui.ColorsOf(cx)` o `ui.FinOf(cx)` solo per `StyleFunc` guidati da segnali, finiture o `Canvas.Draw`. Non fissare mai un colore nel codice: si rompe in modalità scura.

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

## Ruoli tuoi

Un colore che manca nella palette va in `Palette.Colors` con un tuo nome, in entrambi gli aspetti. Le app possono sostituirlo:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Riferiscilo semanticamente con `core.ThemeColor("chip")`, oppure leggilo direttamente con `cx.Palette().Color("chip")`, che dice se il tema lo ha, così puoi ripiegare su un ruolo.

## Varianti

Più aspetti si scelgono con `Variant`, un tipo proprio del componente il cui valore zero è quello predefinito, mai booleani né un tipo di colore condiviso:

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

## Dimensioni

La maggior parte dei componenti ha bisogno di una sola dimensione. Uno che ne vuole di più accetta `Size`, un `ui.Size` predefinito, piccolo o grande, come `ui.Button`; `Size.Height()` dà la sua altezza. Una forma come un avatar accetta `Size` in punti.
