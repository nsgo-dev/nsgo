### Added

- Support WGSL `ptr<function, T>` and `ptr<private, T>` pointer parameters (`&`, `*`, implicit member/index access, and aliasing checks) across MSL, HLSL, GLSL, WGSL emitters, precompiled IR, and the software GPU device (#4622, #4661 by @oneo-me).
