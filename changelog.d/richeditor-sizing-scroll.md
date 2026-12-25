### Added

- Rich editors without a height grow with their document, up to a `MaxHeight`, and keep the caret in view in the page. (#5640 by @oneo-me)
- Follow and set a rich editor's scrolling with `OnScroll`, `OnContentSizeChange`, `Ref.ScrollOffset` and `Ref.ScrollTo`. (#5640 by @oneo-me)
- Rich editors take `OnFileDrop`, `OnTableMenu` for pressed table grips and `InputAccessoryViewID`. (#5640 by @oneo-me)
- Keep fully resized rich editor tables as wide as the text with `TableOptions.FullWidth`. (#5640 by @oneo-me)

### Changed

- Breaking: `richeditor.Ref.RevealPosition` takes a `core.ScrollAlignment` and whether to animate, not `center`. (#5640 by @oneo-me)

### Fixed

- Keep a rich editor's caret in view as its box gets shorter, such as above the software keyboard. (#5640 by @oneo-me)
- Keep a rich editor's caret in view as an input method composes past its box or moves the caret in the text. (#5640 by @oneo-me)
