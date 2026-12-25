---
title: Aparências e temas
description: Pegue cores do tema e dê variantes e tamanhos a um componente.
group: Escrevendo componentes
order: 102
---

Um componente estilizado envolve um sem estilo, em seu próprio pacote como `chipsui`, e só escolhe estilos.

## Cores do tema

Coloque cores semânticas de tema (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, compostas com `ui.Alpha` ou `ui.Mix`) diretamente em `core.Style` para que as views acompanhem mudanças de tema e aparência; use `cx.ResolveColor`, `ui.ColorsOf(cx)` ou `ui.FinOf(cx)` apenas para `StyleFunc` guiados por sinais, acabamentos ou `Canvas.Draw`. Nunca fixe uma cor no código: ela quebra no modo escuro.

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

## Papéis próprios

Uma cor que falta na paleta vai em `Palette.Colors` com um nome seu, nas duas aparências. Os apps podem substituí-la:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Referencie-a semanticamente com `core.ThemeColor("chip")`, ou leia-a diretamente com `cx.Palette().Color("chip")`, que diz se o tema a tem, para recorrer a um papel se não tiver.

## Variantes

Várias aparências recebem `Variant`, um tipo próprio do componente cujo valor zero é o padrão, nunca booleanos nem um tipo de cor compartilhado:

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

## Tamanhos

A maioria dos componentes precisa de um tamanho. Um que precisa de mais recebe `Size`, um `ui.Size` padrão, pequeno ou grande, como o `ui.Button`; `Size.Height()` dá sua altura. Uma forma como um avatar recebe `Size` em pontos.
