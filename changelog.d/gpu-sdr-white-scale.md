### Added

- Add `gpu.Device.SurfaceSDRWhiteScale` and `OnSDRWhiteScaleChange` for SDR white in extended linear surfaces. (#5459 by @oneo-me)
- Simulate SDR white with `nsgotest.GPUSDRWhiteScale` and `SoftwareRendererConfig.SDRWhiteScale`. (#5459 by @oneo-me)

### Fixed

- Give GPU views on Wayland the HDR color space they ask for instead of another one. (#5459 by @oneo-me)
- Stop reporting sRGB Wayland displays as HDR. (#5459 by @oneo-me)
