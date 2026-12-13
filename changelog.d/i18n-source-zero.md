### Fixed

- Make a zero-value `i18n.Catalog` read as empty through `Source()` (with the read lock its siblings hold) instead of panicking with an index-out-of-range.
