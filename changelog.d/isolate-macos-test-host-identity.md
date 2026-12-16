### Fixed

- Give the macOS test host (`nsgo test -target macos`) an isolated bundle identity (`<id>.nsgotest`, `<name> Test`), suppress production document, URL scheme and extension registrations, set `LSUIElement` under `-offscreen`, and unregister temporary test host bundles from Launch Services on teardown (#4691 by @oneo-me).
