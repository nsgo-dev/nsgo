### Added

- Add `nsgo serve` to serve a finished web build on a fixed `-addr` with `-header` on every response. (#5275)

### Fixed

- Cache a web build's compressed module copies for good under `nsgo build -target web -run`, as its other hashed files. (#5275)
