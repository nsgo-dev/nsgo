### Changed

- Decode local `file://` and on-disk `asset:` raster images directly through platform-native loaders off Go's heap (ImageIO `CGImageSourceCreateWithURL` on Apple, glycin `gly_loader_new` on Linux, and WIC `CreateDecoderFromFilename` into native memory on Windows) without caching encoded file bytes in `imageload`'s in-memory LRU, while invalidating Apple's decoded cache on file `mtime`/`size` changes (#4451 by @oneo-me).
