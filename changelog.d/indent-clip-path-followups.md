### Fixed

- Keep `TextIndent` out of underlines, span backgrounds, line bounds and link presses on Windows. (#5131)
- Measure centered text on Linux without the `TextIndent` Pango leaves out of it. (#5131)
- Indent only after paragraph separators on Apple, not after U+2028 or NEL. (#5131)
- Cut presses away by every rounded corner of a clip path on Android, even past the box's middle. (#5131)
- Hit-test the clip path a transition shows on macOS and iOS, not the one it ends at. (#5131)
- Move blur filters with Tailwind's `transition` and filters and clip paths with `transition-all`. (#5131)
