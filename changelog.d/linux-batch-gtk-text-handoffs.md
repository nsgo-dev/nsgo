### Fixed

- Coalesce independent Linux GTK text `Measure` and `Layout` operations into bounded main-thread dispatch slices (`driver.TextBatcher`, up to 16 ops or 2 ms per slice) to reduce cross-thread handoff overhead on large fresh-text updates while preserving thread affinity, cancellation, wait-pump reentrancy, interactive responsiveness, and per-surface `MAIN` work attribution (#4334 by @oneo-me).
