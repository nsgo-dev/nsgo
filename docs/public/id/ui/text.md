---
title: Text
description: Paragraf, span, tautan, font, dan dokumen.
group: Komponen
order: 42
---

`core.Text` menggambar satu baris atau paragraf teks; `core.Format` memformat signal dan getter ke `ContentFunc`, dan warna semantik mengikuti tema.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` juga menerima `MaxLines`, `EllipsizeMode`, dan `Spans`:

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

## Span dan tautan

`Spans` mencampur gaya dalam satu paragraf. Span dengan `OnPress` adalah tautan.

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

Daftarkan font Anda sendiri dengan `nsgo.Fonts` ([Teks](../text.md#font)).

## Dokumen

`textview.TextView` menampilkan Markdown atau HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Lihat [Teks](../text.md) untuk seleksi, pencarian, streaming, dan lainnya.
