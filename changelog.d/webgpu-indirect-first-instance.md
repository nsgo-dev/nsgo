### Added

- Add `gpu.Features.IndirectFirstInstance` for devices whose indirect draws can start past instance 0. (#6259, #6290 by @houko)

### Fixed

- Start indirect draws at their first instance on WebGPU instead of drawing nothing. (#6259, #6290 by @houko)
