### Added

- Copy secrets with `cx.SetClipboard(text, core.ClipboardOptions{Sensitive: true, Expire: time.Minute})`: a sensitive write stays out of clipboard history, managers and other devices on iOS, macOS, Android, Windows, Linux and HarmonyOS, and an expiring one empties the clipboard afterwards if it still holds the text; `nsgotest` reports the mark in `App.ClipboardSensitive`.

### Breaking

- `core.Scope.SetClipboard` takes optional `core.ClipboardOptions` after its text, so a method value of it is no longer a `func(string)`: calls stay as they are, and code that stored `cx.SetClipboard` as a `func(string)` wraps it instead:

  ```go
  copy := func(text string) { cx.SetClipboard(text) }
  ```
