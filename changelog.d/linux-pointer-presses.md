### Fixed

- Linux: fire `OnPressUp` as a touch scroll takes a press, not when the finger lifts.
- Linux: fire `OnPress` for the primary mouse button only, not the middle, back and forward ones.
- Linux: report the mouse button up after dragging files out of the window or moving it by a drag region.
- Linux: update hovered views and the cursor after a scroll under a still pointer.
- Linux: let a view's `HitSlop` take a mouse press where it reaches over a text field.
- Linux: stop windows with a hidden title bar from jumping as an X11 drag or resize begins.
