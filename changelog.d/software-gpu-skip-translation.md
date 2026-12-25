### Added

- Add `gpu.CheckPipelineLowering`, which reports whether a pipeline lowers to every shader backend linked into the build. (#6027)

### Fixed

- Stop the software GPU translating every pipeline to each shader backend when a pipeline cache is attached. (#6027)
