### Fixed

- Keep the first error in `HardwareRenderer.LastError` and `SoftwareRenderer.LastError` beside the latest, so a shader compile error stays visible after later draws report its pipeline missing (#4257).
