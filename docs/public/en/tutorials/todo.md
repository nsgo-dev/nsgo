---
title: "Example: A todo app"
description: Build a small todo app with signals, a list and a test.
group: Get started
order: 11
---

Build a todo app: add items, check them off, delete them. About ten minutes, after the [setup](../getting-started.md).

## Create the app

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## Write the app

Replace `app.go` with:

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

Save, and the app restarts. Type a task, press **Add** and check it off.

## How it works

- **Signals hold state.** `items`, `draft` and `nextID` are signals. When one changes, only what reads it updates. A slice needs `core.NewSignalFunc`, as `core.NewSignal` compares with `==`.
- `Key` identifies each task by its `id` when tasks are added or removed.
- **Views lay out as flexbox.** The root `core.View` fills the window with `FlexGrow: 1`; the input row sets `Direction: core.Row`.
- **The input is controlled.** `draft.Get` is its value and `draft.Set` takes each change. `OnSubmit` adds the task on Return.
- `core.List` reuses cells. The text, check mark, test ID and actions all read the current task through `current()`. `Empty` shows when the list is empty.
- **`ui` gives the look.** Its controls follow the theme, light or dark. `ui.ColorsOf(cx)` gives the same colors for what the app draws itself.

## Test it

Replace `app_test.go` with:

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

The test runs the app headless, finds elements by text or test ID, and acts as a user. `nsgo test -target ios_simulator` runs it in the simulator.

## Ship it

```sh
nsgo build
```

This builds a release for each target in `nsgo.yaml`, into `dist/`. See [Building](../building/index.md) for installers, signing and stores.

## Next

- [A notes app](notes.md) and [popular GitHub repositories](repos.md): two more apps.
- [Components and state](../components.md), [layout](../layout.md) and [styles](../styles.md).
- [Testing](../testing.md).
