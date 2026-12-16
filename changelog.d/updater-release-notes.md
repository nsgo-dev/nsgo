### Breaking

- `updater.Status` reports what a check found as structured releases: `State.Available` is the `updater.Release` found, and the new `State.Releases` lists those since the running version, replacing the `Available` and `Notes` strings; a release's `Notes` is now an `updater.Notes`, and `updater.Release` a type of updater's own (#4727 by @oneo-me): replace `updater.Status(cx).Available` with `updater.Status(cx).Available.Version`, and a release's or `State`'s `Notes` with `.Available.Notes.Markdown` or `r.Notes.Markdown`.
- `core.UpdateCheck.Notes` and `core.UpdaterState`'s `Available` and `Notes`, the core's parts of the above, give way to their releases' notes (#4727 by @oneo-me): read `Releases[0]` instead.

### Added

- Release notes in several languages: `nsgo build` and `nsgo sign updates` take `-release-notes LANG=FILE` beside the default notes, long notes go into a file beside `nsgo-update.yaml` that the signed manifest pins, and `nsgo sign feed -keep N` keeps each kept release's notes, so a user several versions behind sees what changed in each (#4727 by @oneo-me).
- `updater.Find` and `updater.Status` give each release's notes as Markdown in the app's language, else the default, and `updater.LoadNotes` reads notes kept in a file on demand; `updater.Check`'s prompt lists the notes of every release since the running one as plain text on Linux, Windows, macOS and Android (#4727 by @oneo-me).

### Fixed

- Alerts on Windows keep their buttons inside a window too short for their message, clipping the message instead (#4727 by @oneo-me).
