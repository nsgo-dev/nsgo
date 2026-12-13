---
title: "Esempio: un'app di attività"
description: Costruisci una piccola app di attività con segnali, una lista e un test.
group: Per iniziare
order: 11
---

Costruisci un'app di attività: aggiungere voci, spuntarle, eliminarle. Circa dieci minuti, dopo l'[installazione](../getting-started.md).

## Creare l'app

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Scrivere l'app

Sostituisci `app.go` con:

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

Salva, e l'app si riavvia. Scrivi un'attività, premi **Add** e spuntala.

## Come funziona

- **I segnali tengono lo stato.** `items`, `draft` e `nextID` sono segnali. Quando uno cambia, si aggiorna solo ciò che lo legge. Una slice richiede `core.NewSignalFunc`, perché `core.NewSignal` confronta con `==`.
- Quando aggiungi o rimuovi attività, `Key` identifica ciascuna attività tramite il suo `id`.
- **Le viste si dispongono in flexbox.** La `core.View` radice riempie la finestra con `FlexGrow: 1`; la riga di input imposta `Direction: core.Row`.
- **Il campo è controllato.** `draft.Get` è il suo valore e `draft.Set` riceve ogni modifica. `OnSubmit` aggiunge l'attività con Invio.
- `core.List` riutilizza le celle. Il testo, il segno di spunta, l’ID di test e le azioni leggono l’attività corrente tramite `current()`. Se la lista è vuota, appare `Empty`.
- **`ui` dà l'aspetto.** I suoi controlli seguono il tema, chiaro o scuro. `ui.ColorsOf(cx)` dà gli stessi colori per ciò che l'app disegna da sé.

## Testarla

Sostituisci `app_test.go` con:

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

Il test esegue l'app senza finestra, trova gli elementi per testo o ID di test e agisce come un utente. `nsgo test -target ios_simulator` lo esegue nel simulatore.

## Rilasciarla

```sh
nsgo build
```

Compila una versione per ogni target di `nsgo.yaml`, in `dist/`. Vedi [Compilazione](../building/index.md) per installer, firma e store.

## Avanti

- [Un'app di note](notes.md) e [repository GitHub popolari](repos.md): altre due app.
- [Componenti e stato](../components.md), [layout](../layout.md) e [stili](../styles.md).
- [Test](../testing.md).
