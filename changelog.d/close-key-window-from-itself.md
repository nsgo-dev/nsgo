### Fixed

- Close a window on macOS that closes itself while it is key, such as from an `OnKey("escape", ...)` handler calling `desktop.CloseWindow`, instead of leaving it on screen for good, and apply batches queued while a batch applies on macOS, Windows and Linux rather than leaving them waiting (#2767 by @oneo-me, reported in #2746 by @jiaz).
