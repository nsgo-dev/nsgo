### Changed

- Hide the refresh room on `ScrollTo` with an offset of 0 while refreshing on Android. (#6339 by @oneo-me)

### Fixed

- Count only what a drag goes past the top as a pull to refresh on Android, and start the drag once. (#6339 by @oneo-me)
- Report `OnScrollEnd` on Android once a pull to refresh that was let go comes to rest. (#6339 by @oneo-me)
- Keep the content in place and its end in reach as `Refreshing` turns on further down on Android. (#6339 by @oneo-me)
