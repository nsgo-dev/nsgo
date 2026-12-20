---
title: Texto
description: Párrafos, spans, enlaces, fuentes y documentos.
group: Componentes
order: 42
---

`core.Text` dibuja una línea o un párrafo de texto; `core.Format` formatea señales y getters en `ContentFunc`, y los colores semánticos siguen al tema.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` también acepta `MaxLines`, `EllipsizeMode` y `Spans`:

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

## Spans y enlaces

`Spans` mezcla estilos en un párrafo. Un span con `OnPress` es un enlace.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Fuentes

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registra tus fuentes con `nsgo.Fonts` ([Texto](../text.md#fuentes)).

## Documentos

`textview.TextView` muestra Markdown o HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Consulta [Texto](../text.md) para selección, búsqueda, streaming y más.
