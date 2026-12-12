### Fixed

- Compile WGSL pipelines whose functions call functions declared after them on Metal, Direct3D and OpenGL, which rejected the translated shader (#4256).
