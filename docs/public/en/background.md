---
title: Background refresh
description: Check for news while the app is in the background, then notify the user or update its widgets.
group: Platform features
order: 74
---

Background refresh runs a function of the app now and then while it is in the background, such as a check of the user's servers, which can show a notification or update widgets. It runs on iPhone, iPad and Apple TV through `BGTaskScheduler`, on Android through `JobScheduler`, and on the Mac while the app runs; `cx.Env().CanBackgroundRefresh()` says whether it does here.

## Declaring it

iOS, tvOS and Android run it only for an app that declares it in `nsgo.yaml`:

```yaml
background:
  refresh: true
```

`nsgo build` then permits the app's refresh task and `fetch` background mode in its iOS and tvOS `Info.plist`, and declares the runtime's job service in its Android manifest. The Mac needs nothing.

On Android a run that finds the app closed starts it without its views. Opening the app during that run shows the same process, so two copies of the app never write its data at once. An app that embeds NSGo with its own launch, such as `setParams` or `setStorageDirectory`, ends that process before it starts its own, and the system retries the run. The job lives in JobScheduler's `dev.oneo.nsgo` namespace on Android 14 and later; before Android 14 it shares the app's namespace, where an embedding app must not use job ID 1853056882.

## The handler

Set the handler in `main`, before `nsgo.Run`, as the system may start the app just to run it, without its views:

```go
func main() {
	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		endpoint, ok := r.Storage().GetItem("cluster.endpoint")
		if !ok {
			return nil
		}
		token, ok, err := r.Secrets().Get("cluster.token")
		if err != nil || !ok {
			return err
		}
		broken, err := checkClusters(r.Context(), endpoint, token)
		if err != nil {
			return err
		}
		for _, c := range broken {
			r.Notify(core.Notification{ID: "cluster:" + c.Name, Title: c.Name, Body: c.Problem})
		}
		return widget.Update("health", healthEntry(broken))
	})
	nsgo.Run(Root)
}
```

- It runs on a goroutine of its own, one run at a time, also while the app's views show; reach them through `cx.Post`.
- `r.Context()` ends as the system takes the time back: pass it to network calls and return soon after.
- `r.Storage()`, `r.DataDir()` and `r.Secrets()` reach the app's key-value store, data directory and secure store without a view, backed by the same files and keychain or keystore the views use. Writes through `r.Storage()` persist and update any views running in the same process.
- `r.Notify` shows a notification as `cx.ShowNotification` does. Ask for the permission from the app's views first, as the handler cannot.
- An error tells iOS the run failed, and has Android try again sooner. On Android, a run in an app that set no handler cancels the schedule.

### Reading secrets while the device is locked

On iOS and tvOS (and macOS's data protection keychain when `AccessGroup` is set), background refresh tasks often run while the device is locked. Store credentials the handler needs with `core.SecretAfterFirstUnlock` or `core.SecretAfterFirstUnlockThisDeviceOnly` so the keychain allows reads while locked after the first unlock since boot:

```go
s := cx.Secrets()
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("cluster.token", token)
```

| `core.SecretAccessible` level | Readable while locked (after first unlock)? |
| --- | --- |
| `core.SecretAccessibleDefault` (zero value), `core.SecretWhenUnlocked`, `core.SecretWhenUnlockedThisDeviceOnly`, `core.SecretWhenPasscodeSetThisDeviceOnly` | No — iOS returns a keychain interaction-not-allowed error while locked |
| `core.SecretAfterFirstUnlock`, `core.SecretAfterFirstUnlockThisDeviceOnly` | Yes — readable in background refresh runs once unlocked once after boot |

No keychain item is readable before the first unlock after a reboot (`AfterFirstUnlock` becomes readable once the user unlocks the device the first time). Android's keystore and macOS's login keychain ignore `Accessible`.

## The schedule

Ask for runs once the app has started, from its views or the handler:

```go
if cx.Env().CanBackgroundRefresh() {
	core.ScheduleBackgroundRefresh(30 * time.Minute)
}
```

The interval is the shortest wait between runs, 15 minutes at least. The system picks the times, often later, and less often while the battery is low or the user rarely opens the app; Android also waits for a network. The schedule stays after the app ends on iOS, tvOS and Android, also across restarts on Android, until `core.CancelBackgroundRefresh`. The Mac runs it only while the app runs, so schedule as the app starts. Calling it again with the same interval keeps the schedule. It returns `core.ErrBackgroundRefreshUnavailable` where the app did not declare `background.refresh`, and an error when the system refuses the schedule.

The iOS simulator does not run refreshes. On a device, pause the app in Xcode's debugger and run `e -l objc -- (void)[[BGTaskScheduler sharedScheduler] _simulateLaunchForTaskWithIdentifier:@"<id>.refresh"]`, with the app's `id`. On Android, `adb shell cmd jobscheduler run -f -n dev.oneo.nsgo <id> 1853056882` runs the job, without `-n dev.oneo.nsgo` before Android 14.

## Testing

`nsgotest.BackgroundRefresh` lets a test schedule and run refreshes, with `r.Storage()`, `r.DataDir()` and `r.Secrets()` sharing the test app's storage, data directory and `app.Secrets`, and notifications shown in `app.Notifications`:

```go
app := nsgotest.Start(t, Root, nsgotest.BackgroundRefresh())
app.NotificationPermission = core.NotificationsGranted
if err := app.RunBackgroundRefresh(t.Context()); err != nil {
	t.Fatal(err)
}
if app.BackgroundRefreshInterval() != 30*time.Minute || len(app.Notifications) != 1 {
	t.Errorf("schedule %v, notifications %v", app.BackgroundRefreshInterval(), app.Notifications)
}
```

Cancel the context passed to `RunBackgroundRefresh` to test a run whose time runs out.
