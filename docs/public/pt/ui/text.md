---
title: Text
description: Parágrafos, trechos, links, fontes e documentos.
group: Componentes
order: 42
---

`core.Text` desenha uma linha ou parágrafo de texto; `core.Format` formata sinais e getters em `ContentFunc`, e as cores semânticas seguem o tema.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` também aceita `MaxLines`, `EllipsizeMode` e `Spans`:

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

## Trechos e links

`Spans` mistura estilos em um parágrafo. Um trecho com `OnPress` é um link.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Fontes

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registre suas próprias fontes com `nsgo.Fonts` ([Texto](../text.md#fontes)).

## Documentos

`textview.TextView` mostra Markdown ou HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Veja [Texto](../text.md) para seleção, busca, streaming e mais.
