### Fixed

- Compute implicit mipmap LOD from 2x2 quad UV derivatives in `textureSample` and `textureSampleBias` on the software GPU instead of always sampling level 0 (#4344 by @oneo-me).
