### Fixed

- Keep `apple.OnMain` and `apple.OnMainSync` work running on macOS while a standalone alert or a context or tray menu is open: work queued just before the alert or menu opened, and everything queued after it, waited until it closed, which hung an alert answered by the app itself or by the test host.
