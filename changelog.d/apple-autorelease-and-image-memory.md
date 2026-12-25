### Fixed

- Drain Objective-C autorelease pools around off-main-thread commits, CoreText, tokenizing, and image decoding on Apple.
- Probe zero-sized Apple images at one pixel so OnLoad still fires, redecode resized loads and share in-memory decodes.
