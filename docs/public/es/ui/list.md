---
title: Lista
description: Cualquier número de filas, construidas solo a la vista, con selección.
group: Componentes
order: 48
---

`ui.List` muestra filas en una vista de desplazamiento nativa y solo construye las cercanas a la pantalla.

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

## Filas

`Count` indica el número de filas. Si pueden cambiar de posición, usa un ID estable del elemento como `Key`.

`Row` crea cada celda una sola vez. Cuando la celda muestra otro elemento al desplazarte, `ContentFunc` vuelve a leer `row.Index()` para mostrar el título actual.

Las filas pueden tener alturas distintas; `EstimatedSize` es una estimación para las que aún no se han construido.

`Header`, `Footer` y `Empty` añaden contenido alrededor de las filas; `Gap` y `Columns` las colocan.

## Selección

`ui.NewSelection(cx, multiple)` crea una selección. Las flechas la mueven, Mayús la amplía, y Retorno o un doble clic llaman a `OnActivate`.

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

- `OnSelectionChange` se ejecuta cuando el usuario cambia la selección, no cuando lo hace la app.
- `TapSelects` hace que un toque seleccione en vez de abrir, en teléfonos.
- `RowLabel` da nombre a una fila para lectores de pantalla y búsqueda por tecleo.

## Carga y desplazamiento

`OnLoadMore` se ejecuta cerca del final. `Ref` desplaza con `ScrollToIndex` y `ScrollToEnd`. Más en [Listas y desplazamiento](../lists.md).
