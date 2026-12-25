### Added

- Download only a patch when the installed AppImage, portable executable or APK is the earlier package. (#5055, #5056)
- Write those patches with `nsgo sign updates -patch-from`, which lists them in the release manifest. (#5055, #5056)

### Changed

- Retry update downloads after dropped connections, stalls and 5xx answers, resuming what arrived. (#5055, #5056)
