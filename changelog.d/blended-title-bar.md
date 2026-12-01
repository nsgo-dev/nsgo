### Breaking

- A desktop window's default title bar now blends with the app instead of showing the system's opaque strip (#2852 by @houko): an app that wants the previous title bar calls

  ```go
  desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)
  ```

### Changed

- Blend the default desktop title bar with the app: it takes the opaque color along the top of the content and a title that reads on it, through a transparent title bar on macOS, the caption color on Windows 11 with the closest light or dark caption on Windows 10, and GTK's header bar on Linux, following the content and the appearance as they change, with `desktop.TitleBarSystem` for the system's opaque title bar and `nsgotest.App.WindowBackground` for the color in tests (#2852 by @houko).
