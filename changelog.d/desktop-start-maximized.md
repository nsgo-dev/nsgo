### Added

- `desktop.WindowOptions.Maximized` and `nsgo.WindowMaximized()` open a window maximized, zoomed on macOS, without showing it at its size first, and `desktop.SetMaximized` sets the state instead of toggling it (#2816 by @houko).

### Fixed

- `desktop.Maximized` reads true from the first frame of a window opened maximized, instead of false until the platform's first report (#2816 by @houko).
