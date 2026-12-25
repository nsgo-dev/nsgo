### Added

- Add `core.PressEvent.Pointer` to report the pointing device that caused a press.
- Add `AnchorAt`, `NoLongPress`, and `ConsumeOutsidePress` to `ContextMenu`, and `ConsumeOutsidePress` to `Menu`.
- Add draggable touchscreen text selection handles on Linux.

### Fixed

- Anchor input context menus beside selected text bounds rather than occluding the text.
- Let selectable text under pressable views select on Linux and Windows, and pass presses outside link spans through.
- Consume touch taps that clear text selections on Linux and Android, and honor `ClearTextSelection` on Android.
- Ellipsize overflowing multiline placeholders, preserve input focus, and follow interactive IME motion on Android.
