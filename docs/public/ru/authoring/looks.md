---
title: Оформление и темы
description: Берите цвета из темы и давайте компоненту варианты и размеры.
group: Написание компонентов
order: 102
---

Стилизованный компонент оборачивает компонент без стиля, в своём пакете вроде `chipsui`, и только выбирает стили.

## Цвета из темы

Указывайте семантические цвета темы (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, скомбинированные через `ui.Alpha` или `ui.Mix`) прямо в `core.Style`, чтобы представления следовали за сменой темы и вида; используйте `cx.ResolveColor`, `ui.ColorsOf(cx)` или `ui.FinOf(cx)` только для `StyleFunc` от сигналов, отделок или `Canvas.Draw`. Никогда не задавайте цвет жёстко: он ломается в тёмном режиме.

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

## Свои роли

Цвет, которого нет в палитре, кладите в `Palette.Colors` под своим именем, для обоих видов. Приложения могут его переопределить:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Ссылайтесь на него семантически через `core.ThemeColor("chip")` или читайте напрямую через `cx.Palette().Color("chip")`, который сообщает, есть ли он в теме, чтобы иначе взять роль по умолчанию.

## Варианты

Разные оформления принимают `Variant` — собственный тип компонента, нулевое значение которого — вариант по умолчанию, но никогда не булевы поля и не общий тип цвета:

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

## Размеры

Большинству компонентов хватает одного размера. Тот, кому нужно больше, принимает `Size` — `ui.Size` со значениями по умолчанию, маленький или большой, как у `ui.Button`; `Size.Height()` даёт его высоту. Фигура вроде аватара принимает `Size` в точках.
