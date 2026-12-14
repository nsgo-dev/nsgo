### Added

- Expose live divider drag progress via `base/dock.Area.OnDividerDrag` (`dock.DividerDrag`, also on `ui.DockArea`) and `base.ResizablePanelGroup.OnDrag` (`base.ResizeDrag`, also on `ui.ResizablePanelGroup`) with `core.GesturePhase` lifecycle events while keeping `OnLayoutChange` and `OnResize` commit-only (#4418 by @oneo-me).
