### Added

- Confine Tab, Shift+Tab, `core.MoveFocus` and `gamepad.EnableFocusNavigation` to non-modal subtrees with `core.View.FocusScope`, add `core.MoveFocusWithin`, and add `gamepad.WithOnBack` and `gamepad.WithOnShoulder` options (#4240).

### Fixed

- Align `core.FocusedRef` with `Ref.HoldsFocus` so both reflect pending `ItemFocus` and `ItemBlur` commands within the same step (#4240).
