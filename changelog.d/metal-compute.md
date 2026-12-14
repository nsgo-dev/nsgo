### Added

- Run `gpu` compute pipelines on Metal on macOS and iOS, in a `gpu.View` and on `gpu.NewHardwareRenderer`: storage buffers and textures, atomics, `Dispatch` and `DispatchIndirect` ordered with render passes, and `Device.ReadBuffer`, with `Device.SupportsCompute()` now true there (#4581 by @oneo-me).
