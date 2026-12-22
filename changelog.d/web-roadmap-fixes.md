### Added

- Add `AltGraph` to `core.Modifiers` and report it from DOM `getModifierState("AltGraph")` on web key events. (#5439, #5440 by @oneo-me)
- Retry transiently failed `core.Deferred` lazy chunk loads automatically when the page returns online or visible. (#5439, #5440 by @oneo-me)
- Abort and restart stalled lazy WebAssembly chunk downloads after 10 seconds without progress on web. (#5439, #5440 by @oneo-me)

### Fixed

- Yield touch pans to inner scroll views that can still scroll on the web. (#5439, #5440 by @oneo-me)
- Clear web live-region text after 7 seconds, narrow selection DOM scans, and contain text measurement. (#5439, #5440 by @oneo-me)
- Skip duplicate page pop transitions when the browser already animated back (`hasUAVisualTransition`). (#5439, #5440 by @oneo-me)
- Scale web backdrop pictures by `RenderScale`, collapse faded scroll thumbs, and keep hidden text sinks uncomposited. (#5439, #5440 by @oneo-me)
- Include half-leading in web `TextLines` ascender metrics and meet WCAG AA contrast on dark-mode web alerts. (#5439, #5440 by @oneo-me)
- Keep web launch progress indeterminate until first draw, preserve error screens, and guard iframe restacks. (#5439, #5440 by @oneo-me)
- Refuse empty subdomain labels in wildcard host patterns across driver, web, and Android host checks. (#5439, #5440 by @oneo-me)
