### Changed

- Keep iOS's navigation bar in place while screens push, pop and swipe back, its buttons changing as UIKit's do. (#5972 by @oneo-me)
- Place the header of a stack in an iOS sheet as UIKit does, clear of the sheet's corners. (#5972 by @oneo-me)

### Fixed

- Show no empty glass button on iOS for a `HeaderLeft` or `HeaderRight` with nothing in it. (#5972 by @oneo-me)
- Keep an iOS header's search field in place as it takes focus. (#5972 by @oneo-me)
- Show an iOS `base.SplitView` as soon as it mounts, not at the next change. (#5972 by @oneo-me)
