### Fixed

- Linux and Windows: call `OnPressOutside` for title bar presses, and not for an overlay's child past its frame.
- Windows: call `OnPressOutside` for presses on scroll bars and a video's controls.
- Linux: let scroll views, long presses, `OnPressDown` and context menus keep their presses in a window drag region.
- Windows: let a web view in a window drag region take its presses instead of moving the window.
