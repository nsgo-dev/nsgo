### Added

- Read Android's dynamic colors (Material You) as Material 3 roles in light and dark through `Env.DynamicColors`, and show a theme in them with `Theme.Dynamic`, which follows a new wallpaper in place; `nsgotest`'s `App.SetDynamicColors` pins them (#4258 by @oneo-me).

### Changed

- Draw Android's `core.SystemSwitch` in the app's palette, its accent or the `switchTrack`, `switchThumb`, `switchTrackOff` and `switchThumbOff` roles, rather than the device's accent, so it matches the app's theme (#4258 by @oneo-me).

### Fixed

- Keep an Android app running, with its state, when the system relaunches its activity for a change it cannot take in place, such as a new wallpaper's colors (#4258 by @oneo-me).
