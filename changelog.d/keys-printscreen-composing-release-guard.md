### Added

- Bind Print Screen (`print`, `printscreen`, `prtsc`) as a shortcut and global hotkey on desktops. (#5204, #5205 by @oneo-me)
- Expose `KeyEvent.IsComposing` to report active input-method composition on key events. (#5204, #5205 by @oneo-me)

### Fixed

- Suppress `OnPress` on release when the pressed view becomes disabled, hidden, non-interactive or detached. (#5204, #5205 by @oneo-me)
