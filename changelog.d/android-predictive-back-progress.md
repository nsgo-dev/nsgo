### Added

- Expose Android 14+ predictive back gesture progress (starting edge, normalized progress in `[0, 1]`, and start/move/cancel/finish phases) to the active back handler via `core.BackOptions.OnProgress` for custom dismiss gestures, with headless `nsgotest` `StartBack`/`BackPreview` helpers (#4327 by @oneo-me).
