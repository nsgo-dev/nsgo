### Added

- Run periodic work in the background with `core.OnBackgroundRefresh`, `core.ScheduleBackgroundRefresh` and `core.CancelBackgroundRefresh`, whose handler can show notifications through `BackgroundRefresh.Notify` and update widgets, on iOS and tvOS through `BGTaskScheduler`, on Android through a `JobScheduler` job that starts the app without its views, and on macOS while the app runs, declared with `background.refresh` in `nsgo.yaml`, checked with `Env.CanBackgroundRefresh` and tested with `nsgotest.BackgroundRefresh` (#740).
