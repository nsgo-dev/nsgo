---
title: Text
description: Đoạn văn, đoạn con, liên kết, phông chữ và tài liệu.
group: Thành phần
order: 42
---

`core.Text` vẽ một dòng hoặc đoạn văn bản; `core.Format` định dạng signal và hàm lấy giá trị cho `ContentFunc`, còn màu ngữ nghĩa theo chủ đề.

```go preview=text/basic
core.Text{Content: "Settings", Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)}
core.Text{ContentFunc: core.Format("%d files", n), Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)}
```

`core.Text` cũng nhận `MaxLines`, `EllipsizeMode` và `Spans`:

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

## Đoạn con và liên kết

`Spans` trộn kiểu dáng trong một đoạn văn. Đoạn có `OnPress` là một liên kết.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Phông chữ

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Đăng ký phông chữ riêng bằng `nsgo.Fonts` ([Văn bản](../text.md#phông-chữ)).

## Tài liệu

`textview.TextView` hiển thị Markdown hoặc HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Xem [Văn bản](../text.md) cho vùng chọn, tìm kiếm, streaming và hơn nữa.
