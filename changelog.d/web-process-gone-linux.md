### Fixed

- Reload a Linux web view whose WebKit web process crashed or was killed, and report it through `OnError` with `core.ErrWebProcessGone`, instead of leaving it blank (#4405).
