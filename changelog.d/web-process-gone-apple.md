### Fixed

- Reload a web view's page on macOS and iOS when WebKit's content process ends, as iOS does to reclaim memory, instead of leaving it blank, and report it through `OnError` with `core.ErrWebProcessGone` (#4405).
