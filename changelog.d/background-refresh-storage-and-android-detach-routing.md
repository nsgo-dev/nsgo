### Added

- Expose `Storage()`, `DataDir()` and `Secrets()` on `*core.BackgroundRefresh` so viewless background refresh handlers can read and write the app's key-value store, files and keychain/keystore on iOS, tvOS, Android, macOS and `nsgotest` (#4170).

### Fixed

- Route Android process-level requests (`DISK_SPACE`, `FOLDER`, `FETCH`, `FONTS`, `FONT_DATA`, `LIVE_UPDATE`, `EXT_CLIPBOARD`) through `NsgoEngine`'s `ProcessHandler` (including headless background refresh engines), retain a `WeakReference` fallback to the detached primary surface for `TEST` and `HOST_CALL` while keeping detached views GC-collectable, and log/error-reply unrouted requests instead of dropping them silently (#4175).
