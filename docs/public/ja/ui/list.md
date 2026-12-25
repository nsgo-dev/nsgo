---
title: リスト
description: 見える分だけを作る、任意の数の行と選択。
group: コンポーネント
order: 48
---

`ui.List` はネイティブのスクロールビューに行を表示し、画面に近い行だけを作ります。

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

`Count` は行数を返します。行が移動する場合は、項目ごとに変わらない ID を `Key` に使います。

`Row` はセルごとに一度だけ呼ばれます。スクロールでセルが別の項目を表示するとき、`ContentFunc` が `row.Index()` を読み直して現在のタイトルを表示します。

行の高さはばらばらでもかまいません。`EstimatedSize` はまだ作られていない行の見積もりです。

`Header`、`Footer`、`Empty` で行の周りに内容を足し、`Gap` と `Columns` で並べ方を決めます。

## 選択

`ui.NewSelection(cx, multiple)` で選択を作ります。矢印キーで移動し、Shift で広げ、Return かダブルクリックで `OnActivate` を呼びます。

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

- `OnSelectionChange` はユーザーが選択を変えたときに実行され、アプリが変えたときは実行されません。
- `TapSelects` はスマートフォンでタップを開くのではなく選択にします。
- `RowLabel` はスクリーンリーダーとタイプアヘッドのために行に名前を付けます。

## 読み込みとスクロール

`OnLoadMore` は末尾に近づくと実行されます。`Ref` の `ScrollToIndex` と `ScrollToEnd` でスクロールします。詳しくは[リストとスクロール](../lists.md)を参照してください。
