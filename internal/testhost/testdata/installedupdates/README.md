# Installed update fixture

Build an owned copy twice with `go tool nsgo build`: version 1.0.0, then 1.0.1 in both `nsgo.yaml` and `version.txt`. Give that copy a unique app ID/name, a private generated updates key, `updates.channel: direct`, `updates.automatic: false` and an HTTPS `updates.feed`. Keep the first installers before the second build replaces the releases directory. Keep the same `.nsgo/android/debug.pem` between APK builds; it is private signing material, never a deliverable.

Install the first package, then serve the second package and its signed release manifest through that feed. Check for updates and confirm the native prompt. Debian must install through real `pkexec dpkg` and restart into 1.0.1; Android must show its package installer and install 1.0.1 after confirmation. Use only an owned package identity, device/display and temporary feed, then remove them.

To check an upgrade from an earlier NSGo, build the same copy with that version's tool and `updater` API as 1.0.0, and serve the legacy appcasts the new build writes beside its manifest.

The app displays live download progress. Its loopback-only port 47820 exposes:

- `GET /status` and `GET /events`: the updater's state, mirrors and what each action answered; events include staged bytes while downloading and the version/PID after restart.
- `POST /check`: the same public action as the button, leaving confirmation to the native UI.
- `POST /find` and `POST /update`: the headless API, `updater.Find`, and `Find`, `Download` and `Install` as the prompt's Update calls them, for a display nothing may click.
- `POST /mirrors`: a JSON list for `updater.SetMirrors`, `null` restoring the build's.
- `POST /prefs?auto=1&downloads=0&channel=beta` and `POST /quit`.

Use `adb -s <owned-device> forward tcp:<owned-port> tcp:47820` for Android. With PEM roots and a `proxy: URL` line in `client.txt`, or in the file `NSGO_UPDATE_FIXTURE_CLIENT` names, the updater uses the app's own client (`updatehttp.Use`), trusting those roots, through that proxy. These endpoints exist only in this opt-in fixture.
