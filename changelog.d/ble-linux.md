### Added

- Add experimental `ble` package for Linux and Windows BLE, Classic discovery/connect, and adapter power control. (#58)
- Add `ble.FindSiblingDevices` and the sibling-device comparison card with scan-like filters in `examples/bleconfig`. (#58)
- Add `ble.DeviceKind` classification, `KindIcon` Lucide icons on `Device`/`ScanResult`, and `ScanOptions.Kinds` filtering for phones, gamepads, audio and other Bluetooth device kinds. (#58)
- Add `ble.Connect` saving successful connections, `ble.Disconnect`, `ble.Forget` and `Connection.Cancel`. (#58)
- Add `ble.StartScanAll` and `ble.SetPowered` for combined scans and adapter power. (#58)
- Add `ble.Devices` to list connected and remembered devices with their connection and pairing state. (#58)
- Add `ble.OnDevicesChange` to follow system connection and pairing changes reactively. (#58)
- Add `examples/bleconfig` app to toggle Bluetooth, scan and connect to devices. (#58)

### Fixed

- Fix Classic connections on Linux to wait for BlueZ profiles instead of reporting the ACL link as connected. (#58)
- Fix dual-mode BLE connections on Linux hanging while BlueZ had already connected the LE bearer. (#58)
- Fix Linux connections when BlueZ names a device after its random address, and connect the requested Classic bearer. (#58)
- Fix Linux Classic connect timeouts leaving BlueZ busy for later attempts. (#58)
- Monitor Linux connections through BlueZ D-Bus and pair Classic devices automatically. (#58)
- Fix `examples/bleconfig` duplicating devices found over both BLE and Classic or exposed by multiple BlueZ paths. (#58)
- Stop active scans, connections, advertising and local GATT servers when the adapter turns off or becomes unavailable. (#58)
- Make connectable BLE advertisements discoverable on Linux so phones list the peripheral. (#58)
