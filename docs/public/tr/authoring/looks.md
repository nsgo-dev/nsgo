---
title: Görünümler ve temalar
description: Renkleri temadan alın ve bir bileşene varyantlar ve boyutlar verin.
group: Bileşen yazma
order: 102
---

Stilli bir bileşen, `chipsui` gibi kendi paketinde stilsiz bir bileşeni sarar ve yalnızca stil seçer.

## Temadan renkler

Görünümlerin tema ve görünüm değişikliklerini izlemesi için anlamsal tema renklerini (`core.ColorAccent`, `ui.ColorInset`, `core.ThemeColor`, `ui.Alpha` veya `ui.Mix` ile birleştirilmiş) doğrudan `core.Style` üzerine yerleştirin; `cx.ResolveColor`, `ui.ColorsOf(cx)` veya `ui.FinOf(cx)` çağrılarını yalnızca sinyale bağlı `StyleFunc`, yüzey efektleri veya `Canvas.Draw` için kullanın. Bir rengi asla koda sabitlemeyin: koyu modda bozulur.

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

## Kendi rolleriniz

Palette olmayan bir renk, iki görünümde de kendi adınızla `Palette.Colors`'a gider. Uygulamalar onu değiştirebilir:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Onu `core.ThemeColor("chip")` ile anlamsal olarak referans gösterin ya da temanın ona sahip olup olmadığını söyleyen `cx.Palette().Color("chip")` ile doğrudan okuyun; böylece bir role geri dönebilirsiniz.

## Varyantlar

Birkaç görünüm, sıfır değeri varsayılan olan, bileşene ait bir tür olan `Variant`'ı alır; asla boolean'lar veya paylaşılan bir renk türü değil:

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

## Boyutlar

Çoğu bileşen tek bir boyuta ihtiyaç duyar. Daha fazlasına ihtiyaç duyan, `ui.Button`'a uyan, varsayılan, küçük veya büyük bir `ui.Size` olan `Size`'ı alır; `Size.Height()` yüksekliğini verir. Avatar gibi bir şekil `Size`'ı nokta olarak alır.
