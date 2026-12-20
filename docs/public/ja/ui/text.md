---
title: テキスト
description: 段落、スパン、リンク、フォント、ドキュメント。
group: コンポーネント
order: 42
---

`core.Text` は 1 行または段落のテキストを描画します。`core.Format` はシグナルやゲッターを `ContentFunc` 向けにフォーマットし、セマンティックカラーはテーマに従います。

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` は `MaxLines`、`EllipsizeMode`、`Spans` も受け取ります。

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

## スパンとリンク

`Spans` は 1 つの段落でスタイルを混ぜます。`OnPress` のあるスパンはリンクです。

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## フォント

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

自分のフォントは `nsgo.Fonts` で登録します（[テキスト](../text.md#フォント)）。

## ドキュメント

`textview.TextView` は Markdown か HTML を表示します。

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

選択、検索、ストリーミングなどは[テキスト](../text.md)を参照してください。
