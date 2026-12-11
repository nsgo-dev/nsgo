### Added

- Show `ui.TabShell`'s tabs as a sidebar with `Form: ui.TabShellSidebar`, and choose its form and bar edge by window width with `Widths` (`ui.TabShellWidth`), such as a bottom bar on phones, a navigation rail on tablets and a sidebar on wide windows, keeping each section's state as the form changes (#487 by @houko).

### Changed

- `ui.TabShell` hides only a bottom bar while the software keyboard shows; a vertical bar (rail) and the sidebar stay beside the content being edited, as iPadOS's sidebar and Material's navigation rail do (#487 by @houko).
