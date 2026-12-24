---
title: Desplazamiento
description: La vista de desplazamiento de la plataforma, con paginación, ajuste, zoom y actualización.
group: Componentes
order: 49
---

`core.Scroll` es la vista de desplazamiento propia de la plataforma. Llena su contenedor y su contenido se desplaza.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.VStack(core.Style{Padding: core.All(16), Gap: 12}, rows...),
}}
```

Pon el padding en el contenido, para que la barra de desplazamiento quede en el borde.

## Comportamiento

`Behavior` establece paginación, ajuste, rebote y cuándo se oculta el teclado:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` desplaza en horizontal.
- `MinZoomScale` y `MaxZoomScale` permiten el zoom con pellizco.
- `HideIndicator` oculta la barra; `Bar` dibuja la tuya.
- `FlexContent` deja que los hijos crezcan y se encojan como en una caja normal antes de desplazarse, así que una lista dentro ocupa el espacio restante y se desplaza por sí misma.
- `Behavior.ScrollbarInset` aparta la barra de las barras que flotan sobre el contenido, que sigue desplazándose por debajo. En iOS la barra ya evita el área segura, la cabecera de navegación y el teclado, y este margen se suma; en las demás plataformas se cuenta desde los bordes de la vista.

## Tirar para actualizar

Establece `OnRefresh`, y `Refreshing` mientras corre el trabajo:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Desplazar desde código

`Ref` desplaza con `ScrollTo` y `ScrollToEnd`. `ScrollBy` mueve el desplazamiento en una diferencia y deja seguir un arrastre o una inercia, para compensar una fila de arriba que midió más de lo estimado. Una vista interior se desplaza hasta ser visible con `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` informa del desplazamiento; `OffsetValues` lo sigue en cada fotograma, para una cabecera que se pliega al desplazar.

`AnchorContent` conserva el punto de lectura cuando se añade contenido arriba, como al cargar mensajes antiguos de un chat.

## Bordes

Cada plataforma mantiene su efecto de borde: un rebote elástico en macOS e iOS, un estiramiento en Android y una parada en Windows y Linux.
