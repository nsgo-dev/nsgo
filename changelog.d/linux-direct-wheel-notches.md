### Added

- Add `core.View.WheelNotchesOnly` so `OnWheel` takes mouse wheel notches and leaves touchpad scrolls native. (#4945)

### Fixed

- Move Linux mouse wheel notches at once, as GTK does, instead of easing each over 300 ms. (#4945)
- Step a terminal's scrollback three lines a wheel notch, scaled by `MouseScrollMultiplier.Discrete`. (#4945)
- Count a wheel notch once in terminal wheel reports and alternate-screen arrows on Linux, Windows, Android and the web. (#4945)
