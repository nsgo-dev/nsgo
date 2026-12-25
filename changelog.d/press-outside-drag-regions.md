### Fixed

- Linux and Windows: call `OnPressOutside` for title bar presses, and not for an overlay's child past its frame.
- Windows: call `OnPressOutside` for presses on scroll bars and a video's controls.
- Linux: let scroll views, long presses, `OnPressDown` and context menus keep their presses in a window drag region.
- Windows: use the same views for window drags, drops, fields and cursors as for presses while opacity animates.
- Windows and Linux: keep drops in a modal that fades in, and its pointer in windows with `WindowPointerPainted`.
- Linux: keep presses from a text field under a modal that fades in, and give them to one under a faded-out view.
- Windows: move the focus into a modal at once while it fades in from opacity 0.
- Windows: let a web view in a window drag region take its presses instead of moving the window.
