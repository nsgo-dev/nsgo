---
title: Layout
description: Flexbox, grid, sizes and positions, with the safe area and the keyboard.
group: Core concepts
order: 21
---

## Boxes

Every element is a box in a flexbox, a column by default, as in React Native.

```go
core.HStack(core.Style{Gap: 12, Padding: core.All(16)},
	core.Text{Content: "One"},
	core.Spacer(),
	core.Text{Content: "Two"},
)
```

- `VStack` stacks children in a column, `HStack` in a centered row, and `ZStack` in one cell sized to the largest child; use `View` when setting events, refs or other fields.
- `Direction` (`Column`, `Row` or their `Reverse` forms) sets the axis; `Wrap` flows children onto more lines.
- `JustifyContent` places children along the axis, `AlignItems` across it, `AlignSelf` for one child.
- `Gap` separates them, and `Spacer()` takes the free space. `Padding` and `Margin` take `core.All`, `core.Symmetric` or `core.Edges`.

## Sizes

`Width`, `Height` and their `Min` and `Max` take `core.Pt` for points or `core.Pct` for a percentage of the parent. `FlexGrow` takes the free space.

```go
core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 16},
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.Spacer(),
)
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

`LayoutDirection` lays a subtree out right to left. Left and right in paddings, margins and positions mean start and end, so they swap; `PhysicalEdges` keeps them fixed. A horizontal `List` then starts at the right, with its first row there; scroll offsets still count from the left.

## Tailwind classes

`core.Box` is a `View` with `Class` and children; breakpoints follow the window:

```go
core.Box("gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse",
	core.Text{Content: "One"},
	core.Text{Content: "Two"},
)
```

`sm:` to `2xl:` apply from 40 to 96 rems wide. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` and others follow the environment. Classes merge under `Style`.
