### Changed

- Let presses on Linux and Windows pass through views of opacity 0, as hover already did (#4659 by @Moraxyc).

### Fixed

- Stop Linux and Windows presses, context menus, pans, gestures and window drags from passing through the frontmost view that takes the pointer to a view behind it (#4659 by @Moraxyc).
- Keep hover and mouse moves from reaching Linux views while a native scroll bar is dragged (#4659 by @Moraxyc).
