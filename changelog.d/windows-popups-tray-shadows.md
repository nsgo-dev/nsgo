### Changed

- Bake Windows outer box shadows nine-sliced into shared Direct2D bitmaps to cut memory use across cards. (#5444, #5445 by @oneo-me)

### Fixed

- Follow Windows' keyboard cues setting (`SPI_GETKEYBOARDCUES`) for `FocusVisible` rings. (#5444, #5445 by @oneo-me)
- Fall back to a clipboard image on Windows paste when a `CF_HDROP` path is unreadable without duplicating files. (#5444, #5445 by @oneo-me)
- Keep open Windows tray menus current in place on reactive updates and close them on shape change or removal. (#5444, #5445 by @oneo-me)
- Truncate long Windows tray tooltips strictly between Unicode characters without splitting surrogate pairs. (#5444, #5445 by @oneo-me)
- Dismiss a window's overlay popups on Windows when another window activates and layer them only while crossing apps. (#5444, #5445 by @oneo-me)
- Retry recoverable Windows swap-chain setup, resize, draw, and present failures with bounded backoff. (#5444, #5445 by @oneo-me)
