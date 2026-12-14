### Fixed

- Harden Apple `WKWebView` renderer-termination recovery by suppressing stale callbacks after `webViewWebContentProcessDidTerminate:`, preserving HTML reload ownership across racing navigations, falling back to the app's source on `Ref.Reload` when `WKWebView` has no committed URL, detaching delegates before `Close` teardown, and adding `nsgotest.Surface.EndWebProcess` (#4596).
