---
title: 布局
description: Flexbox、grid、尺寸和定位，以及安全区和键盘。
group: 核心概念
order: 21
---

## 盒子

每个元素都是 flexbox 中的一个盒子，默认纵向排列，与 React Native 相同。可以使用链式布局与文本辅助函数（`core.HStack`、`core.VStack`、`core.ZStack`、`core.Spacer`、`core.Label`、`core.Labelf`），也可以与 `core.View`、`core.Text` 字面量自由混用：

```go
core.HStack().Gap(12).Padding(16).Bg(core.ColorSurface).Rounded(12).Add(
	core.VStack(
		core.Label("一").Size(16).Semibold().Color(core.ColorText),
		core.Label("二").Size(13).Color(core.ColorTextMuted),
	).Gap(4).AlignStart(),
	core.Spacer(),
)
```

- `core.HStack` 横向排列并沿交叉轴居中；`core.VStack` 纵向排列；`core.ZStack` 将子元素叠放在同一单元格中，容器尺寸取最大子元素并支持对齐修饰符（`Center`、`AlignStart`/`AlignEnd`、`JustifyStart`/`JustifyEnd` 及子元素的 `AlignSelf`）；`core.Spacer` 占满剩余弹性空间（`FlexGrow: 1`）。
- 简短容器可以直接把子元素传给构造函数（`core.HStack(icon, label).Gap(6)`）；多行或复杂容器可以先链式写布局与外观修饰，再用 `.Add(children...)` 挂子元素，让样式在上、子树在下。`.Add` 会自动忽略 `nil` 节点，也支持多次追加。
- 构造函数返回 `*core.View`、`*core.Text` 和 `*core.Icon`（`core.Glyph`、`core.GlyphFunc`），链式方法直接在指针上修改字段，返回它们的自定义辅助函数会自动继承所有链式方法。通过 `BorderTop`/`BorderBottom`/`BorderLeft`/`BorderRight`、`RoundedContinuous`、`AlignBaseline`、`Hover`/`Active`/`SelectedStyle`/`FocusVisible`，以及 `With`、`WithStyleFunc`、`WithClass`、`WithRole`、`WithLabel`、`WithSelected`、`WithExpanded`、`WithOnPress` 和 `WithTestID` 可与完整的 `core.Style`、Tailwind 类名、无障碍属性和事件组合。
- `core.Label` 接受 `string`、`*core.Signal[string]` 或 `func() string`；`core.Labelf` 会自动绑定参数中的 signal 和 memo。
- 直接使用 `core.Style` 时：`Direction`（`Column`、`Row` 及 `Reverse`）、`Wrap`、`JustifyContent`、`AlignItems`、`AlignSelf`、`Gap`，以及接受 `core.All`、`core.Symmetric` 或 `core.Edges` 的 `Padding` 和 `Margin`。

## 尺寸

`Width`、`Height` 及其 `Min`、`Max` 接受 `core.Pt`（点）或 `core.Pct`（父元素的百分比）。`FlexGrow` 占用剩余空间。

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- 不设尺寸时，盒子取内容的尺寸。
- 会伸展的盒子也会收缩，滚动视图和包住它的盒子也是如此，所以列表放多深都能滚动。
- 要让行内的文本换行，给它 `FlexGrow: 1` 或 `FlexShrink: core.Shrink(1)`。
- `AspectRatio` 是宽除以高。`AutoMargin` 把盒子推向一侧。
- 填满窗口的界面用 `FlexGrow: 1`。

## Grid

`DisplayGrid` 使用 CSS grid，轨道写法与 CSS 相同：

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

`repeat(auto-fill, minmax(160px, 1fr))` 能放多少列就放多少列。

## 定位

`Absolute` 让盒子脱离文档流，用 `Top`、`Right`、`Bottom` 和 `Left` 放在最近的定位祖先中。`Fixed` 放在窗口中，不随滚动移动；`Sticky` 固定在最近的滚动视图里。

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` 调整兄弟元素的层叠。`Overflow` 裁剪子元素。`DisplayNone` 把盒子从布局中隐藏。

## 安全区与键盘

`PaddingEnv` 在某一侧加上安全区或键盘高度，让内容避开刘海，并随键盘动画停在键盘上方。

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` 覆盖所有边。`EnvSafeArea`（以及 `core.Insets(cx)`）会从底边扣除软键盘高度，因此同时使用 `EnvSafeArea` 和 `EnvKeyboard` 不会在键盘上方留出多余空隙。`cx.Env().SafeArea()` 和 `cx.Env().KeyboardHeight()` 在代码中读取原始物理值。

在折叠屏上，`cx.Env().Geometry()` 列出折痕把窗口分成的区域，以及设备展开的程度。不会自动改变任何布局：由应用自己决定分栏。

## 从右到左

`LayoutDirection` 让子树从右到左布局。内边距、外边距和定位中的左右表示起止，会随方向互换；`PhysicalEdges` 让它们保持固定。

## Tailwind 类名

`Class` 接受 Tailwind 类名，断点跟随窗口宽度：

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` 到 `2xl:` 在 40 到 96 rem 宽时生效。`dark:`、`rtl:`、`portrait:`、`ios:`、`android:`、`web:` 等跟随环境。类名合并在 `Style` 之下。
