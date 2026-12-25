### Added

- Uncap Windows GPU views with `gpu.PresentMailbox`, or tear with `gpu.PresentImmediate` where DXGI allows. (#6018, #6036 by @houko)
- Return `gpu.ErrUnsupported` from `Device.SetPresentMode` when the surface, as on Linux, stays on VSync. (#6018, #6036 by @houko)
