---
title: Tampilan dan tema
description: Ambil warna dari tema, dan beri komponen varian dan ukuran.
group: Menulis komponen
order: 102
---

Komponen bergaya membungkus komponen tanpa gaya, di paket sendiri seperti `chipsui`, dan hanya memilih gaya.

## Warna dari tema

Tempatkan warna tema semantik (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, digabungkan dengan `ui.Alpha` atau `ui.Mix`) langsung di `core.Style` agar view mengikuti perubahan tema dan mode tampilan; gunakan `cx.ResolveColor`, `ui.ColorsOf(cx)`, atau `ui.FinOf(cx)` hanya untuk `StyleFunc` berbasis sinyal, efek permukaan, atau `Canvas.Draw`. Jangan pernah menulis warna secara tetap: ia rusak di mode gelap.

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

## Peran sendiri

Warna yang tidak ada di palet masuk ke `Palette.Colors` dengan nama Anda sendiri, di kedua mode tampilan. Aplikasi bisa menimpanya:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Rujuk secara semantik dengan `core.ThemeColor("chip")`, atau baca langsung dengan `cx.Palette().Color("chip")`, yang memberi tahu apakah tema memilikinya, agar Anda bisa kembali ke sebuah peran.

## Varian

Beberapa tampilan dipilih lewat `Variant`, tipe milik komponen itu sendiri yang nilai nolnya adalah bawaan, tidak pernah boolean atau tipe warna bersama:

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

## Ukuran

Sebagian besar komponen butuh satu ukuran. Yang butuh lebih menerima `Size`, sebuah `ui.Size` bawaan, kecil, atau besar, seperti `ui.Button`; `Size.Height()` memberi tingginya. Bentuk seperti avatar menerima `Size` dalam poin.
