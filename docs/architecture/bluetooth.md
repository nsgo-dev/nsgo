# Bluetooth

`ble` is the public package for Bluetooth Low Energy (BLE) central and
peripheral operations, Classic Bluetooth (BR/EDR) discovery and adapter power
control. It is experimental: the API may change without a deprecation window.

## Contract

`ble` owns the provider-neutral API, handles and lifecycle:

- **Adapter**: `Supported`, `State`, `OnStateChange`, `SetPowered`.
- **Known devices**: `Devices` lists `Device` entries the system knows,
  connected devices first, with `Connected`, `Paired`, `Bonded`, `Trusted`,
  `Transport`, `RSSI`, `Kind`, `ServiceUUIDs` and `ManufacturerData`.
  `OnDevicesChange` follows changes on the engine goroutine.
  `FindSiblingDevices` compares one device with a list, optionally filtered by
  `ScanOptions`, and returns matching sibling entries in input order. It is a
  pure, synchronous helper with no scope, goroutines or Bluetooth I/O, safe
  from any goroutine.
- **Device kinds**: on Linux, `DeviceKind` classifies Classic Class of Device,
  LE Appearance and service UUIDs at the ble layer (`Device.Kind`,
  `ScanResult.Kind`). `ScanOptions.Kinds` filters by one or more kinds.
- **Scan**: `StartScan`, `StartScanAll`, `ScanOptions.Transport`
  (`TransportLE` by default, `TransportClassic`), `ScanResult.Transport`,
  `Scan.Stop`.
- **Connection**: `Connect` (saves a device once connected), `Disconnect`,
  `Forget`, `ConnectionOptions.Transport` and `ConnectionOptions.Timeout`
  (20 s by default), `Connection.State`, `Connection.Close`,
  `Connection.Cancel`, `Connection.MaxWriteLength`.
- **GATT client**: `DiscoverServices`, `DiscoverCharacteristics`, `Read`,
  `Write`, `Subscribe`.
- **Peripheral**: `StartAdvertising`, `StartServer`, `NewLocalCharacteristic`
  and `LocalCharacteristic.Notify`.

Only one scan is active across all scan calls. `StartScan` and `StartScanAll`
stop an active scan before starting, and the backend waits for the previous
scan's discovery teardown before starting the replacement. `StartScanAll`
ignores `ScanOptions.Transport`, runs BLE and Classic discovery
together and reports each result with its own `Transport`.

`SetPowered` validates the scope, access and platform support synchronously,
asks for Bluetooth permission when needed and turns the adapter on or off
asynchronously; its `done` callback runs on the engine goroutine. Adapter
changes from any source arrive through `State` and `OnStateChange`. When the
adapter becomes powered off, unauthorized or unsupported, active scans,
connections, advertisements and local GATT servers stop, and their callbacks
receive `ErrPoweredOff`, `ErrDenied` or `ErrUnsupported`.

Documented handles belong to the `*core.Scope` that created them. Disposing
that scope stops scans and advertising, closes connections and servers and
ends subscriptions; no callback runs after disposal. Callbacks run on the
engine goroutine. Input bytes are copied before an operation returns and
callbacks receive copies. Public methods are called on the engine goroutine;
other goroutines reach them through `core.Scope.Post`.

`DeviceID` is an opaque identifier. It must not be parsed or treated as a MAC
address or as a secret. `Transport` identifies how a result was discovered;
pass it to `Connect`.

## Platform targets

| Target | Status |
| --- | --- |
| Linux | Implemented for BLE central, Classic discovery/connect, LE advertising, a local GATT server and adapter state/power |
| Windows | Implemented for BLE central/peripheral, Classic discovery and RFCOMM connect, and adapter state/power |
| macOS, iOS, Android, web, tvOS, watchOS, HarmonyOS, mini programs | `Supported` is false and the backend reports `ErrUnsupported` |

Linux and Windows are the implemented backends behind the `platformBackend`
boundary in `ble/ble.go`; other targets use the unsupported stub in
`ble/ble_other.go`.

## Linux backend

The Linux backend is split by responsibility:

- `ble_linux.go` owns the backend lifecycle, `Supported`, D-Bus access, adapter
  state and power, BLE scanning, known-device enumeration and error mapping.
- `ble_linux_connect.go` owns pairing and trust, connection bearer selection,
  Classic profile connections, connection monitoring and the GATT client.
- `ble_linux_classic.go` owns BR/EDR discovery and combined BLE + Classic
  discovery.
- `ble_linux_peripheral.go` owns LE advertising and the local GATT server.
- `ble_deviceid.go` and `ble_platform.go` hold helpers shared by the Linux and
  Windows backends and are excluded from other targets.

Adapter state and power use BlueZ `Adapter1` over `github.com/godbus/dbus/v5`:
`SetPowered` sets `Adapter1.Powered`, and D-Bus signals update `State`.

`ble_linux.go` uses `tinygo.org/x/bluetooth` for BLE central scans with
`TransportLE`. `Devices` reads BlueZ's managed `Device1` objects for the
adapter and returns connected or remembered devices (`Connected`, `Paired`,
`Bonded` or `Trusted`), excluding scan-only temporary entries.
`OnDevicesChange` watches BlueZ `InterfacesAdded`, `InterfacesRemoved` and
relevant `Device1` property signals. Replacement scans wait for the previous
scan's discovery teardown through the shared `scanSlot` before touching the
adapter again.

`ble_linux_connect.go` resolves the BlueZ object path by the device's
`Address` property, because BlueZ can keep a path named after a random address
after the device resolves to its identity address. TinyGo receives the address
from that path so its own `Device1` lookups reach the same object. Connections
force the selected bearer when BlueZ exposes `org.bluez.Bearer.LE1` or
`org.bluez.Bearer.BREDR1` (BlueZ 5.85 and later). On BlueZ 5.80–5.84 they set
`Device1.PreferredBearer` before connecting; older BlueZ versions fall back to
`Device1.Connect` with the connection timeout. This matters for dual-mode
devices whose configuration service is reachable only over LE, and for Classic
devices whose LE link hangs. After a bearer connects (or reports
`AlreadyConnected`/`InProgress`), the backend waits for BlueZ's
`Device1.Connected` before calling TinyGo, so TinyGo does not fall back to
`Device1.Connect` and hang on the other bearer. Connection attempts are bounded
by `ConnectionOptions.Timeout`; a timeout ends the connection with
`ErrTimeout`.

GATT services, characteristics, reads, writes and notification subscriptions
use TinyGo's BlueZ objects. `Read` retries a short buffer, writes do not exceed
the negotiated write limit reported by `MaxWriteLength`, and operations reject
characteristic properties they do not allow. A connection is monitored for
disconnects and cleans up its pending operations and subscriptions.

`ble_linux_classic.go` implements BR/EDR discovery over BlueZ D-Bus using
`Adapter1.SetDiscoveryFilter` with transport `bredr`, `StartDiscovery` and
`StopDiscovery`, and reports `org.bluez.Device1` objects that carry a `Class`
property as `ScanResult` values with `TransportClassic`. Combined scans use one
BlueZ discovery with transport `auto`; devices with a `Class` report as
Classic, and devices with LE advertising data report as BLE as well. Classic
services are not GATT services: a connection to a Classic device returns no
GATT services. Classic connections on dual-mode devices call
`Bearer.BREDR1.Connect` so BlueZ does not pick a hanging LE bearer; BR/EDR-only
devices keep `Device1.Connect`, which tolerates partially connected profile
sets. Both connect the device's profiles (including HIDP for HID devices)
rather than treating the ACL bearer link as connected before its profiles are
up. On Linux, `Connect` pairs an unpaired Classic device through a
non-interactive BlueZ agent (so the device must be in pairing mode), waits for
`Bonded`, connects its profiles, and marks a successful Classic or LE
connection `Trusted` so BlueZ keeps it in the system list and reconnects it
when it powers on. Pairing from the OS (`bluetoothctl` or desktop settings)
also works. The connection monitor reads BlueZ's
`Device1.Connected` through the backend's own D-Bus connection instead of
TinyGo's device handle. `Connection.Cancel` cancels an in-flight attempt and
releases any pending BlueZ pairing or bearer operation. `Disconnect` calls
`Device1.Disconnect` for a device the app may not own, and `Forget` calls
`Adapter1.RemoveDevice` to disconnect and remove its pairing, trust and stored
state.

`ble_linux_peripheral.go` implements the LE peripheral role over BlueZ D-Bus
with `godbus`:

- Advertising exports `org.bluez.LEAdvertisement1` and registers it through
  `LEAdvertisingManager1`. `Connectable` selects the `peripheral` type rather
  than `broadcast`, which TinyGo's Linux backend cannot express, and sets the
  advertisement's `Discoverable` flag so BlueZ advertises LE General
  Discoverable Mode even when the adapter is not globally discoverable.
- A local GATT server exports an `ObjectManager` with `GattService1` and
  `GattCharacteristic1` objects and registers it through `GattManager1`.
  `OnRead` and `OnWrite` run on the engine goroutine, and `Notify` updates the
  characteristic value.
- BlueZ 5.88 does not expose the `PreferredBearer` property at runtime, so
  the implementation relies on the bearer interfaces when available and
  falls back to preferred-bearer selection on older versions.

`ble_linux.go` checks `/sys/class/bluetooth` and the system D-Bus socket in
`Supported`. It requires BlueZ, D-Bus and system permissions to access the
system bus; Flatpak/Snap sandboxes may deny that access and report
`ErrDenied` or `AdapterUnauthorized`.

## Windows backend

`ble_windows.go` implements the shared Windows backend and adapter state:

- BLE central scans, connections and GATT operations use
  `tinygo.org/x/bluetooth`.
- Adapter state and `SetPowered` use WinRT
  `Windows.Devices.Radios.Radio` (`GetRadiosAsync`, `RadioState`,
  `SetStateAsync`, `StateChanged`). `Supported` requires a Bluetooth radio, and
  `RadioAccessStatus` denials map to `ErrDenied`.
- Combined scans run the TinyGo BLE scan and Win32 Classic discovery together
  and stop both when either fails or the scan stops.
- Windows error mapping covers WinRT `HRESULT`s, Winsock errors and common
  Bluetooth status strings.

`Devices` lists connected and remembered Classic devices through Win32
Bluetooth device enumeration and `OnDevicesChange` polls it every two seconds;
BLE device enumeration is not included yet.

`ble_windows_classic.go` implements Classic discovery and connectivity with
Win32 and Winsock:

- Discovery uses `bthprops.cpl` (`BluetoothFindFirstDevice` and
  `BluetoothFindNextDevice`) over authenticated, remembered, unknown and
  connected devices with inquiry enabled, polling once a second and reporting
  changed names. Windows returns no RSSI for Classic discovery, so results use
  `RSSI: 0`.
- Connections use Winsock `AF_BTH`/`BTHPROTO_RFCOMM` and try common RFCOMM
  profiles in order: Serial Port (`1101`), Object Push (`1105`), Headset Audio
  Gateway (`1112`), Phonebook Access PSE (`112f`) and SIM Access (`112d`).
  Timeouts and disconnects map to the package errors, and a socket receive loop
  monitors the link.
- Classic HID-only devices are not connectable through this backend without a
  supported RFCOMM profile.

`ble_windows_peripheral.go` implements LE advertising and a local GATT server
with the winrt-go `BluetoothLEAdvertisementPublisher` and
`GattServiceProvider` bindings, including characteristic read/write requests
and notifications.

## Permissions and access

The system permission is `core.PermissionBluetooth`; apps use
`core.Scope.PermissionStatus` and `core.Scope.RequestPermission`. On Linux
the system permission is normally `PermissionNotGated`, while D-Bus policy or
the desktop may still deny access; Windows gates radio access through WinRT
`RadioAccessStatus`. Apps gate package use with the `core.AccessBluetooth`
capability; `core.Scope.CheckAccess` rejects a scan, connection, power change,
advertisement or server with `AccessDenied` when the owner's `Access` does
not allow it.

The first scan, connection or power change asks for permission when the
platform has a prompt and permission is not determined. A denied permission
ends the operation with `ErrDenied`.

## Background and data

The current contract is foreground/process scoped and makes no background
scanning, restored-connection or notification-delivery guarantee. Android
background work remains coupled to the process/view lifetime work in #12;
Linux and Windows connections survive while the process owns them. Bluetooth
bytes are untrusted input: the API does not decode characteristic values, and
apps verify their own protocol and enforce their own size and security policy.
Names and `DeviceID` values are not authentication.

## Verification

Current headless tests cover UUID parsing, permission and access checks,
reactive adapter state, `SetPowered` and `Devices` forwarding and permission
denial, `FindSiblingDevices` address matching and invalid IDs,
`OnDevicesChange`, adapter power-off stopping scans, connections,
advertising and servers, scan filtering, automatic scan replacement and stop
behavior for single and combined scans on Linux, connection state and
queued operations, GATT reads/writes, copy isolation, subscriptions,
advertising, GATT server callbacks/notification and lifecycle cleanup. Linux
tests use synthetic device data and skip BlueZ or adapter checks when no
adapter is available. Real-device checks performed manually:

- BLE central discovery, connection and service/characteristic discovery
  against a BLE peripheral on Linux and Windows.
- Classic profile connection on Linux and Classic RFCOMM connection on Windows.
- Combined BLE + Classic scanning on Windows.
- Adapter power off/on and state updates on Windows, plus the
  `examples/bleconfig` UI smoke and hardware flows.
- Powered-off scan, advertising and GATT server errors against a local Linux
  BlueZ adapter.

Still needed before stabilizing:

- Automated tests for the BlueZ bearer fallback matrix (5.80–5.84, 5.85+ and
  older without bearer support), timeout/cancellation and race safety.
- Real BLE peripheral advertising and local GATT server verification against
  a second device on both platforms.
- Interactive pairing UI, reconnect coverage, HID/L2CAP coverage and
  per-operation serialization across concurrent GATT calls.
- Other platform backends.
