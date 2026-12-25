### Added

- Add `OnPanelDropOutside` on `dock.Area` and `ui.DockArea` to report desktop tabs released outside the window. (#5211, #5212 by @oneo-me)
- Add `Scope.WatchBounds` and `BoundsEvent` in `core` to track a view's frame in its overlay host across layout changes. (#5211, #5212 by @oneo-me)

### Fixed

- Present a dock opened in the same turn `dock.Area` enters compact mode while keeping plain compact switches closed. (#5211, #5212 by @oneo-me)
- Cancel an active `dock.Area` tab drag on Escape without moving the panel or dismissing an open compact drawer. (#5211, #5212 by @oneo-me)
- Keep compact `dock.Area` drawers, bottom sheets and backdrops clipped and positioned inside the area's own frame. (#5211, #5212 by @oneo-me)
- Preserve continuing container IDs when a controlled `dock.Area` receives a freshly constructed layout without IDs. (#5211, #5212 by @oneo-me)
