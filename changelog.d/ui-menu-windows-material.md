### Added

- Add `core.Env.PopupMaterials`, reporting whether popups draw a backdrop material (macOS, Windows 11). (#5207)

### Changed

- Draw `ui` menus, popovers and hover cards in the system's material on Windows 11, as on macOS. (#5207)
- Breaking: Set `PopupMaterials` in an `nsgotest` environment for `ui`'s material popups, which macOS no longer implies. (#5207)
