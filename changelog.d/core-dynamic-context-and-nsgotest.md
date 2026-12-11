### Fixed

- Document `Scope.Context` and `Scope.AfterFunc` running-owner cancellation inside `Dynamic` and `Show` event handlers and show how to bind them to an outer scope with `Scope.Run` (#4160 by @houko).
- Pace pending future timers 1:1 with real time in headless `nsgotest.App.WaitFor` and `WaitUntil` so background goroutine results picked up by timers land before the virtual budget runs out (#4165 by @houko).
- Name `accessibilityAction` and other headless-only report steps accurately when skipped on a device target in `nsgotest` (#4155 by @houko).
