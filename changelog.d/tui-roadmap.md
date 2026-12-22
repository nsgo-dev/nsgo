### Added

- Support terminal native components via `core.TerminalRenderer`, `core.TerminalGrid` and `core.TerminalCell`. (#5415, #5416 by @oneo-me)

### Fixed

- Copy a non-empty terminal input selection on bare Ctrl+C before app shortcuts run. (#5415, #5416 by @oneo-me)
- Route terminal wheel events to the nearest enabled `OnWheel` listener before native scroll views. (#5415, #5416 by @oneo-me)
- Fit terminal alerts, menus and cell rendering within narrow viewports without overflowing or panicking. (#5415, #5416 by @oneo-me)
- Draw control characters in terminal text and inputs as one blank cell instead of `U+FFFD`. (#5415, #5416 by @oneo-me)
- Preserve line start offsets when clamping empty lines in terminal text layout. (#5415, #5416 by @oneo-me)
