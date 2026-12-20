---
title: List
description: Bao nhiêu dòng cũng được, chỉ dựng khi hiện ra, có chọn.
group: Thành phần
order: 48
---

`ui.List` hiển thị dòng trên scroll view native và chỉ dựng những dòng gần màn hình.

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

## Dòng

`Count` cho biết số dòng. Nếu dòng có thể đổi vị trí, hãy dùng ID cố định của mục làm `Key`.

`Row` chỉ tạo mỗi ô một lần. Khi cuộn đến mục khác, `ContentFunc` đọc lại `row.Index()` để hiện đúng tiêu đề của mục đó.

Dòng có thể cao khác nhau; `EstimatedSize` là ước lượng cho các dòng chưa dựng.

`Header`, `Footer` và `Empty` thêm nội dung quanh các dòng; `Gap` và `Columns` bố cục chúng.

## Chọn

`ui.NewSelection(cx, multiple)` tạo vùng chọn. Phím mũi tên di chuyển nó, Shift mở rộng nó, và Return hoặc nhấp đúp gọi `OnActivate`.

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

- `OnSelectionChange` chạy khi người dùng đổi vùng chọn, không phải khi ứng dụng đổi.
- `TapSelects` làm thao tác chạm sẽ chọn thay vì mở, trên điện thoại.
- `RowLabel` đặt tên dòng cho trình đọc màn hình và tìm nhanh khi gõ.

## Tải và cuộn

`OnLoadMore` chạy khi gần cuối. `Ref` cuộn bằng `ScrollToIndex` và `ScrollToEnd`. Xem thêm [Danh sách và cuộn](../lists.md).
