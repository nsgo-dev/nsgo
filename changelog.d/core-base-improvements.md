### Added

- Add `core.Ref.RevealIndex` to scroll a list the least distance that reveals a row.
- Allow `core.Scope.OnBackPressWith` handlers inside the topmost modal to own back and predictive back.

### Fixed

- Coalesce unsent instant `Ref.ScrollTo` targets across layout rounds.
- Wake `audio.OutputDevices` readers only when the output device list changes.
- Reveal rows taller than the list viewport during keyboard navigation in `base` lists, commands and trees.
- Show only the innermost hovered view's tooltip when views with tooltips are nested.
- Keep anchored overlays above the software keyboard.
