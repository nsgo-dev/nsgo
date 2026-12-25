### Added

- Read every view as a tree with frames and hidden or clipped flags through `nsgotest`'s `App.LayoutTree`. (#5165)
- Mark the current item of a set with `View.AccessibilityCurrent`, which the web reports as `aria-current`. (#5165)
- Name a span's characters for tests with `Span.TestID`, which `App.Span` and `App.SpanStyle` find first. (#5165)

### Fixed

- Pin a `List`'s sticky cells in headless tests for frames, queries and presses. (#5165)
- Close an open overlay on a right click outside it in headless tests, as desktops and browsers do. (#5165)
- Find an overlay a desktop shows past its window in `nsgotest` queries. (#5165)
- Open a focused field's context menu on Shift+F10 in headless Windows and Linux tests. (#5165)
- Count a quick press in `nsgotest` as a double click only within 4 points of the last one. (#5165)
- Refuse empty selectors and join a role's name without blank texts in `nsgotest`. (#5165)
