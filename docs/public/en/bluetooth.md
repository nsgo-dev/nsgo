---
title: Bluetooth
description: Scan, connect and exchange GATT data over Bluetooth Low Energy, discover and connect Classic devices, and control adapter power on Linux and Windows.
group: Platform features
order: 73
---

The experimental `ble` package provides Bluetooth Low Energy (BLE) central and peripheral operations, Classic Bluetooth discovery and connections, and adapter power control on Linux and Windows. Other targets currently report `ErrUnsupported`.

Ask for permission with `core.PermissionBluetooth`, then check the adapter state:

```go
cx.RequestPermission(core.PermissionBluetooth, func(status core.PermissionStatus) {
	if !status.Allowed() {
		return
	}
	cx.Effect(func() {
		if ble.State(cx) == ble.AdapterPoweredOn {
			// The adapter is ready.
		}
	})
})
```

Turn the adapter on or off with `ble.SetPowered`. It asks for permission when needed; `done` runs with the result and state changes arrive through `ble.State` and `ble.OnStateChange`. Turning Bluetooth off ends active scans, connections, advertising and local GATT servers:

```go
_ = ble.SetPowered(cx, true, func(err error) {
	if err != nil {
		log.Print(err)
	}
})
```

## Scanning

```go
scan, err := ble.StartScan(cx, ble.ScanOptions{
	Name: func(name string) bool { return strings.Contains(strings.ToLower(name), "sensor") },
}, func(result ble.ScanResult) {
	log.Printf("%s %s %d", result.DeviceID, result.Name, result.RSSI)
}, func(err error) {
	if err != nil {
		log.Print(err)
	}
})
defer scan.Stop()
```

- `ScanOptions.Transport` is `ble.TransportLE` by default; `ble.TransportClassic` discovers BR/EDR devices.
- `ble.StartScan` and `ble.StartScanAll` stop any active scan and start the new one. Errors such as `ErrDenied`, `ErrPoweredOff` and disconnections still reach the callback.
- `ble.StartScanAll` runs BLE and Classic discovery together, ignores `ScanOptions.Transport`, and sets each `ScanResult.Transport` to the transport that found it.
- `ScanOptions.Services`, `ManufacturerData` and `Name` filter results.
- `ScanResult.DeviceID` is opaque and must not be parsed. Keep `ScanResult.Transport` to pass to `Connect`.

## Connected and remembered devices

`ble.Devices` lists the devices the system knows, with connected devices first:

```go
if err := ble.Devices(cx, func(devices []ble.Device, err error) {
	if err != nil {
		log.Print(err)
		return
	}
	for _, device := range devices {
		log.Printf("%s %s connected=%v paired=%v trusted=%v",
			device.DeviceID, device.Name, device.Connected, device.Paired, device.Trusted)
	}
}); err != nil {
	log.Print(err)
}
```

Each `ble.Device` carries its opaque `DeviceID`, name, `Transport`, `Connected`, `Paired`, `Bonded`, `Trusted`, `RSSI`, `Kind`, and advertised `ServiceUUIDs` and `ManufacturerData` when the platform exposes them. On Linux it reads BlueZ's managed devices, returning connected or remembered devices and excluding scan-only entries. On Windows it currently lists connected and remembered Classic devices.

On Linux, `ble.DeviceKind` classifies a device from its Classic Class of Device, LE Appearance or standard service UUIDs: `phone`, `computer`, `handheld`, `tablet`, `modem`, `watch`, `headphones`, `headset`, `speaker`, `microphone`, `audio`, `media-player`, `keyboard`, `mouse`, `gamepad`, `remote`, `pen`, `card-reader`, `scanner`, `printer`, `camera`, `display`, `glasses`, `wearable`, `tag`, `toy`, `health`, `sensor`, `light`, `fan`, `climate`, `lock`, `power`, `appliance`, `covering`, `vehicle`, `hearing-aid`, `network` or `unknown`. `ScanResult` carries the same `Kind`. `ScanOptions.Kinds` filters scan results or sibling devices by one or more kinds. `Device.KindIcon` and `ScanResult.KindIcon` carry the matching Lucide `*core.SVG`; apps can show it in their UI or ignore it, and `DeviceKind.Icon()` returns the same icon.

`ble.OnDevicesChange` calls a callback on the engine goroutine whenever that list changes, such as when a device connects or disconnects from the system Bluetooth settings:

```go
ble.OnDevicesChange(cx, func(devices []ble.Device) {
	// Update the app's reactive state.
})
```

`ble.FindSiblingDevices` compares one device with a list and returns entries whose device IDs encode addresses sharing their last three bytes and differing in exactly one of their first three bytes. A `ScanOptions` filter (name, service UUIDs and manufacturer data) optionally narrows the returned siblings; its transport is ignored. It returns whether any match exists, the matches in input order and an error wrapping `ErrUnknownDevice` for an invalid selected device ID or `ErrInvalidOptions` for an invalid filter.

It is pure and synchronous: it takes no scope, starts no goroutines, performs no Bluetooth I/O and is safe from any goroutine.

```go
found, siblings, err := ble.FindSiblingDevices(device, devices, ble.ScanOptions{})
if err != nil {
	log.Print(err)
}
if found {
	log.Printf("%d related devices", len(siblings))
}
```

## Connecting and GATT

```go
conn, err := ble.Connect(cx, result.DeviceID, ble.ConnectionOptions{
	Transport: result.Transport,
	Timeout:   20 * time.Second,
	OnState: func(state ble.ConnectionState, err error) {
		if err != nil {
			log.Print(err)
		}
	},
})
if err != nil {
	return
}
defer conn.Close()
```

`Connect` connects to the device and saves it once the connection succeeds. On Linux it pairs an unpaired Classic device when it is in pairing mode, waits for it to bond, connects its profiles, and marks a successful Classic or LE connection `Trusted`, so BlueZ keeps it in the system list and reconnects it when powered on. On Linux, dual-mode devices connect over the selected bearer and wait for BlueZ to report the device connected before TinyGo's GATT handle is opened, avoiding a hang when BlueZ would otherwise choose BR/EDR for an LE-only service.

`Connection` belongs to the scope passed to `Connect`; callbacks run on the engine goroutine. A connection starts in `ConnectionConnecting`; GATT operations made while connecting run once it connects. `Connection.Cancel` cancels a connection attempt that is still connecting, and `Connection.Close` closes the handle. `ble.Disconnect` disconnects a device in the OS, including a connection the app does not own. `ble.Forget` disconnects a device and removes its pairing, trust and stored state from the OS. `DiscoverServices` and `Service.DiscoverCharacteristics` return handles with `Read`, `Write` and `Subscribe`. `Write` copies its bytes and returns `ErrPayloadTooLarge` above `Connection.MaxWriteLength()`.

Classic connections do not expose GATT services. On Linux, Classic connections use BlueZ `Device1.Connect` to connect the device's profiles, including HIDP profiles exposed by HID devices. Pairing from the system Bluetooth settings (or `bluetoothctl`) also works. On Windows, Classic connections use RFCOMM profiles (Serial Port, Object Push, Headset Audio Gateway, Phonebook Access and SIM Access); HID-only Classic devices are not supported there.

## Peripheral

```go
ch := ble.NewLocalCharacteristic(ble.CharacteristicSpec{
	UUID:       ble.MustParseUUID("2a37"),
	Properties: ble.PropertyRead | ble.PropertyNotify,
	OnRead:     func(offset, mtu int) ([]byte, error) { return []byte{0x01}, nil },
})
server, err := ble.StartServer(cx, ble.ServerOptions{Services: []ble.LocalService{{
	UUID: ble.MustParseUUID("180d"), Primary: true,
	Characteristics: []*ble.LocalCharacteristic{ch},
}}}, func(err error) {
	if err != nil {
		log.Print(err)
	}
})
```

`StartAdvertising` advertises a local BLE peripheral; `LocalCharacteristic.Notify` sends updates to subscribed clients. Connectable advertisements are also discoverable, so phones list the peripheral even when the desktop adapter is not in global discoverable mode. On Linux the peripheral role requires BlueZ's `LEAdvertisingManager1` and `GattManager1` interfaces and an enabled adapter; on Windows it uses WinRT advertisement and GATT service providers.

## Linux requirements

The Linux backend uses TinyGo Bluetooth for BLE central operations and BlueZ over D-Bus for adapter state and power, device listing, Classic discovery, connection bearer selection, pairing and trust, advertising and the GATT server. Its code is split by responsibility: `ble_linux.go` (backend, adapter, scanning and known devices), `ble_linux_connect.go` (pairing, connections and GATT client), `ble_linux_classic.go` (Classic discovery) and `ble_linux_peripheral.go` (advertising and GATT server). It targets BlueZ 5.80 and later and needs access to the system D-Bus (sandboxes such as Flatpak or Snap may deny it). Device and adapter state updates follow BlueZ D-Bus signals. Bluetooth work is scoped to the app process; no background scanning or restored connections are currently promised.

## Windows requirements

The Windows backend requires a Bluetooth radio and access allowed by WinRT `Windows.Devices.Radios.Radio`. BLE central operations use TinyGo Bluetooth, the peripheral role uses WinRT `BluetoothLEAdvertisementPublisher` and `GattServiceProvider`, and Classic discovery and connections use Win32 Bluetooth discovery and Winsock RFCOMM. Real-device tests cover BLE connections, Classic RFCOMM connections, combined scans and adapter power changes.
