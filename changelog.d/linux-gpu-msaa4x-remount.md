### Fixed

- Report and implement 4x MSAA on the Linux OpenGL / OpenGL ES backend for swapchain and offscreen render targets, fall back to 1x when `Features().MSAA4x` is false, and keep `GtkGLArea` presentation intact across `gpu.View` remounts and resource-only frames (#4549 by @oneo-me).
