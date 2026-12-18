### Added

- Show where a `Link`, a `TextView` link or a rich editor link goes while the pointer rests on it, its host whole. (#4932)
- Report the modifier keys held with a `TextView` link's press in `LinkPressEvent.Modifiers`. (#4932)

### Changed

- Breaking: `ui.Link.OnPress` takes the `core.PressEvent`, with the modifier keys held. (#4932)
