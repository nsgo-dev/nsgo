### Changed

- Use encoding/json's smaller implementation only in release builds, so tests and checks share Go's build cache. (#5304)

### Fixed

- Keep cached results of tests that call t.TempDir under nsgo test, and mark cached packages in the tally. (#5304)
