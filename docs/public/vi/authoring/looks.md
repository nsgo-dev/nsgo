---
title: Giao diện và chủ đề
description: Lấy màu từ chủ đề, và cho thành phần biến thể và kích thước.
group: Viết thành phần
order: 102
---

Thành phần có kiểu dáng bọc thành phần không kiểu dáng, trong package riêng như `chipsui`, và chỉ chọn kiểu dáng.

## Màu từ chủ đề

Đặt trực tiếp các màu chủ đề ngữ nghĩa (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, kết hợp với `ui.Alpha` hoặc `ui.Mix`) vào `core.Style` để view theo kịp thay đổi chủ đề và chế độ hiển thị; chỉ dùng `cx.ResolveColor`, `ui.ColorsOf(cx)` hoặc `ui.FinOf(cx)` cho `StyleFunc` theo tín hiệu, hiệu ứng bề mặt hoặc `Canvas.Draw`. Đừng bao giờ viết cứng màu: nó hỏng ở chế độ tối.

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

## Vai trò riêng

Màu mà bảng màu thiếu đặt vào `Palette.Colors` với tên riêng, ở cả hai chế độ. Ứng dụng có thể ghi đè nó:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Tham chiếu nó theo ngữ nghĩa bằng `core.ThemeColor("chip")`, hoặc đọc trực tiếp bằng `cx.Palette().Color("chip")`, hàm cho biết chủ đề có màu đó không, để bạn lùi về một vai trò.

## Biến thể

Nhiều giao diện được chọn bằng `Variant`, một kiểu riêng của thành phần có giá trị zero là mặc định, không bao giờ dùng boolean hay một kiểu màu dùng chung:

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

## Kích thước

Hầu hết thành phần cần một kích thước. Thành phần cần nhiều hơn nhận `Size`, một `ui.Size` mặc định, nhỏ hoặc lớn, khớp với `ui.Button`; `Size.Height()` cho chiều cao của nó. Hình như avatar nhận `Size` theo point.
