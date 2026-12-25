---
title: Select
description: One value from a list, in a dropdown or a sheet.
group: Components
order: 46
---

`ui.Select` picks one value from a list, opened as a sheet in small windows with [`ui.SetAdapt`](../ui.md#adapt-to-devices-and-windows).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Options and search

- Each `ui.Option` has a `Value` and `Label`, and optionally a `Group`, `Icon` or `Disabled`.
- `OptionsFunc` follows a signal.
- `Searchable` filters as you type; `OnClear` adds a clear button.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Size

A select is 200 points wide unless `Style` says otherwise, such as `core.Style{Width: core.FitContent}` for an auto-width trigger. Its height and font follow `Style`, so it can line up with a small button:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

The dropdown popup is at least as wide as its trigger and grows to fit its mounted options (or search box) within the window's bounds. For virtualized or searchable lists with a narrow trigger, set `PopupStyle` (such as `core.Style{MinWidth: core.Pt(240)}`), and use `Placement` or `Align` (such as `core.AlignEnd`) to control where the popup sits.

## Keyboard

Return, Space and the arrow keys open it; typing jumps to an option. Escape closes it without a change.

Need your own trigger or look? Use [`base.Select`](../authoring/base.md#select).
