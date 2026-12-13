### Fixed

- Keep the app running and load the page again when an Android web view's renderer process crashes or the system kills it, reporting `core.ErrWebProcessGone` through `OnError` (#4405).
