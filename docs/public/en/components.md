---
title: Components and state
description: Elements, components, signals and styles.
group: Core concepts
order: 20
---

## Elements

The screen is a tree of elements, which are plain Go structs. `core` has the primitives, such as `View`, `Text`, `Image`, `Scroll` and `Input`. `ui` has the styled controls, such as `Button` and `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Other elements show [web pages, video and the camera](web-views.md).

## Components

A component is a function that takes a scope and returns an element. It runs **once**; signals drive what changes later.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

A component with props is a type with a `Render` method:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signals

A signal holds a value. A function that reads it, such as `ContentFunc`, reruns when it changes, and only that part of the screen updates.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

For a list, `core.NewCollection` keeps each item in its own signal, so changing one item updates one row:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

More state built on signals:

- `core.NewSelector`: which key is selected, updating only the rows that change.
- `core.NewHistory`: a value with undo and redo.
- `core.NewPersisted`: a value saved in the app's storage.
- `core.From`: a value from outside, such as a subscription on another goroutine.

`cx.Batch` groups writes so downstream effects run once each after the batch finishes. Batching defers flushes; it does not roll back `Signal.Set` calls executed before a panic. If a handler or effect panics partway through updating several signals, writes made before the panic stay committed and surviving subscribers still flush. For coupled state transitions, compute and validate the next values before committing writes, or keep coupled fields in a single signal. When isolating failures with `core.Catch`, keep boundary-local state inside `Try` so disposal discards it on panic, or reset shared signals in `Fallback` before calling `reset`.

`cx.Cleanup(fn)` runs `fn` when the current owner is disposed or before it runs again. Once final disposal starts, new cleanups on that owner run immediately, new child scopes are already disposed and new effects never run. To start work that must outlive it, use `Run` on a separate live scope.

## Memos and Watch

`core.NewMemo` caches a derived value and notifies downstream readers only when its result changes (`core.NewMemoFunc` takes a custom equality function). Memos compute lazily on first read and auto-sleep while unobserved, so unused memos do no work on upstream writes:

```go
total := core.NewMemo(cx, func() int { return price.Get() * qty.Get() })

core.Text{ContentFunc: func() string { return fmt.Sprintf("Total: $%d", total.Get()) }}
```

`core.NewLinkedSignal` (`core.NewLinkedSignalFunc` with a custom equality function) is a memo you can also set: it follows its function, a `Set` or `Update` holds until the function's sources change, and then the function's value replaces it. Use it for a value seeded from another that the user edits, instead of an effect copying one signal into another:

```go
// The selection resets to the first item whenever the list changes.
selected := core.NewLinkedSignal(cx, func() string { return items.Get()[0] })

core.Text{ContentFunc: selected.Get}

// In a row's OnPress: selected.Set(item)
```

Use `core.Watch` (`core.WatchFunc` with a custom equality function) for side effects driven by reactive state. Its `compute` function runs tracked and deduplicates its result; whenever the result changes, `apply` runs untracked after render bindings settle, with its own cleanup scope that runs before the next `apply` and when `stop` or the enclosing scope is disposed. While `compute` is suspended on a pending async read, `apply` is skipped until it resolves:

```go
stop := core.Watch(cx,
	func() string { return selectedID.Get() },
	func(id string) {
		cx.Cleanup(func() { log.Printf("leaving %s", id) })
		log.Printf("selected %s", id)
	},
)
```

## Goroutines and Scope.Post

The reactive graph belongs to the engine goroutine and does not lock. Reading or writing a `core.Signal`, `core.Memo`, `core.AsyncMemo`, `core.AsyncTransition`, `core.Collection`, `core.Scope`, `core.Tree` or `core.Ref` from another goroutine is a data race; development and test builds check ownership and panic with a `Scope.Post` diagnostic.

Only these `core` APIs are safe to call off the engine goroutine:

- `Scope.Post`: schedules a callback on the engine goroutine under that scope in one batch, skipping it if the scope is disposed first.
- `Scope.Disposed`: reports whether the scope has been disposed.
- The `context.Context` returned by `Scope.Context()` (call `cx.Context()` on the engine goroutine before spawning the worker).
- The `stop` function returned by `Scope.AfterFunc`.

Capture plain Go value snapshots (`GetUntracked`) and a context on the engine goroutine before spawning background work, then post results back through `cx.Post`:

```go
func startSearch(cx *core.Scope, query *core.Signal[string], results *core.Signal[[]string]) {
	q := query.GetUntracked()
	var ctx context.Context
	cx.Run(func() { ctx = cx.Context() })
	go func() {
		items, err := fetchItems(ctx, q)
		if err != nil || cx.Disposed() {
			return
		}
		cx.Post(func() { results.Set(items) })
	}()
}
```

### Context and timers inside `Dynamic` or `Show`

`Scope.Context()` and `Scope.AfterFunc` attach to the **running owner**, not to the `cx` receiver — just as `Key.Use` does below. Inside an `Effect`, that cancels stale work when the effect reruns. Inside an event handler on a view built by `core.Dynamic` or `core.Show`, however, the running owner is that branch's per-run scope, even when the closure captured an outer page scope `cx`. If the handler writes a signal that reruns the `Dynamic` (such as `loading.Set(true)`), the old branch scope is disposed immediately, cancelling a context from `cx.Context()` before the worker finishes and stopping timers armed with `cx.AfterFunc`.

Tie background work or timers to the outer scope by switching owners with `cx.Run` (as `startSearch` does above), or capture `pageCtx := cx.Context()` once while building the outer scope outside the `Dynamic`:

```go
func SearchPage(cx *core.Scope) core.Node {
	loading := core.NewSignal(cx, false)
	query := core.NewSignal(cx, "")
	results := core.NewSignalFunc[[]string](cx, nil, nil)
	return core.Dynamic(func(*core.Scope) core.Node {
		_ = loading.Get()
		return ui.Button{
			Text: "Search",
			OnPress: func() {
				startSearch(cx, query, results) // uses cx.Run so ctx survives the Dynamic rerun
				cx.Run(func() {
					cx.AfterFunc(300*time.Millisecond, func() { /* survives the rerun, stops when SearchPage unmounts */ })
				})
				loading.Set(true)
			},
		}
	})
}
```

For request/response loading tied to a reactive source, prefer `core.NewResource` or `core.NewAsyncMemo` ([Networking](networking.md#requests)); for external push streams, use `core.From`.

## Look up a context value

`core.NewKey` makes a context key. `key.Provide(cx, value)` gives the value to the scope running now and everything under it; `key.Use(cx)` returns the nearest value above the scope running now, or above `cx` when none is, else the key's default.

A function handed another scope, such as an extension's, may run while another part of the tree renders. To look up from that scope, call `Use` inside its `Run`:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` tracks no reads: if the key holds a signal, call its `Get` after `Run` returns so the caller updates when it changes.

A node one view makes and another shows, such as a page pushed on a `base.Nav` of nodes, renders under the scope where it shows. Make it with `cx.Carry(node)` to have `Use` under it also find what `cx` provides, for the keys where it shows provides none.

## Styles

`core.Style` follows CSS: flexbox and grid, padding, corners, borders, shadows and more. Elements also take Tailwind classes:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

See [Layout](layout.md) and [Styles and themes](styles.md).

## Desktop apps

`nsgo.Run(Root)` shows one window. A desktop app that opens its own windows, panels and tray icons passes a function of the app instead: see [Windows and panels](windows.md).

## Terminal

`base/terminal` runs a terminal: see [Terminal](terminal.md).
