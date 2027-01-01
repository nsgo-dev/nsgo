# Widget button actions

Checks real taps on a system widget's buttons: each must reach `widget.OnAction` once, with no activity, whether the app runs or not. Build from the repository root:

```sh
go tool nsgo build -target android_arm64 internal/testhost/testdata/widgetactions
go tool nsgo build -target ios_simulator internal/testhost/testdata/widgetactions
go tool nsgo build -target macos_arm64 -sign - internal/testhost/testdata/widgetactions
```

Android needs a runtime rebuilt from the Java (`internal/platform/android/runtime/build.sh`) until the committed one has it; never commit that rebuild. macOS refuses an unsigned widget extension, so sign the app.

Install the app, open it once, add its widget from the system's own gallery and end the app. Tap **Press** in each row, then read `presses.log` in the app's data directory: `main` tells a start of Go, `view` a started view, and each `press` line its action, whether it had an activity and whether a view had run. The large widget's **Slow** holds the handler for 20 seconds. Sending the broadcast or the intent directly does not satisfy this check.

## Results

- iOS 27.3 simulator (iPhone 17, 2027-01-01): passed. With the app not running, a tap started it in the background and logged `press action=row/1?#é activity=false`; the second row's tap logged its own action. The system drops taps made while an action runs: `perform()` ran ten times for ten logged presses. Not run on an iPhone.
- macOS 27.3, signed ad hoc (2027-01-02): **not passed**. A tap started the app in the background with no window on screen, but `perform()` never ran: `linkd` logs `Failed to generate bundleIdentity` and `Rejecting invalid client due to requiresValidatedBundle`, and `chronod` gives up after 30 seconds. A plain AppKit app in the same bundle failed alike, so Go is not the cause; the ad hoc signature probably is. Repeat with a Developer ID or development certificate.
