# Proposal: a minimal constructor helper layer for `core` and `ui`

Status: paper design only. No production code in this change; all signatures below are additive and backward compatible.

## Goal

Make the common "one container, a few children, one signal-bound text" shape read like ordinary Go without introducing a second component system or a builder DSL:

- variadic children for the minimal container;
- direct binding of a `*core.Signal[T]` to a formatted text line;
- keep existing struct literals and `X`/`XFunc` props as the general API.

This proposal is deliberately small. It adds three exported symbols and does not change any existing type, field or function.

## Current API and real usage

Relevant existing APIs:

- `core.View` is a struct with optional `Class`, `Style`, `StyleFunc`, event, accessibility and layout fields, plus `Children []Node`. `core.Group` is `[]Node` and is not a container view.
- `ui.Text(content string, size core.Points, weight core.FontWeight, c func() core.Color) core.Text`.
- `ui.Textf(fn func() string, size core.Points, weight core.FontWeight, c func() core.Color) core.Text`.
- `ui.Button` is a struct whose common fields are `Text string`, `TextFunc func() string`, `Variant ButtonVariant`, `OnPress func()` and other optional fields. Its `Render` returns a `base.Button`, so a value literal is already a complete node.
- `core.NewSignal(cx, v)` returns `*core.Signal[T]`; `Signal.Get` is already a method value usable as a `func() T` prop (for example `Expanded: open.Get`). There were 376 such direct `.Get` uses in the gallery's non-test files.

Frequency in the gallery's 105 non-test `.go` files (brace-matched literal counting):

| Shape | Count / detail |
| --- | ---: |
| `core.View{...}` literals | 958 |
| `View` with `Style` | 703 |
| `View` with `StyleFunc` | 388 |
| `View` with `Children` | 812 (692 with a `Children: []core.Node{...}` literal) |
| `View` containing only `Style` + `Children` | 486 (50.7%) |
| `View` containing only `StyleFunc` + `Children` | 141 |
| `View` containing only `Children` | 15 |
| `View` literals using `Class` | 0 (classes appear in other components and in docs/README) |
| `core.Text{...}` literals | 350 |
| `ui.Text(...)` calls | 183 |
| `ui.Textf(...)` calls | 76 (58 spell out a `func() string {` closure) |
| `ui.Button{...}` literals | 158 |
| `ui.Button` with `Text` + `OnPress` | 154 |
| `ui.Button` with `Variant` | 112 (108 have `Variant` + `Text` + `OnPress`) |
| `ui.Button` with exactly `Text` + `OnPress` only | 18 (11.4%) |
| `ui.Button` with `TestID` / `Icon` / `Disabled` / `Size` | 39 / 17 / 14 / 48 |
| `ui.HStack{...}` literals | 10 |

The audit supports only the smallest helpers: the dominant container shape is a plain view with children, and the dominant reactive text closure is a single signal interpolated into a format string. Buttons are usually configured with `Variant` (and often other fields), so a two-argument button constructor would cover only 11% of real buttons and would create a competing way to configure the rest.

## Proposed helpers

### 1. `core.Box` — variadic children for the class-only container

```go
// Box is a View with class and children.
func Box(class string, children ...Node) View {
	return View{Class: class, Children: children}
}
```

Replaces:

```go
core.View{Class: "gap-3 p-6", Children: []core.Node{
    childA,
    childB,
}}
```

with:

```go
core.Box("gap-3 p-6",
    childA,
    childB,
)
```

This targets README/docs examples that use Tailwind `Class`. It is not the dominant gallery shape (gallery views mostly use `Style`), so it is intentionally only the minimal class-only form. Any other `View` field (`Style`, `StyleFunc`, `OnPress`, `TestID`, `Role`, ...) stays a struct literal.

### 2. `Style.Box` — variadic children for the style-only container

```go
// Box is a View with s as its style and children.
func (s Style) Box(children ...Node) View {
	return View{Style: s, Children: children}
}
```

Replaces:

```go
core.View{Style: core.Style{AlignItems: core.AlignEnd}, Children: []core.Node{
    childA,
    childB,
}}
```

with:

```go
core.Style{AlignItems: core.AlignEnd}.Box(
    childA,
    childB,
)
```

This covers the 486 pure `Style` + `Children` literals. `StyleFunc` is not a `Style`, so the 141 `StyleFunc`-only views and 64 mixed `Style` + `StyleFunc` views keep their struct literals; adding a second constructor for them would multiply the API. A value receiver matches `Style.Merge`'s existing convention.

### 3. `ui.TextSignal` — a text line bound to one signal with a format string

```go
// TextSignal is a line whose content is format applied to s's value,
// following s as it changes.
func TextSignal[T any](s *core.Signal[T], format string, size core.Points,
	weight core.FontWeight, c func() core.Color) core.Text {
	return Textf(func() string {
		return fmt.Sprintf(format, s.Get())
	}, size, weight, c)
}
```

`T` is inferred from a `*core.Signal[T]` argument (for example `*core.Signal[int]`), so the call site writes no type argument. The returned `core.Text` keeps `Textf`'s typography, color and reactive behavior: `s.Get()` is read inside the content effect and updates the text when the signal changes.

Replaces:

```go
ui.Textf(func() string {
    return fmt.Sprintf("Clicks: %d", count.Get())
}, 20, ui.Semibold, ui.ColorsOf(cx).Text)
```

with:

```go
ui.TextSignal(count, "Clicks: %d", 20, ui.Semibold, ui.ColorsOf(cx).Text)
```

It covers one signal formatted by one `fmt` format string. Derived expressions, multiple signals, locale/plural logic and calls that need more than one value argument stay on `ui.Textf(func() string { ... })`. A separate `TextSignal` with an implicit `%v` format is not proposed; callers choose the format explicitly.

## README rewrite (paper)

Old block in `README.md` (19 lines including imports; `Root` body 5 lines, 291 characters, longest line 115 characters, 2 closure expressions, imports `fmt`):

```go
package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Class: "gap-3 p-6", Children: []core.Node{
		ui.Textf(func() string { return fmt.Sprintf("Clicks: %d", count.Get()) }, 20, ui.Semibold, ui.ColorsOf(cx).Text),
		ui.Button{Text: "Click me", OnPress: func() { count.Set(count.Get() + 1) }},
	}}
}

func main() { nsgo.Run(Root) }
```

New block with the helpers (17 lines including imports; `Root` body 5 lines, 220 characters, longest line 78 characters, 1 closure expression, no `fmt` import):

```go
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.Box("gap-3 p-6",
		ui.TextSignal(count, "Clicks: %d", 20, ui.Semibold, ui.ColorsOf(cx).Text),
		ui.Button{Text: "Click me", OnPress: func() { count.Set(count.Get() + 1) }},
	)
}

func main() { nsgo.Run(Root) }
```

Line count is the same inside `Root` (5 lines before and after), but the total example drops the `fmt` import and two lines, the longest line shrinks from 115 to 78 characters, and the signal-read/format closure disappears from the call site. The remaining `ui.Button` literal is a deliberate exclusion (see below). `core.Box` removes the `Children: []core.Node{` type noise and the doubled closing braces.

## Gallery rewrite (paper)

Real fragment from `examples/gallery/lists.go` (the refresh counter in the Lists pull-to-refresh demo, around lines 442–445):

Old:

```go
core.View{Style: core.Style{AlignItems: core.AlignEnd}, Children: []core.Node{
	ui.Textf(func() string { return itoa(refreshed.Get()) }, 28, ui.Semibold, colors.Text),
	ui.Text("refreshes", 12, ui.Regular, colors.Faint),
}},
```

New:

```go
core.Style{AlignItems: core.AlignEnd}.Box(
	ui.TextSignal(refreshed, "%d", 28, ui.Semibold, colors.Text),
	ui.Text("refreshes", 12, ui.Regular, colors.Faint),
),
```

Both are 4 lines (in the surrounding indentation), 236 → 173 characters (−27%), longest line 91 → 65 characters, and the explicit `func() string` closure goes from 1 to 0. `refreshed` is `*core.Signal[int]`; `fmt.Sprintf("%d", refreshed.Get())` produces the same decimal text as `strconv.Itoa(refreshed.Get())` for the gallery's counter. Static `ui.Text`, `ui.Icon`, `StyleFunc` views, `TestID` views and non-trivial expressions (`tr.ImagesLoaded() + ...`, tabs, show/switch expressions) remain unchanged.

## Risks and constraints

1. **API surface growth.** Three new symbols are small but permanent: `core.Box`, `(core.Style).Box`, and `ui.TextSignal`. Each needs doc comments, public docs/skill updates, a changelog fragment, and the usual API-stability checks when implemented. Do not extend this pattern into constructors for the 170 component structs or for every `core.View` field.
2. **Two ways to write the simplest view/text.** `Box`/`TextSignal` must be positioned as shortcuts for the narrow minimal shape, not replacements for literals. Keep the rule explicit in doc comments and public docs:
   - `core.Box` only when the view has `Class` and children and no other props;
   - `Style.Box` only when the view has a static `Style` and children and no `StyleFunc`/event/accessibility/test props;
   - `ui.TextSignal` only when the content is one signal plus one `fmt` format; otherwise use `ui.Textf`/`ui.Text`.
   Existing code and examples remain valid, but mixed styles in one codebase should be avoided by documenting when to use each form.
3. **Generics and format checking.** `TextSignal[T any]` infers `T` only from `*core.Signal[T]`; it does not bind a derived `func() T`, an interface-typed variable without explicit instantiation, or multiple signals. Because `T` is generic inside the helper, Go's printf vet check cannot verify that `format` matches `T` (for example `%d` with a string signal compiles and fails at run time with `%!d(string=...)`). Keep `format` as a required argument and document that it must contain exactly the verbs for that one value; derived formatting keeps `Textf`, where the call site is statically typed and vet can check `fmt.Sprintf`.
4. **Naming consistency.** `ui.Text` / `ui.Textf` establish a `Text...` prefix, so `TextSignal` is discoverable; `ColorsOf`/`FinOf`/`TintsOf` use `Of` for theme lookups, not constructors, so `TextOf` would be ambiguous. `Box` matches the existing prose's "box" for a styled view and reads as a noun beside `core.Style`; there is no existing exported `Box` type in `core` (only `BoxShadow`), and `Style.Box` parallels `Style.Merge`. `core.Box` cannot be named `View` because `View` is already the type in the same package. These names should be frozen before release; renaming later would be a breaking change.
5. **Performance and implementation details.** `core.Box` returns `View` by value, just as a literal does; the variadic slice has the same allocation/escape behavior as `[]core.Node{...}` in the common call. `Style.Box` has a value receiver, copying the 1,408-byte `Style` like `Style.Merge`; the compiler can inline the one-line body, but a benchmark of `Style.Box` versus a literal should be added before committing the implementation if the hot path matters. `TextSignal` adds one closure over `Textf`, identical to hand-written `Textf` closures today; no new reactive effect or extra subscription is introduced. `fmt` becomes an import of `ui/style.go`.
6. **No breaking change, but docs drift.** Existing examples and all callers compile unchanged. When implemented, update `docs/public/en/ui/text.md` (and translations/public docs that show `Textf` closures), the `nsgo` skill if it mentions these patterns, and `examples/gallery` only where it genuinely reads better; do not migrate the gallery wholesale in the helper change.

## Explicitly excluded

- **`ui.NewButton` / button constructors.** Only 18 of 158 gallery button literals use exactly `Text` + `OnPress`; 112 use `Variant` and 108 use `Variant` + `Text` + `OnPress`. A two-argument constructor would cover 11% and leave the majority on literals. Adding `Variant` or optional fields would require positional variants or functional options, which `docs/architecture/reactive-props.md` explicitly rejects (struct literals and `X`/`XFunc` stay the convention). `ui.Button{Text: ..., OnPress: ...}` is already concise and idiomatic Go. No button helper is worth adding in this layer.
- **Functional options, builders, `Value[T]`/`Prop[T]`, `NewX` constructors for all `base`/`ui` components.** Already rejected by `docs/architecture/reactive-props.md` and the NSH/Go departures in `docs/architecture/nsh.md`: Go struct literals are the intended API and `X`/`XFunc` twins preserve merge/replace semantics.
- **`Box` variants for `StyleFunc`, `OnPress`, `TestID`, accessibility, etc.** There are 141 pure `StyleFunc` + `Children` views and many mixed views; adding `BoxFunc`/`ActionBox` would recreate the component struct field-by-field in function form. Keep only the two minimal `Box` forms.
- **Layout helpers (`VStack`, `Row`, `Column`, `Gap`, etc.).** `ui.HStack` exists as a struct but is used only 10 times; the gallery uses `core.Style{Direction, Gap, ...}` directly (703 styled views). A layout DSL would compete with `core.Style` and `ui.HStack` rather than shrink the API.
- **`Signal.Inc`/`Add`/numeric convenience methods and `TextSignal` variants for derived/plural/localized strings.** Signal arithmetic is already `Update(func(n int) int { ... })` at the call site; arbitrary expressions, localization and multiple signals remain `ui.Textf`. A format-defaulting `TextSignal` (`%v` implicitly) is also excluded: it hides formatting behavior and adds a second name for little gain.
- **`core.Derived`/string-mapping wrapper around signals.** A generic derived string helper would overlap `Textf` and signal method values, and would add another reactive abstraction with no measured need.

## Minimal implementation checklist (when approved later)

1. Add the three functions/methods with doc comments and tests: value formatting and reactive updates for `TextSignal`; child order and empty-children behavior for both `Box` forms.
2. Update README (and its translations) only after the helpers exist; keep old literals valid.
3. Add the public docs and changelog fragment; no breaking-change entry.
4. Re-run the gallery usage count after any wider migration try; keep the helper set at these three symbols unless measured usage warrants more.
