---
title: "Ejemplo: una app de tareas"
description: Crea una pequeña app de tareas con señales, una lista y una prueba.
group: Primeros pasos
order: 11
---

Crea una app de tareas: añade elementos, márcalos como hechos y bórralos. Unos diez minutos, después de la [configuración](../getting-started.md).

## Crear la app

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Escribir la app

Sustituye `app.go` por:

```go program height=480
package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type todo struct {
	id   int
	text string
	done bool
}

func main() { nsgo.Run(Root) }

func Root(cx *core.Scope) core.Node {
	items := core.NewSignalFunc(cx, []todo{}, nil)
	draft := core.NewSignal(cx, "")
	nextID := core.NewSignal(cx, 1)
	colors := ui.ColorsOf(cx)

	add := func() {
		text := strings.TrimSpace(draft.Get())
		if text == "" {
			return
		}
		id := nextID.Get()
		nextID.Set(id + 1)
		items.Update(func(list []todo) []todo {
			return append(list, todo{id: id, text: text})
		})
		draft.Set("")
	}
	setDone := func(id int, done bool) {
		items.Update(func(list []todo) []todo {
			next := append([]todo(nil), list...)
			for i := range next {
				if next[i].id == id {
					next[i].done = done
				}
			}
			return next
		})
	}
	remove := func(id int) {
		items.Update(func(list []todo) []todo {
			out := list[:0:0]
			for _, it := range list {
				if it.id != id {
					out = append(out, it)
				}
			}
			return out
		})
	}
	left := func() int {
		n := 0
		for _, it := range items.Get() {
			if !it.done {
				n++
			}
		}
		return n
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, Padding: core.All(24), PaddingEnv: core.EnvAll(core.EnvSafeArea), Gap: 16},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			ui.Text("Todos", 28, ui.Bold, colors.Text),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
				ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "What needs doing?",
					OnSubmit: func(string) { add() }, TestID: "draft", Style: core.Style{FlexGrow: 1}},
				ui.Button{Text: "Add", Icon: lucide.Plus, OnPress: add, TestID: "add"},
			}},
			ui.Textf(func() string { return fmt.Sprintf("%d left", left()) }, 13, ui.Regular, colors.Muted),
			core.List{
				Count:         func() int { return len(items.Get()) },
				Key:           func(i int) any { return items.Get()[i].id },
				EstimatedSize: 44,
				Style:         core.Style{FlexGrow: 1},
				Empty:         ui.Text("Nothing yet. Add one above.", 13, ui.Regular, colors.Muted),
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					current := func() todo { return items.Get()[row.Index()] }
					return core.View{
						TestIDFunc: func() string { return fmt.Sprintf("todo-%d", current().id) },
						Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(8, 0)},
						Children: []core.Node{
							ui.Checkbox{
								Checked:  func() bool { return current().done },
								OnChange: func(done bool) { setDone(current().id, done) },
								TextFunc: func() string { return current().text },
								Style:    core.Style{FlexGrow: 1},
							},
							ui.IconButton{Icon: lucide.Trash, Label: "Delete", Variant: ui.IconButtonGhost,
								OnPress: func() { remove(current().id) }},
						},
					}
				},
			},
		},
	}
}
```

Guarda y la app se reinicia. Escribe una tarea, pulsa **Add** y márcala.

## Cómo funciona

- **Las señales guardan el estado.** `items`, `draft` y `nextID` son señales. Cuando una cambia, solo se actualiza lo que la lee. Un slice necesita `core.NewSignalFunc`, porque `core.NewSignal` compara con `==`.
- Al añadir o quitar tareas, `Key` identifica cada una por su `id`.
- **Las vistas se colocan con flexbox.** La `core.View` raíz llena la ventana con `FlexGrow: 1`; la fila de entrada usa `Direction: core.Row`.
- **La entrada es controlada.** `draft.Get` es su valor y `draft.Set` recibe cada cambio. `OnSubmit` añade la tarea al pulsar Retorno.
- `core.List` reutiliza las celdas. El texto, la marca, el ID de prueba y las acciones consultan la tarea actual mediante `current()`. Si la lista está vacía, se muestra `Empty`.
- **`ui` da la apariencia.** Sus controles siguen el tema, claro u oscuro. `ui.ColorsOf(cx)` da los mismos colores para lo que la app dibuja por sí misma.

## Probarla

Sustituye `app_test.go` por:

```go
package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestAddCompleteAndDelete(t *testing.T) {
	app := nsgotest.Start(t, Root)
	app.Find("text:Nothing yet. Add one above.")
	for i, task := range []string{"Buy milk", "Buy tea"} {
		app.Type("id:draft", task)
		app.Press("id:add")
		row := fmt.Sprintf("id:todo-%d >> ", i+1)
		app.WaitFor(row+"text:"+task, time.Second)
		app.Press(row + "role:checkbox")
		app.WaitFor("text:0 left", time.Second)
		app.Press(row + "role:button Delete")
		app.WaitFor("text:Nothing yet. Add one above.", time.Second)
	}
}
```

```sh
nsgo test
```

La prueba ejecuta la app sin ventana, encuentra elementos por texto o ID de prueba y actúa como un usuario. `nsgo test -target ios_simulator` la ejecuta en el simulador.

## Publicarla

```sh
nsgo build
```

Compila una versión para cada objetivo de `nsgo.yaml`, en `dist/`. Consulta [Compilación](../building/index.md) para instaladores, firma y tiendas.

## Siguiente

- [Una app de notas](notes.md) y [repositorios populares de GitHub](repos.md): dos apps más.
- [Componentes y estado](../components.md), [diseño](../layout.md) y [estilos](../styles.md).
- [Pruebas](../testing.md).
