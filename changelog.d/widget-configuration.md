### Added

- Configurable widgets: a kind's `parameters` in `nsgo.yaml` let the user pick what each widget shows, from options the app sets with `widget.SetOptions`, through an App Intents configuration on iOS 17 and macOS 14 and the runtime's configuration activity on Android, with `widget.UpdateConfigured` publishing each configuration's timeline and `nsgotest`'s `App.WidgetTimeline` and `App.WidgetOptions` reading them; Android reports a parameter the kind does not declare (#4141 by @houko).
