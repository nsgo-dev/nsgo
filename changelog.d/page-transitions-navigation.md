### Added

- Slide pushed stack pages in over the page underneath on every target besides iOS, as UIKit does there. (#5141)

### Changed

- Cross-fade a pushed `ScreenFade` or `ScreenShared` page with the page underneath outside iOS. (#5141)

### Fixed

- Pair `MatchID` views in a layout animation only within one window, modal or overlay. (#5141)
- Stop `base.Nav` notifying route readers when a pop or removal takes no route away. (#5141)
