### Fixed

- Emit WGSL `bitcast<T>(...)` and `faceForward(...)` from the WGSL backend instead of the nonexistent GLSL names, so bitcasting pipelines compile on WebGPU again (#4479 by @saieshshirodkar).
