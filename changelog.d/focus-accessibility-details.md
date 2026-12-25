### Added

- Hear `OnFocusIn` and `OnFocusOut` on `base` and `ui` controls. (#5358 by @oneo-me)
- Give `base.Button` `Pressed` and `Checked` states, for toggle buttons and radios made of a button. (#5358 by @oneo-me)

### Changed

- Focus a dialog's first enabled control as it opens on desktops, unless `NoAutoFocus` is set. (#5358 by @oneo-me)

### Fixed

- Name an icon-only control by its plain-text tooltip for screen readers. (#5358 by @oneo-me)
- Expose the controls inside a `TextView`'s custom image to screen readers. (#5358 by @oneo-me)
- Report radios on Windows by selection alone, not as toggles too. (#5358 by @oneo-me)
- Ask for no focus for an `AutoFocus` input that is disabled. (#5358 by @oneo-me)
