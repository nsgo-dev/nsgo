---
title: Text
description: Абзацы, фрагменты, ссылки, шрифты и документы.
group: Компоненты
order: 42
---

`core.Text` отображает строку или абзац текста; `core.Format` форматирует сигналы и геттеры для `ContentFunc`, а семантические цвета следуют за темой.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` также принимает `MaxLines`, `EllipsizeMode` и `Spans`:

```go
core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
},
	MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: core.Style{FontSize: 15}}
```

## Фрагменты и ссылки

`Spans` смешивает стили в одном абзаце. Фрагмент с `OnPress` — ссылка.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Шрифты

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Регистрируйте свои шрифты через `nsgo.Fonts` ([Текст](../text.md#шрифты)).

## Документы

`textview.TextView` показывает Markdown или HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Выделение, поиск, потоковый вывод и прочее — в разделе [Текст](../text.md).
