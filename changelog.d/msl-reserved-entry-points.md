### Fixed

- Rename MSL- and HLSL-reserved WGSL pipeline entry points (such as `main`, `kernel`, and `device`) when compiling GPU compute, vertex, and fragment shaders so pipelines using them compile and run on Metal and Direct3D 11 (#4589 by @oneo-me).
