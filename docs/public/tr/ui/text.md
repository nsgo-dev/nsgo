---
title: Text
description: Paragraflar, parçalar, bağlantılar, yazı tipleri ve belgeler.
group: Bileşenler
order: 42
---

`core.Text` bir satır veya paragraf metin çizer; `core.Format` sinyalleri ve alıcıları `ContentFunc` için biçimlendirir ve anlamsal renkler temayı izler.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` ayrıca `MaxLines`, `EllipsizeMode` ve `Spans` alır:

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

## Parçalar ve bağlantılar

`Spans` bir paragrafta stilleri karıştırır. `OnPress` içeren bir parça bir bağlantıdır.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Yazı tipleri

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Kendi yazı tiplerinizi `nsgo.Fonts` ile kaydedin ([Metin](../text.md#yazı-tipleri)).

## Belgeler

`textview.TextView` Markdown veya HTML gösterir:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Seçim, arama, akış ve daha fazlası için [Metin](../text.md) bölümüne bakın.
