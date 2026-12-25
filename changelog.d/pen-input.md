### Added

- Report a pen's pressure, tilt, eraser end, barrel button and merged samples on touch and mouse events. (#5028)
- Name the pointing device behind every touch and mouse event in `PointerState`. (#5028)
- Put a pen down in tests with `nsgotest.App.TouchWith` and change it with `Finger.SetDevice`. (#5028)

### Changed

- Breaking: Replace `nsgotest.Event.PointerKind` with an embedded `core.PointerState`, whose `Pointer` names the device. (#5028)
