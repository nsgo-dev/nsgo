### Changed

- Speed up Linux list and page scrolling by skipping GTK hit-testing on views without native controls.

### Fixed

- Keep scrolled-out native controls and covered text fields from intercepting clicks on Linux.
- Keep a hidden scroll view's scroll offset on Linux and Windows.
- Draw icons and canvases inside Linux popups extending past the window, and hide flipped popups until placed.
- Keep pass-through Linux tooltips open on their first frame and preserve field focus when clicking menu items.
- Show the hovered view's cursor through transparent layers and active pointer drags on Linux.
- Keep custom selection and placeholder colors in Linux text inputs.
- Suppress click and press release actions on Linux once a drag activates a pan gesture.
