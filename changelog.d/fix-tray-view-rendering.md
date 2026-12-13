### Fixed

- Draw `core.Icon` (SVG) and canvas nodes inside Linux tray views (`desktop.TrayOptions.View`) instead of skipping them as unmapped (#4419 by @oneo-me).
- Report the appearance of the bar a tray view sits in via `cx.Dark()` — `SystemUsesLightTheme` for the Windows taskbar, the status bar button's `effectiveAppearance` on macOS, and the panel/top-bar appearance on Linux (always dark on GNOME/Unity and following `plasmarc` on KDE Plasma) — unaffected by `Scope.SetAppearance` (#4419 by @oneo-me).
