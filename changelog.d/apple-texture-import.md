### Added

- Import VideoToolbox's NV12 and P010 frames as GPU textures without copying on macOS and iOS through `gpu.ExternalIOSurface`, which takes an IOSurface or a `CVPixelBuffer` (#2740 by @oneo-me).
