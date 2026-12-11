### Added

- Copy secrets with `cx.SetClipboard(text, core.ClipboardOptions{Sensitive: true, Expire: time.Minute})`: a sensitive write stays out of clipboard history, managers and other devices on iOS, macOS, Android, Windows and Linux, and an expiring one empties the clipboard afterwards if it still holds the text; the app's next copy, of the same text too, cancels the expiry, and on Android an expiry that falls while the app is in the background empties the clipboard when it returns to the foreground; `nsgotest` reports the mark in `App.ClipboardSensitive` (#4142 by @houko).

### Breaking

- `core.Scope.SetClipboard` takes optional `core.ClipboardOptions` after its text (#4142 by @houko), so a method value of it is no longer a `func(string)`: calls stay as they are, and code that stored `cx.SetClipboard` as a `func(string)` wraps it instead:

  ```go
  copy := func(text string) { cx.SetClipboard(text) }
  ```
