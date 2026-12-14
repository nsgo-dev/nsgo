### Added

- Run `gpu` compute pipelines on Direct3D 11 on Windows, in a `gpu.View` and on `gpu.NewHardwareRenderer`: raw storage buffers and storage textures, atomics, dynamic offsets, `Dispatch` and `DispatchIndirect` ordered with render passes, and `Device.ReadBuffer`, with `Device.SupportsCompute()` now true on feature level 11_0+ (#4620 by @oneo-me).
