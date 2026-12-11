### Added

- `core.OnBackgroundProcessing`, `core.ScheduleBackgroundProcessing`, `core.CancelBackgroundProcessing`, and `Env.CanBackgroundProcessing` (`background.processing: true` in `nsgo.yaml`, `nsgotest.BackgroundProcessing`) run longer power- and network-constrained tasks via `BGProcessingTask` on iOS/tvOS and `JobScheduler` on Android (#740).
- Background refresh (`core.OnBackgroundRefresh`) now runs on watchOS (`WKApplicationRefreshBackgroundTask`) and in embedded iOS `NSGoView` hosts calling `NSGoStart` during launch (#740).
