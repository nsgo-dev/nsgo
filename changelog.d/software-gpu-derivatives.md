### Fixed

- Take `dpdx`, `dpdy`, `fwidth` and their coarse and fine forms as differences across 2x2 quads on the software GPU, which returned zero for them, and keep WGSL's coarse and fine forms on the hardware backends that have them (#4198 by @houko).
