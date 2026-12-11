### Fixed

- Register `CGContextGetClipBoundingBox` in `loadSharedCG` so `apple.DrawImageFilling` does not panic with a nil pointer dereference in macOS QuickLook thumbnail extensions before canvas shaders or atlases initialize (#4017, #4050 by @oneo-me).
