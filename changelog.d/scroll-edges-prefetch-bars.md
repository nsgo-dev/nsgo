### Added

- Add `ScrollBehavior.FadingEdge` to fade scrolled content only at edges with more content beyond them. (#5403, #5404 by @oneo-me)
- Add `List.OnPrefetch` to report upcoming rows ahead of the render window in the direction of travel. (#5403, #5404 by @oneo-me)
- Add `List.OnContentSizeChange` to report committed measured list content sizes without scrolling. (#5403, #5404 by @oneo-me)

### Changed

- Cap `List` overscan at 1,000 points per side so tall desktop viewports mount fewer off-screen rows. (#5403, #5404 by @oneo-me)

### Fixed

- Pin built-in scroll bars to the viewport in 2D across overscroll and `ContentInset`, excluding zooming scroll views. (#5403, #5404 by @oneo-me)
- Show the default arrow cursor over a grabbable scroll bar thumb and while dragging it on desktops and the web. (#5403, #5404 by @oneo-me)
- Keep `base.Scrollbar` visible instead of hiding immediately when `ScrollbarMotion.Idle` overflows duration limits. (#5403, #5404 by @oneo-me)
