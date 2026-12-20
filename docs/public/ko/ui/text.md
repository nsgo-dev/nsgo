---
title: 텍스트
description: 문단, 스팬, 링크, 글꼴, 문서.
group: 컴포넌트
order: 42
---

`core.Text`는 한 줄이나 문단의 텍스트를 그립니다. `core.Format`은 시그널과 게터를 `ContentFunc`로 형식화하고, 시맨틱 색상은 테마를 따릅니다.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text`는 `MaxLines`, `EllipsizeMode`, `Spans`도 받습니다.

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

## 스팬과 링크

`Spans`는 한 문단에서 스타일을 섞습니다. `OnPress`가 있는 스팬은 링크입니다.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## 글꼴

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

자신의 글꼴은 `nsgo.Fonts`로 등록합니다([텍스트](../text.md#글꼴)).

## 문서

`textview.TextView`는 Markdown이나 HTML을 보여 줍니다.

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

선택, 검색, 스트리밍 등은 [텍스트](../text.md)를 보세요.
