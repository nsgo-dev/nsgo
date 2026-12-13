### Fixed

- Anti-alias the edges of `DrawAtlas` sprites that fall inside a pixel (rotated, skewed, or at fractional positions and scales) on iOS and macOS, as `DrawImageFrom` does: the direct bitmap and scratch blitters drew them hard-edged, which showed on iOS once canvases there began drawing synchronously into a bitmap (#4357)
