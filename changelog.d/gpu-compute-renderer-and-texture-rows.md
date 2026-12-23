### Added

- Add `gpu.NewComputeRenderer` for compute and ray queries, and `Device.SupportsRenderPasses`. (#5487 by @oneo-me)

### Changed

- Breaking: Have `gpu.NewHardwareRenderer` always draw, with Vulkan compute moved to `NewComputeRenderer`. (#5487 by @oneo-me)

### Fixed

- Keep drawn textures upright when shaders, copies or uploads use them on OpenGL, OpenGL ES and WebGL 2. (#5488 by @oneo-me)
- Count `@builtin(position)` from the top on OpenGL ES and WebGL 2. (#5488 by @oneo-me)
- Compile compute shaders that build a struct's zero value on OpenGL. (#5488 by @oneo-me)
