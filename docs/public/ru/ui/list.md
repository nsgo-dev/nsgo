---
title: List
description: Любое число строк, строящихся только в видимой области, с выделением.
group: Компоненты
order: 48
---

`ui.List` показывает строки в нативном прокручиваемом представлении и строит только те, что рядом с экраном.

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

## Строки

`Count` задаёт число строк. Если строки могут перемещаться, используйте постоянный идентификатор элемента в качестве `Key`.

`Row` создаёт каждую ячейку один раз. Когда при прокрутке ячейка показывает другой элемент, `ContentFunc` снова читает `row.Index()` и выводит текущий заголовок.

Строки могут быть разной высоты; `EstimatedSize` — оценка для ещё не построенных.

`Header`, `Footer` и `Empty` добавляют содержимое вокруг строк; `Gap` и `Columns` раскладывают их.

## Выделение

`ui.NewSelection(cx, multiple)` создаёт выделение. Стрелки его перемещают, Shift расширяет, а Return или двойной клик вызывает `OnActivate`.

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

- `OnSelectionChange` срабатывает, когда выделение меняет пользователь, а не приложение.
- `TapSelects` делает так, чтобы касание на телефоне выделяло, а не открывало.
- `RowLabel` называет строку для экранных дикторов и поиска при вводе.

## Загрузка и прокрутка

`OnLoadMore` срабатывает у конца. `Ref` прокручивает через `ScrollToIndex` и `ScrollToEnd`. Подробнее — в разделе [Списки и прокрутка](../lists.md).
