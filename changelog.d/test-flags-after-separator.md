### Fixed

- Pass the `go test` flags after `--` when `nsgo test` has other flags between the package and it. (#6253, #6285 by @houko)
- Pass a `-json` after `-args` to the test binary in `nsgo test`. (#6253, #6285 by @houko)
