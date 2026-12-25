### Added

- Add `Scope.WatchDirection` in `core`, which reports whether a view lays out right to left. (#5356 by @oneo-me)

### Changed

- Breaking: Count `base.Carousel` slides in tree order when the track runs right to left, as `Index` and `OnChange`. (#5356 by @oneo-me)

### Fixed

- End a held key's change of `base.Slider`, `ColorSlider` and `ColorArea` once, as the key comes up. (#5356 by @oneo-me)
- Run sliders and color controls the way their track lays out, with thumbs at their values right to left. (#5356 by @oneo-me)
- Keep a carousel's slide as its track turns, with its arrows and `ui.Carousel`'s scaling following it. (#5356 by @oneo-me)
- Split `OtpInput`'s cells evenly over its groups, never dropping one. (#5356 by @oneo-me)
