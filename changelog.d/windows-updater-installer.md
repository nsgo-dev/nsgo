### Added

- `windows.portable` in `nsgo.yaml` also releases the Windows executable alone, which updates itself in place, keeping the old one as `.old` until its next launch (#4712 by @oneo-me).
- `updater.Origin` reports on Windows whether NSGo's setup installed the copy (`Manager: "setup"`) or it runs portable (`OriginPortable`), and `updater.SetPolicy` chooses for both; by default a copy in a folder the user cannot write offers the release's page (#4712 by @oneo-me).

### Changed

- Direct Windows builds read the release's signed `nsgo-update.yaml` through `updates.mirrors` instead of WinSparkle's appcast, so release channels apply at once and phased rollouts reach Windows, show download progress in `updater.Status`, and run the setup silently once the app's quit handlers let it quit (#4712 by @oneo-me).
- Upgrading with the Windows setup removes the `WinSparkle.dll` an older version left (#4712 by @oneo-me).
