---
title: 列表
description: 任意数量的行，只构建可见的部分，支持选择。
group: 组件
order: 48
---

`ui.List` 在原生滚动视图上显示行，只构建靠近屏幕的行。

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

`Count` 返回行数。行的位置可能变化时，用条目的稳定 ID 作为 `Key`。

每个单元格只调用一次 `Row`。滚动到其他条目时，`ContentFunc` 会重新读取 `row.Index()`，显示当前标题。

行高可以不同；`EstimatedSize` 是对尚未构建的行的估计。

`Header`、`Footer` 和 `Empty` 在行周围添加内容；`Gap` 和 `Columns` 控制排列。

## 选择

`ui.NewSelection(cx, multiple)` 创建选择。方向键移动选择，Shift 扩展选择，回车或双击调用 `OnActivate`。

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

- `OnSelectionChange` 在用户改变选择时运行，应用自己改变时不会。
- `TapSelects` 让手机上的点按选择而不是打开。
- `RowLabel` 为屏幕阅读器和按键查找给行命名。

## 加载与滚动

`OnLoadMore` 在接近末尾时运行。`Ref` 用 `ScrollToIndex` 和 `ScrollToEnd` 滚动。更多内容见[列表与滚动](../lists.md)。

## 双行列表项

`ui.ListRow` 绘制用于 `ui.List`、`core.List`、`ui.Sidebar` 或自定义列表的紧凑单行或双行项：第一行显示 `Icon`（或 `Leading`）、单行截断的 `Title` 和 `Trailing`；第二行在第一行图标列正下方居中显示 `SubtitleIcon`（或 `SubtitleLeading`），后接单行截断的 `Subtitle` 和 `SubtitleTrailing`。

```go
ui.ListRow{
	Icon:             lucide.Folder,
	Title:            task.Title,
	Trailing:         core.Text{Content: task.Age, Style: core.Style{FontSize: 11}.WithColor(core.ColorTextMuted)},
	SubtitleIcon:     lucide.GitBranch,
	Subtitle:         task.Branch,
	SubtitleTrailing: core.Text{Content: task.Status, Style: core.Style{FontSize: 11}.WithColor(core.ColorTextMuted)},
	Dimmed:           task.Done.Get,
}
```

- 设置 `Selected` 或 `OnPress` 时，`ui.ListRow` 自带内边距、选中底色与点击处理；否则只渲染行内容，由外层 `ui.List` 或 `ui.Sidebar` 提供选中与焦点。
- `Dimmed` 在返回 `true` 时淡化整行内容（适用于已完成或弱化条目），同时仍可选择。
