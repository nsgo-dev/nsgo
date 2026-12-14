### Added

- Report the OS system accent color live through `Env.AccentColor` on Linux (XDG Desktop Portal `org.freedesktop.appearance accent-color` and GNOME 47+ `org.gnome.desktop.interface accent-color`), macOS (`NSColor.controlAccentColor`), and Windows (`AccentColorMenu` / `DWM\AccentColor`), with `nsgotest`'s `App.SetAccentColor` for tests (#4331, #4556 by @oneo-me).

### Changed

- Derive `DefaultTheme`'s accent palette family (accent, hover, pressed, contrast foreground text, focus ring, selection, and `accentFill`) from `Env.AccentColor` when an app sets no theme of its own, keeping default blue when unavailable and leaving explicit app themes untouched (#4331, #4556 by @oneo-me).
- Follow the system accent color for default text selection highlights on Linux and Windows instead of a hard-coded blue (#4331, #4556 by @oneo-me).
