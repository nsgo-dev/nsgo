### Added

- Support `KeyframeAnimation.FrameRate` to cap keyframe animation update rates on Android. (#5522, #5523 by @oneo)

### Changed

- Cut Android frame cost with lazy text paints, cached canvas paths/shadow masks, prefix nodes, and gated backdrops. (#5522, #5523 by @oneo)
