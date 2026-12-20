---
title: 清單
description: 任意數量的行，只建置可見的部分，支援選擇。
group: 元件
order: 48
---

`ui.List` 在原生捲動檢視上顯示行，只建置靠近螢幕的行。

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

## 行

`Count` 傳回列數。列的位置可能改變時，使用項目的固定 ID 作為 `Key`。

每個儲存格只會呼叫一次 `Row`。捲動到其他項目時，`ContentFunc` 會重新讀取 `row.Index()`，顯示目前的標題。

行高可以不同；`EstimatedSize` 是對尚未建置的行的估計。

`Header`、`Footer` 和 `Empty` 在行周圍新增內容；`Gap` 和 `Columns` 控制排列。

## 選擇

`ui.NewSelection(cx, multiple)` 建立選擇。方向鍵移動選擇，Shift 擴充選擇，回車或雙擊呼叫 `OnActivate`。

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

- `OnSelectionChange` 在使用者改變選擇時執行，應用程式自己改變時不會。
- `TapSelects` 讓手機上的點按選擇而不是開啟。
- `RowLabel` 為螢幕閱讀器和按鍵查詢給行命名。

## 載入與捲動

`OnLoadMore` 在接近末尾時執行。`Ref` 用 `ScrollToIndex` 和 `ScrollToEnd` 捲動。更多內容見[清單與捲動](../lists.md)。
