# App Intents

Shows what the Shortcuts app, Siri and Spotlight send the app: an intent that opens a link, one `widget.OnIntent` answers, and the shortcuts of `nsgo.yaml` and `core.SetShortcuts`. The window lists every arrival with its process ID, kept across runs.

macOS runs the intents only of an app signed by a development team, so this needs a Mac with Xcode and an Apple Development identity. With `-sign -` it lists the actions and fails every run.

## Build and install

From the repository root, in one Terminal window. The first command prints nothing without an identity; make one in Xcode, Settings, Accounts, Manage Certificates.

```sh
identity=$(security find-identity -v -p codesigning | awk -F'"' '/Apple Development/ {print $2; exit}'); echo "$identity"
go tool nsgo build -target macos_arm64 -sign "$identity" internal/testhost/testdata/appintents
app=internal/testhost/testdata/appintents/dist/NSGoIntents-0.1.0-macos_arm64/NSGoIntents.app
codesign -dv "$app" 2>&1 | grep TeamIdentifier
ditto "$app" /Applications/NSGoIntents.app
open /Applications/NSGoIntents.app
```

`codesign` prints the team, not `not set`, and the window shows `started` and `window`. If more than one identity is listed, set `identity` to the one you want.

## Check

Open the Shortcuts app, press **+** and search the actions for `NSGoIntents`.

1. **Count Arrivals**, **Add a Note** and **Open Quick Action** are listed.
2. Quit NSGoIntents (⌘Q). Double-click **Count Arrivals** and run the shortcut: it says `1 arrived.`, and the app's window, perhaps behind others, has a new `started` and `intent count`.
3. Remove that action, add **Add a Note**, type `a b&c` into its field and run: the app comes forward with `link nsgointents://add?text=a%20b%26c`.
4. Remove it, add **Open Quick Action** and click **Quick Action** in it: **New Note** and **Recent Note** are offered, the second set by `core.SetShortcuts`. Pick **New Note** and run: the app shows `link https://example.com/new`, and no browser opens.

When a run fails, this says why; `Unable to get teamId` means that the app is not signed by a team:

```sh
/usr/bin/log show --last 5m --predicate 'process == "linkd" AND messageType == error AND eventMessage CONTAINS "dev.nsgo.appintents"' | tail
```

## Remove

Delete the shortcut, quit the Shortcuts app and NSGoIntents, then in the same Terminal window:

```sh
rm -r /Applications/NSGoIntents.app internal/testhost/testdata/appintents/dist
rm -rf ~/Library/{'Application Support',Caches,Logs}/dev.nsgo.appintents
defaults delete dev.nsgo.appintents
```

## Results

- macOS 27.3, signed ad hoc (2027-01-02): every command above ran with `identity=-`. Check 1 passed. Count Arrivals failed after about half a minute with `LinkDaemon.ProcessRegistry.Errors` and Open Quick Action offered no values, with `Unable to get teamId` in `linkd`'s log, as expected without a team. Checks 2 to 4 are open until someone runs them with an identity.
