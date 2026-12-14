### Added

- Hand vertical touch drags that reach the top of a `Scroll` or `List` inside a `View` with `PanScrollHandoff` (such as a swipe-dismissible `Sheet`) off smoothly to the enclosing pan on Android, gated behind `Protocol.CAP_PAN_SCROLL_HANDOFF` for backward compatibility with older runtimes.
