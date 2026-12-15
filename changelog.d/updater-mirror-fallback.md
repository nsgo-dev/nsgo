### Breaking

- `core.UpdateCheck` drops `Signature` and `Key`, as Linux and Android now verify a package by the size and SHA-256 the signed release manifest lists, and a package downloads only with both (#4709 by @oneo-me): set `SHA256` and `Size` on an `UpdateCheck` you build yourself, and `Sources` to read it from mirrors before `Download`.

### Added

- Linux and direct Android builds read the release's signed `nsgo-update.yaml` instead of their appcast, verify it with `updates.key`, hybrid keys included, refuse a manifest older than one they accepted, and check each package by the size and SHA-256 it lists (#4709 by @oneo-me).
- `updates.mirrors` in `nsgo.yaml` lists https URL prefixes, tried in order before the origin for the manifest and its packages, the one that served last first, within one deadline, with downloads resuming from another source; `updater.SetMirrors` replaces them at run time, `updater.Mirrors` reports them, and `nsgotest.UpdaterMirrors` sets them in tests (#4709 by @oneo-me).
- `updater/updatehttp.Use` has the updater read manifests and packages through the app's own `*http.Client`, such as one through a proxy, so Linux needs no libsoup 3 for updates; only apps that import it link `net/http` (#4709 by @oneo-me).
