### Changed

- Halve the blur of drop shadows on the web, so `core.DropShadow`'s blur is a radius as everywhere else. (#5893 by @oneo-me)

### Fixed

- Blur pictures by their whole `BlurRadius` on Windows and Linux, as on the web, without enlarging them on Linux. (#5893 by @oneo-me)
- Blur pictures on macOS and iOS in the colors other platforms blur them in, not in linear light. (#5893 by @oneo-me)
- Keep a mask's edge sharp over filtered views on Windows and Linux. (#5893 by @oneo-me)
- Apply conic masks, and cut shadows outside a mask, on Windows. (#5893 by @oneo-me)
- Draw `ShadowColor` under views without a fill and boxes with different or continuous corners on Windows. (#5893 by @oneo-me)
- Cast `ShadowColor` from the content of views without a fill on the web. (#5893 by @oneo-me)
- Keep a `TintColor`'s opacity on Windows and Linux. (#5893 by @oneo-me)
