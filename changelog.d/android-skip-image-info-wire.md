### Fixed

- Omit Go-handled `ItemImageInfo` and `ItemImageCacheLimit` mount items from Android wire batches sent to Java so `ImageSize` queries and cache-limit updates no longer log unknown mount items (#4176).
