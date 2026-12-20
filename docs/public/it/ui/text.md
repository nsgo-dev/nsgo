---
title: Text
description: Paragrafi, segmenti, link, font e documenti.
group: Componenti
order: 42
---

`core.Text` disegna una riga o un paragrafo di testo; `core.Format` formatta segnali e getter in `ContentFunc`, e i colori semantici seguono il tema.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` accetta anche `MaxLines`, `EllipsizeMode` e `Spans`:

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

## Segmenti e link

`Spans` mescola stili in un paragrafo. Un segmento con `OnPress` è un link.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Font

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registra i tuoi font con `nsgo.Fonts` ([Testo](../text.md#font)).

## Documenti

`textview.TextView` mostra Markdown o HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Vedi [Testo](../text.md) per selezione, ricerca, streaming e altro.
