### Added

- Add `Closed` and `OnClose` to GPU buffers, textures and pipelines to track live handles without polling. (#5334)

### Fixed

- Make `Valid` and `Epoch` on GPU buffers, textures and pipelines safe to call from any goroutine. (#5334)
