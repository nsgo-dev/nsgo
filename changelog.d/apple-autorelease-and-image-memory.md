### Fixed

- Drain Objective-C autorelease pools around off-main-thread commits, CoreText, tokenizing, and image decoding on Apple.
- Defer zero-sized Apple image decodes, redecode resized initial loads, and deduplicate cached in-memory images.
