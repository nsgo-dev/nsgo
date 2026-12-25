### Added

- Support arbitrary `ease-[cubic-bezier(...)]` timing functions and `backdrop-blur-none` in classes. (#5201, #5202 by @oneo-me)

### Fixed

- Reject CSS-invalid sizes, flex factors, aspect ratios, grid tracks, filters, shadows, gradients and `oklch()` hues. (#5201, #5202 by @oneo-me)
- Clamp unit-interval filter utilities above 100% and fix negative `hue-rotate` filter classes. (#5201, #5202 by @oneo-me)
- Parse `hsb()` colors case-insensitively in `base.ColorPicker`. (#5201, #5202 by @oneo-me)
