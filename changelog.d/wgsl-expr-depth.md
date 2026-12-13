### Fixed

- Reject WGSL expressions nested beyond 10,000 levels with a positioned error instead of overflowing the goroutine stack and crashing the build.
