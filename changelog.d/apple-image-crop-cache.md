### Fixed

- Reuse the crop of a sprite-sheet frame drawn again on macOS and iOS instead of making a new image at every draw, and keep up to 16 tints of a small image so effects drawn in many colors no longer re-tint it at every draw (#2814 by @houko).
