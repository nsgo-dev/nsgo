### Breaking

- Merge `Style.GlassEffect` and `Style.GlassInteractive` into `Style.Glass`, a `core.Glass` whose `Kind` is a `core.GlassKind` (by @oneo-me): replace

  ```go
  core.Style{GlassEffect: core.GlassRegular, GlassInteractive: true}
  ```

  with

  ```go
  core.Style{Glass: core.Glass{Kind: core.GlassRegular, Interactive: true}}
  ```

### Added

- Add `ui.Glass`, a Liquid Glass surface alike on every platform: the system's glass on macOS and iOS 26, NSGo's imitation on Windows and the web, and a rimmed blur elsewhere, with `Variant`, `Interactive` and `Tuning` (by @oneo-me).
- Tune the Liquid Glass imitation on Windows and the web with `Glass.Blur`, `Bezel`, `Refraction` and `Rim` (by @oneo-me).
- Add a Liquid Glass page to the gallery that tunes `ui.Glass` live (by @oneo-me).
