### Fixed

- Track arcs, ellipses and round rectangles a canvas draws without allocating, so a canvas redrawn every frame with many shapes no longer keeps the garbage collector busy (#2838 by @houko).
