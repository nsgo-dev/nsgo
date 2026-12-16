### Breaking

- Direct macOS bundles no longer carry `Sparkle.framework` or Info.plist's `SU*` keys but `SUPublicEDKey`, which v0.6's Sparkle needs to install the update while `updates.legacy_appcasts` is on, Windows packages no longer carry `WinSparkle.dll`, and `nsgo build` and `nsgo fetch` no longer download either; every direct build updates through NSGo's own updater from `nsgo-update.yaml` (#4713 by @oneo-me): remove any release step that signs, notarizes or caches Sparkle or WinSparkle, and keep publishing the release manifest beside the installers.
- `core.SetUpdaterAutomaticDownloads` and `core.SetUpdaterChannel`, which only Sparkle and WinSparkle answered, are removed (#4713 by @oneo-me): call `updater.SetAutomaticDownloads` and `updater.SetChannel`, which a browser and a mini program's host, keeping no release channels, ignore.

### Added

- The first launch of a direct macOS or Windows build moves the choices Sparkle and WinSparkle kept, automatic checks, automatic downloads and the release channel, into the updater's own preferences (#4713 by @oneo-me).
- `updates.legacy_appcasts`, on by default, keeps writing `appcast-<target>.xml` at the same paths so v0.6 apps update to the new version through Sparkle, WinSparkle and their own reader, and `nsgo publish preflight updates` checks them while it is on; turn it off once your users have moved (#4713 by @oneo-me).

### Changed

- `nsgo publish -store steam` refuses a direct build by the release manifest's URL in its executable, as its packages no longer carry Sparkle or WinSparkle (#4713 by @oneo-me).
