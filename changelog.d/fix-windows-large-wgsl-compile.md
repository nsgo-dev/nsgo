### Fixed

- Compile and run large WGSL compute kernels on Windows via a pure-Go WGL OpenGL 4.3+ backend with persistent program-binary caching, falling back to Direct3D 11 for HDR views and systems without hardware OpenGL 4.3+ (#4738 by @oneo-me).
