### Changed

- Direct macOS builds check the release's signed `nsgo-update.yaml` through the app's mirrors instead of Sparkle, which they no longer load, and install their update in Go after confirmation: they mount the release's disk image read-only and out of Finder's sight, copy the app beside the running one once its code signature verifies and names the same team, or for an ad hoc app the same bundle ID, and a newer build, and swap the two bundles atomically once the app quits, then reopen it (#4711 by @oneo-me). The Check for Updates… menu item, `updater.Status`, `SetAutomaticChecks`, `SetAutomaticDownloads`, `SetChannel`, phased rollouts, the headless `updater.Find`, `Download`, `Install` and `InstallOnQuit` and `updater.Configure` follow the shared updater; Sparkle's saved preferences do not carry over yet ([#4713](https://github.com/nsgo-dev/nsgo/issues/4713)).

### Added

- `updater.OriginBundle` reports a macOS app's bundle and whether the app may replace it, and `updater.DefaultPolicy` replaces a writable bundle and offers the release's page for one in a read-only folder, on a disk image or translocated by Gatekeeper, which `updater.Config`'s `Policy` can change (#4711 by @oneo-me).

### Fixed

- A universal macOS app's update checks name the `macos_universal` target its release lists, not one architecture's (#4711 by @oneo-me).
