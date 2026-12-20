# Notification pictures acceptance

This fixture (#5195) uses its own bundle ID (`dev.nsgo.test.pictures5195`), notifications and data directory. It generates two distinct pictures in memory so visual inspection can tell the slots apart at a glance:

- `Icon`: a 128×128 emerald-green square with a white diamond center (shown in the app-icon slot where `Env.CanNotificationIcon` is true).
- `Image`: a 364×180 blue-top / orange-bottom landscape banner with a yellow center disc (shown large where `Env.CanNotificationImage` is true).

Build from the repository root with `go tool nsgo build -target <targets> -output /tmp/notificationpictures internal/testhost/testdata/notificationpictures`.

`-phase=show` shows `pic5195-show` at once, `-phase=schedule` schedules `pic5195-schedule` ahead by `-delay` (default 15 s), and `-phase=clear` clears owned notifications; the buttons do the same where the app takes no arguments. Each phase writes `<phase>.txt` in `core.Scope.DataDir()` with `accepted`, `can_icon`, `can_image`, `can_schedule`, `posted` and `due`.

Kill the app after `schedule.txt` is written to verify scheduled delivery with the app quit on platforms with native scheduling (macOS, iOS, watchOS, Android, Windows); keep it running until the deadline on Linux and the web. Use **Clear owned notifications** (`-phase=clear`) when finished.
