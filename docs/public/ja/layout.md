---
title: レイアウト
description: flexbox、grid、サイズと位置、セーフエリアとキーボード。
group: コアコンセプト
order: 21
---

## ボックス

すべての要素は flexbox の中のボックスで、React Native と同じく既定は縦並びです。

```go
core.HStack(core.Style{Gap: 12, Padding: core.All(16)},
	core.Text{Content: "One"},
	core.Spacer(),
	core.Text{Content: "Two"},
)
```

- `VStack` は子を縦に、`HStack` は中央揃えの横に、`ZStack` は最大の子に合わせた1セルに重ねて並べます。イベントや ref などのフィールドには `View` を使います。
- `Direction`（`Column`、`Row`、またはそれらの `Reverse`）で軸を決め、`Wrap` で複数行に折り返します。
- `JustifyContent` で軸方向、`AlignItems` で交差方向、`AlignSelf` で個別の子の配置を決めます。
- `Gap` で間隔を空け、`Spacer()` が残りの余白を取ります。`Padding` と `Margin` は `core.All`、`core.Symmetric`、`core.Edges` を取ります。

## サイズ

`Width`、`Height` とその `Min`、`Max` は、ポイントの `core.Pt` か親に対する割合の `core.Pct` を取ります。`FlexGrow` は余った空間を使います。

```go
core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 16},
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.Spacer(),
)
```

- サイズを指定しなければ、ボックスは内容のサイズになります。
- 伸びるボックスは縮みもし、スクロールビューとそれを囲むボックスも縮むので、リストはどれだけ深くても スクロールします。
- 行の中のテキストを折り返すには `FlexGrow: 1` か `FlexShrink: core.Shrink(1)` を付けます。
- `AspectRatio` は幅÷高さです。`AutoMargin` はボックスを片側に寄せます。
- ウィンドウいっぱいの画面には `FlexGrow: 1` を付けます。

## Grid

`DisplayGrid` は CSS grid を使い、トラックの書き方も CSS と同じです。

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

`repeat(auto-fill, minmax(160px, 1fr))` は入るだけ列を作ります。

## 位置

`Absolute` はボックスを流れから外し、最も近い位置指定の祖先の中に `Top`、`Right`、`Bottom`、`Left` で置きます。`Fixed` はスクロールに関係なくウィンドウ内に置き、`Sticky` は最も近いスクロールビューの中に固定します。

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` は兄弟の重なり順、`Overflow` は子の切り抜き、`DisplayNone` はレイアウトからの非表示です。

## セーフエリアとキーボード

`PaddingEnv` は片側にセーフエリアかキーボードを足し、内容がノッチを避け、キーボードの動きに合わせてその上にとどまるようにします。

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` はすべての辺に効きます。コードでは `cx.Env().SafeArea()` と `cx.Env().KeyboardHeight()` で値を読みます。

折りたたみ端末では、`cx.Env().Geometry()` が折り目で分かれたウィンドウの領域と、端末の開き具合を返します。何も自動では変わりません。ペインの分け方はアプリが決めます。

## 右から左

`LayoutDirection` はサブツリーを右から左に並べます。パディング、マージン、位置の左右は始端と終端を意味するので入れ替わります。`PhysicalEdges` で固定できます。

## Tailwind のクラス

`core.Box` は `Class` と子を持つ `View` で、ブレークポイントはウィンドウ幅に従います。

```go
core.Box("gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse",
	core.Text{Content: "One"},
	core.Text{Content: "Two"},
)
```

`sm:` から `2xl:` は幅 40〜96 rem から効きます。`dark:`、`rtl:`、`portrait:`、`ios:`、`android:`、`web:` などは環境に従います。クラスは `Style` の下に合成されます。
