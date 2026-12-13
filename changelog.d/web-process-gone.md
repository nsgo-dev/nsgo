### Added

- Add `core.ErrWebProcessGone`, which a web view's `OnError` and pending `Evaluate`s receive when the engine's process showing the page ends, and `nsgotest`'s `App.EndWebProcess` to test an app's handling of it (#4405).
