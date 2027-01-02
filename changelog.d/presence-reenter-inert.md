### Added

- Add `Scope.OnExitWith` so custom `Presence` exits can turn around when a leaving branch comes back. (#7146 by @mistotter)

### Changed

- Turn a leaving `Presence` or `PresenceOf` branch back in place with its state when its key returns before exit ends. (#7146 by @mistotter)
- Make leaving `Presence` and `PresenceOf` branches inert to pointers, keyboard focus, and assistive technology. (#7146 by @mistotter)
