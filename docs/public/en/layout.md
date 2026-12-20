---
title: Layout
description: Flexbox, grid, sizes and positions, with the safe area and the keyboard.
group: Core concepts
order: 21
---

## Boxes

Every element is a box in a flexbox, a column by default, as in React Native. Use the fluent stack and text helpers (`core.HStack`, `core.VStack`, `core.ZStack`, `core.Spacer`, `core.Label`, `core.Labelf`) or plain `core.View` and `core.Text` literals interchangeably:

```go
core.HStack().Gap(12).Padding(16).Bg(core.ColorSurface).Rounded(12).Add(
	core.VStack(
		core.Label("One").Size(16).Semibold().Color(core.ColorText),
		core.Label("Two").Size(13).Color(core.ColorTextMuted),
	).Gap(4).AlignStart(),
	core.Spacer(),
)
```

- `core.HStack` lays children in a vertically centered row; `core.VStack` stacks them in a column; `core.ZStack` overlays children in one cell sized to the largest child, honoring alignment modifiers (`Center`, `AlignStart`/`AlignEnd`, `JustifyStart`/`JustifyEnd`, and child `AlignSelf`); `core.Spacer` takes remaining flex space (`FlexGrow: 1`).
- Pass children inline to short containers (`core.HStack(icon, label).Gap(6)`), or chain `.Add(children...)` on multi-line containers so layout and visual styles read at the top and children below. `.Add` skips `nil` nodes and can be called repeatedly.
- Constructors return `*core.View`, `*core.Text`, and `*core.Icon` (`core.Glyph`, `core.GlyphFunc`), so chainable modifiers mutate the pointer in place and custom helpers returning them inherit every modifier automatically. Use `BorderTop`/`BorderBottom`/`BorderLeft`/`BorderRight`, `RoundedContinuous`, `AlignBaseline`, `Hover`/`Active`/`SelectedStyle`/`FocusVisible`, and `With`, `WithStyleFunc`, `WithClass`, `WithRole`, `WithLabel`, `WithSelected`, `WithExpanded`, `WithOnPress`, and `WithTestID` to combine with full `core.Style`, Tailwind classes, accessibility, and events.
- `core.Label` accepts a `string`, `*core.Signal[string]`, or `func() string`; `core.Labelf` formats reactive signals and memos automatically.
- On `core.Style` directly: `Direction` (`Column`, `Row`, `Reverse`), `Wrap`, `JustifyContent`, `AlignItems`, `AlignSelf`, `Gap`, `Padding` and `Margin` (`core.All`, `core.Symmetric`, `core.Edges`).

## Sizes

`Width`, `Height` and their `Min` and `Max` take `core.Pt` for points or `core.Pct` for a percentage of the parent. `FlexGrow` takes the free space.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Without a size, a box takes its content's.
- A box that grows also shrinks, and so do scroll views and the boxes around them, so a list scrolls however deep it sits.
- To let text in a row wrap, give it `FlexGrow: 1` or `FlexShrink: core.Shrink(1)`.
- `AspectRatio` is width over height. `AutoMargin` pushes a box to one side.
- A screen that fills the window takes `FlexGrow: 1`.

## Grid

`DisplayGrid` uses CSS grid, with CSS track syntax:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` makes as many columns as fit.

## Position

`Absolute` takes a box out of the flow and places it with `Top`, `Right`, `Bottom` and `Left` in its nearest positioned ancestor. `Fixed` places it in the window, whatever scrolls; `Sticky` pins it inside the nearest scroll view.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` stacks siblings. `Overflow` clips children. `DisplayNone` hides a box from layout.

## Safe area and keyboard

`PaddingEnv` adds the safe area or the keyboard to a side, so content stays clear of notches and above the keyboard as it moves.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` covers every side. `EnvSafeArea` (and `core.Insets(cx)`) subtracts the software keyboard height from the bottom edge, so combining `EnvSafeArea` with `EnvKeyboard` leaves no extra gap above the keyboard. `cx.Env().SafeArea()` and `cx.Env().KeyboardHeight()` read the raw physical values in code.

On foldables, `cx.Env().Geometry()` lists the regions a fold divides the window into, and how far the device is open. Nothing changes on its own: the app chooses its panes.

## Right to left

`LayoutDirection` lays a subtree out right to left. Left and right in paddings, margins and positions mean start and end, so they swap; `PhysicalEdges` keeps them fixed.

## Tailwind classes

`Class` takes Tailwind classes, with breakpoints that follow the window:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` to `2xl:` apply from 40 to 96 rems wide. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` and others follow the environment. Classes merge under `Style`.
