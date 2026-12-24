### Fixed

- Compute `RGBA`, `Faded`, `WithAlpha` and `Mix` without fused multiply-adds on arm64, so they match amd64. (#5297)
