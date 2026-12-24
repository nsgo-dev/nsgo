### Added

- Add `View.BlockHandle` to the rich editor, a handle that drags blocks with a live preview. (#5812, #5813 by @oneo-me)
- Add `Session.CancelDrag` to `base/richeditor` for apps' own block handles. (#5812, #5813 by @oneo-me)

### Changed

- `richeditor.MoveBlocks` takes a list item out of its list, and `DragBlock` keeps the selection. (#5812, #5813 by @oneo-me)

### Fixed

- Drags whose release a platform loses end at the next press instead of dropping there. (#5812, #5813 by @oneo-me)
