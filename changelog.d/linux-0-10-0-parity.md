### Changed

- Pre-allocate idle GTK view widgets, snap glyphs to device pixels, and reflow multi-font paragraphs on Linux. (#6013, #6014 by @oneo-me)
- Run Linux sound playback and teardown on a dedicated mixer thread with a stuck-call watchdog. (#6013, #6014 by @oneo-me)

### Fixed

- Dispatch menu shortcuts and F11 in app-opened Linux windows and focus Input on border or padding presses. (#6013, #6014 by @oneo-me)
- Report hidden Linux windows accurately and ignore Hyprland's always-maximized toplevel flag. (#6013, #6014 by @oneo-me)
- Size moving Linux images for their destination frame and start the engine before color-scheme reloads. (#6013, #6014 by @oneo-me)
