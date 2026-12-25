### Added

- Add `HeaderBackgroundOnScroll` on `base.NavPage` to fade native header backgrounds in on scroll on iOS and Android. (#5762, #5763 by @oneo-me)
- Add `SharedItem.Subject` so Android incoming text shares deliver `Intent.EXTRA_SUBJECT` to `mobile.OnShared`. (#5762, #5763 by @oneo-me)

### Fixed

- Snap Android borders to whole pixels, apply `Mask` and `PointerEvents` to all views, and route covered hit slop. (#5762, #5763 by @oneo-me)
- Keep locale decimal commas on Android numeric keyboards, play click sounds on press, and pass scroll-view taps. (#5762, #5763 by @oneo-me)
- Support Android WebView fullscreen, modal predictive back, variable font weights, and sliding `NavStack` depth. (#5762, #5763 by @oneo-me)
