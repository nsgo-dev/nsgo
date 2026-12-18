# Notification actions acceptance

This fixture uses only its own app ID, notifications and data directory. Build it from the repository root with `go tool nsgo build -target <targets> -output /tmp/notificationactions internal/testhost/testdata/notificationactions`.

Start it with `-show` or `NSGO_NOTIFICATION_SHOW=1`, or choose **Show a notification with actions**: it asks for the permission and shows `ask4924` with **Allow**, **Deny** (destructive) and a **Reply** field. Every response is appended to `responses.txt` in `core.Scope.DataDir()` with the time and the app's lifecycle: `shown` with `Env.CanNotificationActions` and `Env.CanNotificationReply`, `action` with the notification, action and reply text from `OnNotificationAction`, and `press` from `OnNotificationPress`.

Check each platform three ways: with the app in front, with another app in front, which must stay there, and with the app's process killed after the notification shows, which the choice must start anew. On Windows use a signed-in desktop session (run the app and its UI automation through `schtasks /IT`); the toast's buttons are not in the UIA tree, so open the notification center with Win+N, expand the toast and click them. Use **Clear owned notifications** when finished.
