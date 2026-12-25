### Added

- Add per-side `Decorations` and `NoHighlighting` to `base/diff.DiffView` for custom text and row styling. (#5400, #5401 by @oneo-me)
- Add `base/diff.StatsOf` and `IgnoreWhitespace` to count diff statistics without mounting a view. (#5400, #5401 by @oneo-me)
- Add `core.Text.ContinuesText` and `core.Scroll.Tooltip` for soft-wrapped text selection and scroll tooltips. (#5400, #5401 by @oneo-me)

### Changed

- Make the vertical `core.Scroll` the root element of `base/diff.DiffView` with `EdgeEffects` and `Ref.Scroll()`. (#5400, #5401 by @oneo-me)

### Fixed

- Skip collapsed patch files when scheduling `base/diff.DiffView` highlighting and lex them when expanded. (#5400, #5401 by @oneo-me)
- Preserve trailing spaces at soft-wrapped line breaks when selecting and copying across wrapped rows. (#5400, #5401 by @oneo-me)
