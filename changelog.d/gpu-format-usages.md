### Added

- Ask what a GPU device does with a texture format with `Device.SupportsFormatUsage`. (#5339 by @houko)
- Use 32-bit float and `RG11B10Float` textures on every GPU backend. (#5339 by @houko)

### Fixed

- Upload float textures on WebGL 2, and read them back unclamped there and on Android. (#5339 by @houko)
- Sample 2D and cube textures in full precision on OpenGL ES and WebGL 2. (#5339 by @houko)
