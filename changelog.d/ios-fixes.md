### Added

- Add `HeaderSymbol.Badge` for red text and empty-text dot badges on iOS header bar buttons. (#5446, #5447 by @oneo-me)

### Changed

- Breaking: Change `nsgotest.ScreenConfig.RightSymbols` from `string` to `[]core.HeaderSymbol`. (#5446, #5447 by @oneo-me)

### Fixed

- Reconcile docked iOS keyboard insets with `UIKeyboardLayoutGuide` across completions and resizes. (#5446, #5447 by @oneo-me)
- Preserve the foreground color scheme during iOS background app-switcher snapshots. (#5446, #5447 by @oneo-me)
- Show cancel actions on iOS 26+ iPhone action sheets and cancel plus description headers on Android. (#5446, #5447 by @oneo-me)
- Start standalone iOS windows on the launch screen color until the first view settles. (#5446, #5447 by @oneo-me)
- End and restore iOS speech audio sessions cleanly across interruptions, route changes, and timeouts. (#5446, #5447 by @oneo-me)
- Hand horizontal drags past a nested iOS scroll view's edge to an enclosing horizontal pager. (#5446, #5447 by @oneo-me)
