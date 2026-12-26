### Added

- Add `gpu.Features.InstanceStepRate`, false on WebGPU and older Android runtimes. (#6258, #6288 by @houko)

### Fixed

- Apply a vertex buffer's `StepRate` on Direct3D 11, OpenGL, OpenGL ES and WebGL 2. (#6258, #6288 by @houko)
- Return `ErrUnsupported` for a `StepRate` above 1 on devices without `InstanceStepRate`. (#6258, #6288 by @houko)
