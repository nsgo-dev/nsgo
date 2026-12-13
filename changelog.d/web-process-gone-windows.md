### Fixed

- Reload a Windows web view whose WebView2 renderer process exited, and make it anew when the browser process exited, reporting `core.ErrWebProcessGone` through `OnError` instead of leaving the page blank (#4405).
