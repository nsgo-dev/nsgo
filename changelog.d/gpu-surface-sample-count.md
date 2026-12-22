### Added

- Add `gpu.Device.SurfaceSampleCount`, the swapchain's resolved MSAA sample count for matching pipelines to it. (#5259)

### Fixed

- Give GPU views a single-sample swapchain on Windows and the web when `SampleCount` is neither 1 nor 4. (#5259)
