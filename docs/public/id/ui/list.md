---
title: List
description: Berapa pun baris, hanya dibangun saat terlihat, dengan seleksi.
group: Komponen
order: 48
---

`ui.List` menampilkan baris di scroll view native dan hanya membangun yang dekat layar.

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

## Baris

`Count` memberi jumlah baris. Jika posisi baris dapat berubah, gunakan ID tetap setiap item sebagai `Key`.

`Row` membuat setiap sel sekali. Saat sel menampilkan item lain setelah digulir, `ContentFunc` membaca kembali `row.Index()` untuk menampilkan judul saat ini.

Baris boleh berbeda tinggi; `EstimatedSize` adalah perkiraan untuk baris yang belum dibangun.

`Header`, `Footer`, dan `Empty` menambahkan konten di sekitar baris; `Gap` dan `Columns` menatanya.

## Seleksi

`ui.NewSelection(cx, multiple)` membuat seleksi. Tombol panah memindahkannya, Shift memperluasnya, dan Return atau klik ganda memanggil `OnActivate`.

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

- `OnSelectionChange` berjalan saat pengguna mengubah seleksi, bukan saat aplikasi mengubahnya.
- `TapSelects` membuat ketukan memilih alih-alih membuka, di ponsel.
- `RowLabel` menamai baris untuk pembaca layar dan pencarian saat mengetik.

## Memuat dan menggulir

`OnLoadMore` berjalan di dekat akhir. `Ref` menggulir dengan `ScrollToIndex` dan `ScrollToEnd`. Selengkapnya di [Daftar dan gulir](../lists.md).
