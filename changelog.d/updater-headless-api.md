### Breaking

- `updater.Download` and `updater.Install` take the `updater.Update` that the new `updater.Find` answers and keep the downloaded package themselves, reporting progress through `updater.Status` instead of a callback, and `updater.DownloadProgress` is gone (#4710 by @oneo-me): replace a download to a directory and an install of its path with

  ```go
  updater.Find(cx, false, func(u updater.Update) {
  	updater.Download(cx, u, func(err error) {
  		if err == nil {
  			updater.Install(cx, nil)
  		}
  	})
  })
  ```
- `updater.SetPolicy` moves into the runtime configuration (#4710 by @oneo-me): replace `updater.SetPolicy(policy)` with `updater.Configure(updater.Config{Policy: policy})`.
- `core.InstallUpdateInBackground`, the core's part of the updater's alerts, splits into `core.DownloadUpdateInBackground`, which stages the package, and `core.InstallStagedUpdate` (#4710 by @oneo-me).

### Added

- `updater.Find`, `Download`, `Install` and `InstallOnQuit` check for, download and apply updates without NSGo's alerts, for apps with their own update UI, and `updater.Check` is built on them; `updater.Update` carries the release found and every release since the running one with its notes, and `updater.PhaseReady` says a downloaded update waits to be installed (#4710 by @oneo-me).
- `updater.SetAutomaticDownloads` and `updates.automatic_downloads` work on Linux and Android: a check in the background downloads a new version without asking, which Linux installs as the app quits and Android offers once downloaded (#4710 by @oneo-me).
- `updater.Configure` sets the running version, the release manifest and one per release channel, the keys, the mirrors, which channels take which, the target, the schedule and the update policy at run time, in place of `nsgo.yaml`'s, so an app built with a plain `go build` or Nix updates itself (#4710 by @oneo-me).
