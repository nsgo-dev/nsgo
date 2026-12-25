### Changed

- Append each storage change to `storage.log` beside `storage.json` instead of rewriting every key. (#5343)

### Fixed

- Keep a storage value over the quota when it does not grow the storage, refusing only values that do. (#5343)
