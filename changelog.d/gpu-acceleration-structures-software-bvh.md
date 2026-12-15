### Added

- Add GPU acceleration structures and ray queries: `BLAS`/`TLAS` built and refit through the encoder, `BindingAccelerationStructure`, and WGSL `ray_query` in compute shaders (`enable wgpu_ray_query;`), running on the software device and on Metal with Apple silicon where `Device.SupportsRayQuery` reports true (#4623 by @oneo-me).
