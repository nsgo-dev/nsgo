---
title: Apparences et thèmes
description: Prendre les couleurs du thème, et donner variantes et tailles à un composant.
group: Écrire des composants
order: 102
---

Un composant stylé enveloppe un composant sans style, dans son propre package comme `chipsui`, et ne fait que choisir des styles.

## Couleurs du thème

Placez les couleurs sémantiques du thème (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, composées avec `ui.Alpha` ou `ui.Mix`) directement sur `core.Style` pour que les vues suivent les changements de thème et d'apparence ; utilisez `cx.ResolveColor`, `ui.ColorsOf(cx)` ou `ui.FinOf(cx)` uniquement pour un `StyleFunc` piloté par des signaux, des finitions ou `Canvas.Draw`. Ne codez jamais une couleur en dur : elle casse en mode sombre.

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

## Rôles à vous

Une couleur absente de la palette va dans `Palette.Colors` sous votre propre nom, dans les deux apparences. Les applications peuvent la remplacer :

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Référencez-la sémantiquement avec `core.ThemeColor("chip")`, ou lisez-la directement avec `cx.Palette().Color("chip")`, qui dit si le thème l'a, pour vous rabattre sinon sur un rôle.

## Variantes

Plusieurs apparences prennent `Variant`, un type propre au composant dont la valeur zéro est celle par défaut, jamais des booléens ni un type de couleur partagé :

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

## Tailles

La plupart des composants n'ont besoin que d'une taille. Celui qui en veut plus prend `Size`, un `ui.Size` par défaut, petit ou grand, comme `ui.Button` ; `Size.Height()` donne sa hauteur. Une forme comme un avatar prend `Size` en points.
