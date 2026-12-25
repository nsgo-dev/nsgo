### Added

- Add `terminal.View.MouseReportingBypass` to choose which clicks yield to terminal actions and enclosing menus. (#5171, #5517 by @oneo-me)
- Add `core.ContextMenuEvent.Decline` so an `OnContextMenu` handler can pass a secondary click to enclosing views. (#5171, #5517 by @oneo-me)

### Fixed

- Forward Shift+right-click under terminal mouse reporting to `RightClickAction` and enclosing context menus. (#5171, #5517 by @oneo-me)
