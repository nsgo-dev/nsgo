### Added

- Carry an app's `widgets` in `nsgo build -embed` Android AARs, so a Gradle host gets its App Widgets beside Play Billing without writing a provider, with taps opening the host's launcher activity or the one its `dev.oneo.nsgo.widget.activity` meta-data names. An NSGo whose bundled Android runtime predates this leaves the widgets out with a warning, as before.
