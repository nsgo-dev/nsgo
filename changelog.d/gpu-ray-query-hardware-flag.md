### Added

- Report whether GPU ray queries run on dedicated ray-tracing hardware through `gpu.Features.RayQueryHardware` and `Device.SupportsHardwareRayQuery()`, true on Metal Apple9+ GPUs (A17 Pro, M3 and later) and false on shader-core Apple7/Apple8 GPUs, software devices and backends without ray queries (#4741 by @oneo-me).
