# Bluetooth Low Energy

The experimental `ble` package implements Bluetooth Low Energy central operations on macOS, iOS and Linux, plus BLE peripheral and Classic discovery/connections on Linux ([#5148](https://github.com/nsgo-dev/nsgo/issues/5148), [#5616](https://github.com/nsgo-dev/nsgo/issues/5616)). Other targets (including tvOS, watchOS, Android runtime, Windows, the web and mini programs) currently return `ErrUnsupported`. See [Bluetooth](../public/en/permissions.md#bluetooth) for the app API.

## Linux implementation

`ble` owns one backend per engine. Scanning, connecting, advertising and serving check `core.AccessBluetooth` and request `core.PermissionBluetooth`. Scans, connections, advertisements and servers belong to the creating scope. Backend callbacks return through that scope's `Post` so disposal suppresses queued results. State is reactive. Scope disposal tears down active handles and closing the engine releases its D-Bus connection.

BlueZ handles discovery over D-Bus. `StartScan` returns `ErrBusy` if a scan is active. `ReplaceScan` stops it explicitly. Each bus client has one discovery filter, so a replacement waits for the previous scan's cleanup before switching between LE and BR/EDR. The caller can filter results by service UUID, manufacturer data or name.

The backend selects a bearer where supported, then uses TinyGo Bluetooth for connections and remote GATT operations. `Connect` defaults to a 20-second timeout. The connection queues discovery while connecting. Operation identifiers stay internal and each request has its own callback. `Connection.MaxWriteLength` defaults to 20 bytes on Linux and grows when characteristic discovery reports a larger MTU. An oversized write fails with `ErrPayloadTooLarge` without splitting the message. Classic connections do not provide a profile data channel.

The peripheral role uses BlueZ advertising and GATT managers. A local characteristic belongs to one server from registration until close. Registration, reads, writes and notification delivery require an adapter that supports the corresponding capabilities. Foreground operation has no restoration, background scanning or background notification guarantee.

Headless tests exercise the public contract, including scope disposal and buffer ownership. Linux tests cover BlueZ property conversion and, when an adapter is present, adapter state and powered-off errors. Real central and peripheral interoperability still needs controlled hardware.

## Apple implementation

On macOS and iOS (`ble/apple_core.go` and `ble/ble_apple.go`, built for `darwin && !(ios && nsgowatch)` with tvOS gated off via `UIDevice.userInterfaceIdiom`), `ble` implements BLE central operations on CoreBluetooth (`CBCentralManager` and `CBPeripheral`) through `purego` and Objective-C runtime calls without cgo.

`watchState` reads `CBManager.authorization` without creating a `CBCentralManager`, so observing state never triggers the system permission prompt. Before touching `CBCentralManager`, the backend checks `NSBluetoothAlwaysUsageDescription` through `internal/platform/privacy.DeclaresUsage`; missing plist keys fail cleanly with `ErrDenied` instead of aborting the process.

The manager is created lazily with `CBCentralManagerOptionShowPowerAlertKey` set to false on a dedicated serial GCD queue. Commands issued while CoreBluetooth is in `unknown` or `resetting` are held until the first terminal state update (`poweredOn`, `poweredOff`, `unauthorized`, or `unsupported`), while `resetting` drops active scans and open connections with `ErrDisconnected`. Scanning forwards service UUID filters, RSSI, local name, connectability, and little-endian manufacturer data. Connections resolve cached peripherals or stored `CBPeer.identifier` UUIDs via `retrievePeripheralsWithIdentifiers:`, enforce timeouts with `cancelPeripheralConnection:`, report `MaxWriteLength` from `maximumWriteValueLengthForType:`, route FIFO reads alongside subscriptions on `didUpdateValueForCharacteristic:error:`, and enable notifications/indications through `setNotifyValue:forCharacteristic:`. Classic transport and peripheral/server roles return `ErrUnsupported` on Apple.

Host-independent fake-delegate tests (`ble/apple_core_test.go`) verify authorization reads without manager creation, missing plist key rejection, `unknown`/`resetting` command queueing, scan/connect/discover/read/write/subscribe lifecycles, timeouts, and disconnects; Darwin tests (`ble/ble_apple_test.go`) verify framework loading and usage-description guards.

## Headless `nsgotest` model

`nsgotest` (`nsgotest/ble.go`, bound per app root through `internal/driver/ble.go`) provides a deterministic headless Bluetooth model (`SetBLESupported`, `SetBLEState`, `SetBLEDevices`, `EmitBLEScanResult`, `EmitBLENotification`, `DisconnectBLE`, `BLEWrites`, `BLEScanning`, `BLEConnected`) so apps test scanning, connecting, discovery, reads, writes, notifications, disconnects, and `Permissions`/`PermissionAnswers` for `core.PermissionBluetooth` without hardware.

## Android manifest permission attributes

`nsgo.yaml`'s `android.permissions` and `android.direct_permissions` (`project/android_permissions.go`) accept either plain permission names or structured entries with `name`, `max_sdk_version`, and `uses_permission_flags` (such as `neverForLocation`), which `cmd/nsgo/apk/axml.go` encodes with `android:maxSdkVersion` (`0x01010271`) and `android:usesPermissionFlags` (`0x01010644`, `neverForLocation = 0x00010000`) in both binary APK manifests and App Bundle protobuf manifests.

## Remaining Android and Windows design

The rest of this document describes the remaining planned backends for [#5616](https://github.com/nsgo-dev/nsgo/issues/5616) (Android Java runtime BLE backend, Windows WinRT backend, background BLE, and physical-device hardware acceptance). Background scanning and connections depend on the Android engine/view lifetime work in [#12](https://github.com/nsgo-dev/nsgo/issues/12).

### Layers

The proposed backends would use three layers.

1. `ble` owns a provider-neutral session and the app-visible state machine. It exposes stable handles for a scan, connection, service, characteristic and subscription, runs callbacks on the engine goroutine and closes handles with their scope.
2. `internal/driver` carries commands and events as Go values with numeric handles, opaque device IDs, UUIDs and byte payloads. It does not expose CoreBluetooth objects, Android `BluetoothGatt` instances or platform addresses.
3. A backend owns the platform queue and translates state and errors into driver events. `internal/platform/apple`, which macOS and iOS share, uses `CBCentralManager` and `CBPeripheral`; Android uses `BluetoothLeScanner` and `BluetoothGatt` in the Java runtime, which serializes commands and events through the pipe's encoding (`internal/platform/android/protocol.go`).

Every operation is asynchronous. A backend never blocks the engine goroutine while scanning, connecting, discovering, reading, writing or subscribing. `core` copies the bytes a write takes and gives each value event a slice of its own, so an app may reuse its input after a write returns and keep a value it received. Notifications preserve their arrival order per characteristic; events from different characteristics may interleave.

### Targets

| Target | Status |
| --- | --- |
| Linux | Implemented (BlueZ LE central/peripheral and Classic) |
| iOS, macOS | Implemented (CoreBluetooth LE central via `purego`; `NSBluetoothAlwaysUsageDescription` in `apple.info`) |
| Android | Planned (manifest `max_sdk_version` / `uses_permission_flags` implemented; Java runtime backend remaining in [#5616](https://github.com/nsgo-dev/nsgo/issues/5616)) |
| Windows | Planned (WinRT/Win32 backend remaining in [#5616](https://github.com/nsgo-dev/nsgo/issues/5616)) |
| tvOS, watchOS, the web, mini programs | Unavailable (`ble.ErrUnsupported`) |

`ble.Supported` reports availability. Windows could use `Windows.Devices.Bluetooth`. The web's Web Bluetooth picks one device in the browser's own chooser after a user gesture rather than scanning with the app's filters, so it would need an API of its own; mini programs' Bluetooth is each host's.

A Mac App Store build is sandboxed and needs `com.apple.security.device.bluetooth`; `sandboxEntitlements` (`cmd/nsgo/macstore.go`) adds it automatically when `apple.info` declares `NSBluetoothAlwaysUsageDescription`.

### Identity and handles

The API cannot use a MAC address as its public identity: iOS does not expose one, and Android addresses can change or be restricted. A scan result therefore has a backend-generated device ID, an opaque string the app must not parse, and a display name, advertised service UUIDs, RSSI and connectability.

The device ID lasts across the app's launches where the platform keeps one: on Apple it is `CBPeer.identifier`, which the system keeps for the app until it forgets the peripheral, and on Android it is derived from the address `BluetoothDevice` reports, stable for a bonded device and possibly not for an unbonded one using a private address. An app may store the ID and connect to it later without scanning, through `retrievePeripheralsWithIdentifiers:` and `BluetoothAdapter.getRemoteDevice`; when the platform no longer knows the device, the connection fails with an unknown-device error and the app scans again, matching its own identifier in manufacturer data or a characteristic. A connection the platform restores, later and in the background, carries the same ID, so the app can recognize its peripheral without reading it.

Handles are opaque integers owned by one engine and last only for its process. A scan handle ends when stopped or its owner is disposed. A connection handle owns its discovered services and characteristics; closing it cancels pending operations, removes notification subscriptions and disconnects the peripheral. A stale event is ignored after the handle is closed. The backend may report a disconnect and a final error once, then all child handles become invalid.

### Scanning

Results are coalesced by the backend's device ID and carry the latest RSSI and advertisement data. The core does not infer proximity, deduplicate by name or keep a device alive merely because it was seen. A scan can finish with a normal stop, an unavailable radio, a denied permission or a provider error.

On Apple, the radio's state exists only on a `CBCentralManager`, and creating the first one while the authorization is not determined shows the system's prompt. The backend therefore reads the permission from the class property `CBManager.authorization` without a manager, and creates its manager, with `CBCentralManagerOptionShowPowerAlertKey` false, only once the permission is granted or a scan, connection or permission request asks for it. A new manager starts in `unknown`, a temporary state in which CoreBluetooth ignores a scan, so the backend holds commands until the first state update; it then maps `poweredOff`, `unauthorized` and `unsupported` to stable core errors, and `resetting` fails the pending operations and closes the connections, as the system drops them. On Android, the backend checks the adapter and the runtime permissions before `BluetoothLeScanner.startScan`; it must not request a permission from a background callback.

### GATT operations

After connecting, the app asks for service and characteristic discovery. The backend reports the UUID, service type and characteristic properties without exposing platform objects. Reads and writes carry the characteristic handle and bytes. A write says whether it requests a response; the backend rejects a request the characteristic's properties do not allow before calling the platform.

Subscriptions are explicit, and each backend enables them the platform's way. Android calls `setCharacteristicNotification` and writes the client characteristic configuration descriptor (0x2902), choosing indications or notifications as the characteristic allows. Apple cannot write that descriptor: `writeValue:forDescriptor:` refuses it, so the backend calls `setNotifyValue:forCharacteristic:`, which enables notifications whenever the characteristic allows both. The app therefore never requests indications: the core only reports which were enabled. Each value event carries the characteristic handle and a copied byte slice. Unsubscribing is idempotent and is also performed when the connection closes.

Each backend should report its maximum write size through `Connection.MaxWriteLength` and keep MTU negotiation, retry behavior and descriptor ordering internal.

### Permissions and lifecycle

The permission is `core.PermissionBluetooth` ([permissions](services.md#permissions)), so the service adds no permission API of its own: `Scope.PermissionStatus` reads it without asking, and `RequestPermission` asks without scanning, through the manager `internal/platform/privacy` already creates on Apple platforms with the power alert off, which the service shares. The API reports the radio's availability separately from the permission and from a scan or connection error. As the other services do, the first scan or connection asks with the system's prompt when the permission is not determined yet, as `TakePhoto` asks for the camera and a speech session for the microphone. A denied permission fails the scan or connection with a permission error and asks no more.

Apple packages that use the service declare `NSBluetoothAlwaysUsageDescription` in their Info.plist; without it a request fails, since the system would end the app as it asks. Background central activity needs the `bluetooth-central` entry in `UIBackgroundModes` (`apple.info` encodes YAML arrays as plist arrays) and remains subject to Apple's restoration and scheduling rules. The backend may restore a connection, but it cannot promise a scan or notification at an exact time while the app is suspended, and iOS scans in the background only with service-UUID filters, so manufacturer data and names find nothing there.

Android 12 and later require the `BLUETOOTH_SCAN` and `BLUETOOTH_CONNECT` runtime permissions; advertising would additionally require `BLUETOOTH_ADVERTISE`. The runtime's `minSdkVersion` is 28, and on API 28 to 30 BLE needs the install-time `BLUETOOTH` and `BLUETOOTH_ADMIN`, declared with `android:maxSdkVersion="30"`, and scans need `ACCESS_FINE_LOCATION` granted and find nothing while location is off. An app whose scans never derive location marks `BLUETOOTH_SCAN` with `android:usesPermissionFlags="neverForLocation"` and caps `ACCESS_FINE_LOCATION` at `maxSdkVersion` 30; that is a package policy choice, not something the core can add silently. Apps declare these attributes in `nsgo.yaml`'s `android.permissions`, which `cmd/nsgo/apk/axml.go` encodes into the manifest, while the user prompt belongs to the Android host and its answer comes back through `permissionResult`, as the camera's does.

The first scope runs on today's Android lifetime: each `NsgoView` starts the app's process, and `stop` or the process's end ends it ([embedding](embedding.md)), so a connection lasts no longer than its view's process and the runtime closes its `BluetoothGatt` objects as the process ends. Background work waits for the process/view split of #12: a background owner may continue a connection only after the lifecycle design defines its execution budget, storage for pending events and app restart behavior. Until then the target reports background operation as unavailable rather than starting an unowned process.

### Security and data

Bluetooth bytes are untrusted input. The API does not decode a characteristic as text, JSON or an image, and it does not treat a device name as authentication. Apps verify their own protocol, pair or bond as the platform requires, enforce message size limits and clear sensitive buffers when their own policy needs it. The `core.AccessBluetooth` capability is distinct from network access.

### Verification

The implementation is complete only when these checks exist:

- headless `ble` tests cover handle ownership, scan filters, coalesced results, connection state, operation IDs, operation cancellation, stale events, subscription cleanup, empty values and byte preservation;
- `nsgotest` answers from its model: availability, scan results, connections and their failures, read values and notifications, and it records writes, with the permission and its answer in `Permissions` and `PermissionAnswers` as every permission's are; and `examples/gallery` checks a Bluetooth part of its System page with it;
- Apple tests use fake central and peripheral delegates to cover authorization read without a manager, the `unknown` state before the first update, powered-off state, discovery, read/write ordering, subscriptions through `setNotifyValue:forCharacteristic:` and disconnects;
- Android tests cover the pipe's encoding of UUIDs, empty values and large payloads, `protocol_test.go` holds the new kinds in `Protocol.java` to the driver's, and a fake scanner and GATT client cover API 31 permissions, the install-time permissions and location-gated scans before it, adapter state, reconnect and cleanup without a device; and
- target tests use a controlled peripheral or provider simulator, never a user's nearby device, and verify that no callback runs after its owning scope is disposed.
