### Changed

- Direct macOS builds read the release's signed `nsgo-update.yaml` instead of loading Sparkle, and install a newer build signed by the same team from the release's disk image in Go, swapping the app's bundle once it quits (#4711 by @oneo-me).
- The Check for Updates… menu item, `updater.Status`, automatic checks and downloads, channels, phased rollouts, the headless `updater.Find`, `Download`, `Install` and `InstallOnQuit`, and `updater.Configure` work on direct macOS builds as on other targets, though Sparkle's saved preferences do not carry over yet ([#4713](https://github.com/nsgo-dev/nsgo/issues/4713)) (#4711 by @oneo-me).

### Added

- `updater.OriginBundle` reports a macOS app's bundle and whether the app may replace it, and `updater.DefaultPolicy` replaces a writable bundle and offers the release's page for one in a read-only folder, on a disk image or translocated by Gatekeeper, which `updater.Config`'s `Policy` can change (#4711 by @oneo-me).

### Fixed

- A universal macOS app's update checks name the `macos_universal` target its release lists, not one architecture's (#4711 by @oneo-me).
