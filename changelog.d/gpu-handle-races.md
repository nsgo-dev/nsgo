### Added

- Add `Closed` and `OnClose` to GPU samplers, bind group layouts and bind groups. (#5908)

### Fixed

- Make GPU handle `ID`, `Valid`, `Epoch` and `Buffer.Size` safe to read from any goroutine during a device restore. (#5908)
