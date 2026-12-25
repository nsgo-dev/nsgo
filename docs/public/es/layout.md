---
title: Diseño
description: Flexbox, grid, tamaños y posiciones, con el área segura y el teclado.
group: Conceptos básicos
order: 21
---

## Cajas

Cada elemento es una caja en un flexbox, en columna por defecto, como en React Native.

```go
core.HStack(core.Style{Gap: 12, Padding: core.All(16)},
	core.Text{Content: "One"},
	core.Spacer(),
	core.Text{Content: "Two"},
)
```

- `VStack` apila hijos en una columna, `HStack` en una fila centrada y `ZStack` en una sola celda del tamaño del hijo mayor; usa `View` para eventos, refs u otros campos.
- `Direction` (`Column`, `Row` o sus formas `Reverse`) fija el eje; `Wrap` hace que los hijos pasen a más líneas.
- `JustifyContent` coloca a los hijos a lo largo del eje, `AlignItems` a lo ancho, `AlignSelf` para un hijo.
- `Gap` los separa, y `Spacer()` toma el espacio libre. `Padding` y `Margin` aceptan `core.All`, `core.Symmetric` o `core.Edges`.

## Tamaños

`Width`, `Height` y sus `Min` y `Max` aceptan `core.Pt` en puntos o `core.Pct` en porcentaje del padre. `FlexGrow` toma el espacio libre.

```go
core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 16},
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.Spacer(),
)
```

- Sin tamaño, una caja toma el de su contenido.
- Una caja que crece también encoge, y lo mismo las vistas de desplazamiento y las cajas que las rodean, así una lista se desplaza a cualquier profundidad.
- Para que el texto de una fila se ajuste, dale `FlexGrow: 1` o `FlexShrink: core.Shrink(1)`.
- `AspectRatio` es ancho entre alto. `AutoMargin` empuja una caja hacia un lado.
- Una pantalla que llena la ventana usa `FlexGrow: 1`.

## Grid

`DisplayGrid` usa CSS grid, con la sintaxis de pistas de CSS:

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

`repeat(auto-fill, minmax(160px, 1fr))` crea tantas columnas como quepan.

## Posición

`Absolute` saca una caja del flujo y la coloca con `Top`, `Right`, `Bottom` y `Left` en su ancestro posicionado más cercano. `Fixed` la coloca en la ventana, se desplace lo que se desplace; `Sticky` la fija dentro de la vista de desplazamiento más cercana.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` apila hermanos. `Overflow` recorta los hijos. `DisplayNone` oculta una caja del diseño.

## Área segura y teclado

`PaddingEnv` añade el área segura o el teclado a un lado, para que el contenido evite muescas y quede sobre el teclado mientras se mueve.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` cubre todos los lados. `cx.Env().SafeArea()` y `cx.Env().KeyboardHeight()` leen los valores en código.

En plegables, `cx.Env().Geometry()` lista las regiones en que un pliegue divide la ventana y cuánto está abierto el dispositivo. Nada cambia por sí solo: la app elige sus paneles.

## De derecha a izquierda

`LayoutDirection` coloca un subárbol de derecha a izquierda. Izquierda y derecha en paddings, márgenes y posiciones significan inicio y fin, así que se intercambian; `PhysicalEdges` las mantiene fijas.

## Clases de Tailwind

`core.Box` es una `View` con `Class` e hijos; los puntos de corte siguen la ventana:

```go
core.Box("gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse",
	core.Text{Content: "One"},
	core.Text{Content: "Two"},
)
```

`sm:` a `2xl:` se aplican desde 40 hasta 96 rem de ancho. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` y otras siguen al entorno. Las clases se combinan por debajo de `Style`.
