### Added

- Add `ClipboardOptions.HTML` to put formatted content on the clipboard beside its text. (#5639, #5641 by @oneo-me)
- Copy and cut rich text as HTML, keeping marks and mentions between rich editors. (#5639, #5641 by @oneo-me)
- Show no link hint in a rich editor where `LinkHint` returns nil. (#5639, #5641 by @oneo-me)

### Changed

- Breaking: Take a side of a soft line break in `CoordsAtPos` and `PageCoordsAtPos`. (#5639, #5641 by @oneo-me)
- Search only the textblocks an edit of a rich document touches. (#5639, #5641 by @oneo-me)

### Removed

- Breaking: Remove `CaptureKeys`, `LastKey` and `KeyCount` from suggestions in favor of `OnKey`. (#5639, #5641 by @oneo-me)

### Fixed

- Delete one code point per Backspace in rich text in Arabic, Hebrew, Indic and Southeast Asian scripts. (#5639, #5641 by @oneo-me)
- Keep a pressed mention or image selected when the pointer wobbles before release. (#5639, #5641 by @oneo-me)
- Take presses of fold markers, checkboxes, node views and table grips when the pointer moves a little. (#5639, #5641 by @oneo-me)
- Keep a rich editor's caret after typing that the app answers with a change of its own. (#5639, #5641 by @oneo-me)
- Keep `javascript:`, `vbscript:` and `data:` links out of HTML and Markdown rich text reads and writes. (#5639, #5641 by @oneo-me)
