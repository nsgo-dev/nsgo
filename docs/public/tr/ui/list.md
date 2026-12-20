---
title: List
description: Yalnızca görünürken oluşturulan, seçimli, istenen sayıda satır.
group: Bileşenler
order: 48
---

`ui.List`, satırları yerel bir kaydırma görünümünde gösterir ve yalnızca ekrana yakın olanları oluşturur.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { return items[row.Index()].Title }, Style: core.Style{FontSize: 13}}
	},
}
```

## Satırlar

`Count` satır sayısını verir. Satırlar yer değiştirebiliyorsa öğenin sabit kimliğini `Key` olarak kullanın.

`Row` her hücreyi bir kez oluşturur. Kaydırma sırasında hücre başka bir öğeyi gösterdiğinde `ContentFunc` güncel başlığı göstermek için `row.Index()` değerini yeniden okur.

Satırların yükseklikleri farklı olabilir; `EstimatedSize` henüz oluşturulmamış olanlar için bir tahmindir.

`Header`, `Footer` ve `Empty` satırların çevresine içerik ekler; `Gap` ve `Columns` onları yerleştirir.

## Seçim

`ui.NewSelection(cx, multiple)` bir seçim oluşturur. Ok tuşları onu taşır, Shift genişletir, Return veya çift tıklama `OnActivate`'i çağırır.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
rowTitle := func(i int) string { return items[i].Title }
ui.List{
	Count:      count,
	Key:        func(i int) any { return items[i].ID },
	Selection:  selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   rowTitle,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { return rowTitle(row.Index()) }, Style: core.Style{FontSize: 13}}
	},
}
```

- `OnSelectionChange`, seçimi uygulama değil kullanıcı değiştirdiğinde çalışır.
- `TapSelects`, telefonlarda dokunmanın açmak yerine seçmesini sağlar.
- `RowLabel`, ekran okuyucular ve yazarak arama için bir satırı adlandırır.

## Yükleme ve kaydırma

`OnLoadMore` sona yakın çalışır. `Ref`, `ScrollToIndex` ve `ScrollToEnd` ile kaydırır. Daha fazlası [Listeler ve kaydırma](../lists.md) bölümünde.
