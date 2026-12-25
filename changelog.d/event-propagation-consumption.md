### Added

- Add `core.AuxClickEvent.StopPropagation` so an `OnAuxClick` handler can stop bubbling to enclosing views.

### Fixed

- Bound `core.Responder` negotiation when `TouchEvent.StopPropagation` stops capture or bubble propagation.
- Suppress enclosing `OnPan` gestures while a blocking `core.Responder` holds the touch across platforms.
- Consume wheel events on `base.FloatingWindow` frames without interfering with inner scroll views.
- Align sibling occlusion, zero-opacity hit-testing pass-through, and responder press cancellation across backends.
