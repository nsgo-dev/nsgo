---
title: 对话框
description: 模态框、底部面板和提醒框。
group: 组件
order: 51
---

`ui.Dialog` 在应用上方显示一个界面，配合 [`ui.SetAdapt`](../ui.md) 在小窗口中是从底部弹出的面板。

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "重命名文件",
	Description:  "新名称会显示在所有地方。",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "保存", OnPress: save},
	},
}
```

## 打开与关闭

是否打开由应用保存。`OnOpenChange` 接收每次关闭请求及其原因，比如按 Esc 或点击外部。

- `NoCloseOnEscape` 和 `NoCloseOnBackdropPress` 让它保持打开。
- `Title`、`Description` 和 `Footer` 填充内容；`Bare` 把整个界面交给 `Children`。
- `Description` 和 `Children` 高过窗口时，在标题和底部按钮之间滚动。其中的 `core.Scroll` 或 `core.List` 占用剩下的空间，自己滚动。
- `Leading` 和 `Trailing` 在标题两侧放按钮，比如"取消"和"完成"。
- `Style` 和 `StyleFunc` 修改界面样式。

## 底部面板

`ui.Sheet` 是从底部滑出的面板。点击外部、按 Esc 或返回会调用 `OnClose`；`CloseOnSwipe` 增加向下滑动关闭。软键盘弹起时（`cx.Env().KeyboardHeight() > 0`），底部面板（包括紧凑形态的 `ui.Dialog`）会自动抬升到键盘上方、不重复叠加底部安全区、按剩余可视高度约束最大高度，并在关闭时自动收起键盘。

`Detents`（`base.DetentMedium`、`DetentLarge`、`DetentHeight`、`DetentFraction`）让它与 `ui.Dialog` 的面板形态停在这些高度：`DefaultDetent` 选初始高度，`Detent` 配合 `OnDetentChange` 控制它，拖拽把手在其间切换，读屏软件可以调节它。`NoGrabber` 隐藏 `ui.Dialog` 的把手。

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## 提醒框

`ui.AlertDialog` 请用户确认。每个操作都会关闭它；点击外部不会。

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "删除这条笔记？",
	Description:  "此操作无法撤销。",
	Actions: []ui.AlertAction{
		{Text: "取消", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "删除", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` 在按 Esc 或返回时运行。
- `Default: true` 在按回车时运行，并获得焦点。

要使用系统自己的提醒框，用 `cx.ShowAlert`（[平台服务](../services.md#提醒框与剪贴板)）。

## 无障碍

对话框打开时会读出标题和描述。焦点移入，关闭后返回。

需要自己的外观，或 iOS 的呈现方式？用 [`base.Dialog` 和 `base.Sheet`](../authoring/base.md#dialog)。
