### Added

- `desktop.Window.NativeHandle` returns a window's or panel's identity on its platform for system APIs NSGo does not wrap, such as capture filters: the `CGWindowID` and `NSWindow` on macOS, the `HWND` on Windows and the XID on X11 (#2827).
