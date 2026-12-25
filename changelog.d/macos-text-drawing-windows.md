### Added

- Support `MenuItem.Symbol` to show SF Symbols in native macOS and iOS menus with fallback to `Icon`. (#5769, #5770 by @oneo-me)

### Changed

- Cache banded 8-bit alpha shadow masks for blurred canvas solid fills on macOS and iOS. (#5769, #5770 by @oneo-me)

### Fixed

- Preserve consecutive CJK breaks, fixed line heights, system metrics and taller ellipsis growth on Apple. (#5769, #5770 by @oneo-me)
- Apply inherited `FontSmoothing` to macOS single-line, secure, multiline and placeholder inputs. (#5769, #5770 by @oneo-me)
- Repick hover and cursor after geometry animations settle and show grabbing cursors on macOS pans and presses. (#5769, #5770 by @oneo-me)
- Let macOS overlays above the Dock reach over it and keep Launch Services initial activation intact. (#5769, #5770 by @oneo-me)
- Defer animated `SetBounds` outside mount batches and track pointer drags on non-activating macOS panels. (#5769, #5770 by @oneo-me)
