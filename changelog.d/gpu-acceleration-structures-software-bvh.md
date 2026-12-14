### Added

- Add portable GPU acceleration structure and ray-query API (`Features.RayQuery`, `Device.SupportsRayQuery`, `BLAS`/`TLAS` creation and encoder `Build*`/`Refit*` operations, `BindingAccelerationStructure`) with a deterministic CPU BVH reference implementation on the software GPU device (#4625 by @oneo-me).
