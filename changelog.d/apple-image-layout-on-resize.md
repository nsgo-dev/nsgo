### Changed

- Lay an image view out on macOS and iOS only when its size changes, and then only its picture's frame, instead of setting its contents, filters, gravity and scale again each time the view is placed: resizing a window over a grid of 300 photos spent a fifth to a quarter less of the main thread on each frame's changes.
