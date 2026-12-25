---
title: Menu
description: Menus, context menus and their items.
group: Components
order: 52
---

`ui.Menu` opens items from a button, or as a sheet from the bottom in small windows with [`ui.SetAdapt`](../ui.md#adapt-to-devices-and-windows).

```go preview=menu/basic height=280
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", Icon: lucide.Pencil, OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", Shortcut: "mod+d", OnSelect: duplicate},
	ui.MenuSeparator{},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

The menu opens and closes itself; `Open` and `OnOpenChange` let the app control it.

## Items

- `ui.MenuItem`: `Text`, `Icon`, `Shortcut` and `OnSelect`. `Checked` shows a check; `Disabled` turns it off; `ui.MenuItemDanger` marks it destructive.
- `ui.MenuLabel` heads a group; `ui.MenuSeparator` divides groups.
- `ui.Submenu` holds more items. `TextFunc` changes its text in place; `Key` keeps it open when the row holding it renders again.

```go preview=menu/checked height=320
ui.Menu{Trigger: ui.Button{Text: "View", Variant: ui.ButtonGhost}, Children: []core.Node{
	ui.MenuLabel{Text: "Sort by"},
	ui.MenuItem{Text: "Name", Checked: func() bool { return sort.Get() == "name" }, OnSelect: func() { sort.Set("name") }},
	ui.MenuItem{Text: "Date", Checked: func() bool { return sort.Get() == "date" }, OnSelect: func() { sort.Set("date") }},
	ui.MenuSeparator{},
	ui.Submenu{Text: "Share", Children: []core.Node{
		ui.MenuItem{Text: "Copy link", OnSelect: copyLink},
		ui.MenuItem{Text: "Email", OnSelect: emailLink},
	}},
}}
```

## Context menus

`ui.ContextMenu` opens items on a right-click, or a long press on touch screens (`NoLongPress` turns the touch hold off, and `AnchorAt` places a menu opened through `Open`):

```go preview=menu/context height=220
ui.ContextMenu{Trigger: fileRow, Children: []core.Node{
	ui.MenuItem{Text: "Open", OnSelect: open},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

A text field in the trigger opens these items in place of the platform's edit menu ([Input](input.md#focus-and-events)).

## System menus

`base.MenuButton` opens the system's own menu from its content: UIKit's menu on iOS, the popup menu on Android and the context menu on macOS, Windows and Linux. It takes `core.MenuItem`s (including an optional `Symbol` for SF Symbols on macOS and iOS, and `Subtitle` shown under the label on iOS and macOS 14.4+), as `desktop.PopupMenu` does, and lists them in their order wherever the menu opens. The web shows none, so give it a `ui.Menu` there. With `GlassEffect` in its style, its glass and content morph into the menu on iOS 26 and later, as the system's buttons do, unless content such as a badge reaches outside it.

```go
base.MenuButton{Label: "Sort", Children: []core.Node{sortLabel}, Items: func() []core.MenuItem {
	return []core.MenuItem{
		{Label: "Name", Checked: sort.Get() == "name", OnSelect: func() { sort.Set("name") }},
		{Label: "Date", Checked: sort.Get() == "date", OnSelect: func() { sort.Set("date") }},
	}
}}
```

## Keyboard

Escape or a press outside closes a menu unless `NoCloseOnPressOutside` is set (which still reports `OnCancel` on desktops); `ConsumeOutsidePress` closes a popup menu on an outside press without passing that press through to what is underneath. Arrow keys move through items, Right opens a submenu, and Return chooses.

Need your own look? Use [`base.Menu`](../authoring/base.md#menu).
