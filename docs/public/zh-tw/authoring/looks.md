---
title: 外觀與主題
description: 從主題取色，併為元件提供變體和尺寸。
group: 撰寫元件
order: 102
---

帶樣式的元件包裝一個無樣式元件，放在自己的套件中（比如 `chipsui`），只負責選擇樣式。

## 從主題取色

直接將語義主題顏色（`core.ColorAccent`、`ui.ColorInset`、`core.ThemeColor`，可與 `ui.Alpha` 或 `ui.Mix` 組合）賦給 `core.Style`，讓檢視跟隨主題和外觀變化；僅在 signal 驅動的 `StyleFunc`、材質效果或 `Canvas.Draw` 中使用 `cx.ResolveColor`、`ui.ColorsOf(cx)` 或 `ui.FinOf(cx)`。不要寫死顏色：在深色模式下會出問題。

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

## 自定義角色

調色盤中沒有的顏色，以你自己的名稱放進 `Palette.Colors`，淺色和深色都要設定。應用程式可以覆蓋它：

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

用 `core.ThemeColor("chip")` 以語義方式引用，或用 `cx.Palette().Color("chip")` 直接讀取，它會說明主題中是否有這個顏色，沒有時可以退回某個角色。

## 變體

多種外觀用 `Variant`，它是元件自己的型別，零值是預設外觀，不要用布林欄位或共享的顏色型別：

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

## 尺寸

大多陣列件只需要一種尺寸。需要多種時用 `Size`，即預設、小、大三種 `ui.Size`，與 `ui.Button` 一致；`Size.Height()` 給出高度。頭像這樣的形狀用以點為單位的 `Size`。
