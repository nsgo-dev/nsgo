### Fixed

- Run the `go fix -diff` guard when `nsgo check` in NSGo's repository is given a directory below the root, such as `nsgo check -target windows ./internal/platform/windows`, so a check of one package fails on the modernization CI's check of the root reports instead of passing (#4289).
