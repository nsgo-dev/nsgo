### Added

- Draw canvases, images, animations, alerts and context menus in the terminal backend's cells. (#4985 by @oneo-me)
- Trap focus in modals and order bidirectional text in the terminal backend. (#4985 by @oneo-me)
- Cut terminal-backend text at its head or middle and copy to the user's terminal clipboard. (#4985 by @oneo-me)
- Add `terminal.View.ReadOnly`, which shows a program's output while keeping selection and copy. (#4985 by @oneo-me)

### Fixed

- Keep a terminal's grid when its view has no room for one cell instead of shrinking it to one. (#4985 by @oneo-me)
- Keep as many characters as fit when a head ellipsis cuts text on Windows, the web and mini programs. (#4985 by @oneo-me)
