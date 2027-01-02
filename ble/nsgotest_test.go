package ble_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestBLEScanConnectReadWriteNotifyAndDisconnect(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	svcUUID := ble.MustParseUUID("180d")
	charUUID := ble.MustParseUUID("2a37")
	devID := ble.DeviceID("fake-hrm-1")

	app.SetBLEDevices(nsgotest.BLEDevice{
		ID:               string(devID),
		Name:             "Polar H10",
		RSSI:             -52,
		ServiceUUIDs:     []string{"180d"},
		ManufacturerData: []nsgotest.BLEManufacturerData{{CompanyID: 0x006b, Data: []byte{0x01, 0x02}}},
		Connectable:      true,
		ConnectableKnown: true,
		MaxWriteLength:   64,
		Services: []nsgotest.BLEService{{
			UUID:    "180d",
			Primary: true,
			Characteristics: []nsgotest.BLECharacteristic{{
				UUID:       "2a37",
				Properties: nsgotest.BLEPropertyRead | nsgotest.BLEPropertyWrite | nsgotest.BLEPropertyWriteWithoutResponse | nsgotest.BLEPropertyNotify,
				Value:      []byte{0x00, 72},
			}},
		}},
	})

	var supported bool
	var state ble.AdapterState
	app.PostTest(func() {
		supported = ble.Supported(scope)
		state = ble.State(scope)
	})
	app.Settle()
	app.PostTest(func() {
		state = ble.State(scope)
	})
	app.Settle()
	if !supported || state != ble.AdapterPoweredOn {
		t.Fatalf("supported=%v state=%v, want true and PoweredOn", supported, state)
	}

	// Start scan and receive initial device + live RSSI update.
	var results []ble.ScanResult
	var scan *ble.Scan
	app.PostTest(func() {
		var err error
		scan, err = ble.StartScan(scope, ble.ScanOptions{Services: []ble.UUID{svcUUID}}, func(r ble.ScanResult) {
			results = append(results, r)
		}, nil)
		if err != nil {
			t.Errorf("StartScan = %v", err)
		}
	})
	app.Settle()
	if !app.BLEScanning() {
		t.Fatal("BLEScanning = false, want true")
	}
	if len(results) != 1 || results[0].DeviceID != devID || results[0].RSSI != -52 {
		t.Fatalf("initial scan results = %+v", results)
	}

	app.EmitBLEScanResult(nsgotest.BLEScanResult{
		DeviceID:     string(devID),
		Name:         "Polar H10",
		RSSI:         -41,
		ServiceUUIDs: []string{svcUUID.String()},
	})
	if len(results) != 2 || results[1].RSSI != -41 {
		t.Fatalf("after EmitBLEScanResult results = %+v", results)
	}
	app.PostTest(func() { scan.Stop() })
	app.Settle()
	if app.BLEScanning() {
		t.Fatal("BLEScanning = true after Stop")
	}

	// Connect, discover services/characteristics, read, write, subscribe, notify, disconnect.
	var conn *ble.Connection
	var states []ble.ConnectionState
	var discErr error
	app.PostTest(func() {
		var err error
		conn, err = ble.Connect(scope, devID, ble.ConnectionOptions{
			OnState: func(st ble.ConnectionState, err error) {
				states = append(states, st)
				if st == ble.ConnectionDisconnected {
					discErr = err
				}
			},
		})
		if err != nil {
			t.Errorf("Connect = %v", err)
		}
	})
	app.Settle()
	if !app.BLEConnected(string(devID)) {
		t.Fatal("BLEConnected = false, want true")
	}
	if len(states) != 1 || states[0] != ble.ConnectionConnected {
		t.Fatalf("states = %v, want [Connected]", states)
	}
	if got := conn.MaxWriteLength(); got != 64 {
		t.Fatalf("MaxWriteLength = %d, want 64", got)
	}

	var services []ble.Service
	var chars []ble.Characteristic
	app.PostTest(func() {
		if err := conn.DiscoverServices(func(list []ble.Service, err error) {
			if err != nil {
				t.Errorf("DiscoverServices err = %v", err)
			}
			services = list
		}); err != nil {
			t.Errorf("DiscoverServices = %v", err)
		}
	})
	app.Settle()
	if len(services) != 1 || services[0].UUID != svcUUID {
		t.Fatalf("services = %+v", services)
	}
	app.PostTest(func() {
		if err := services[0].DiscoverCharacteristics(func(list []ble.Characteristic, err error) {
			if err != nil {
				t.Errorf("DiscoverCharacteristics err = %v", err)
			}
			chars = list
		}); err != nil {
			t.Errorf("DiscoverCharacteristics = %v", err)
		}
	})
	app.Settle()
	if len(chars) != 1 || chars[0].UUID != charUUID {
		t.Fatalf("chars = %+v", chars)
	}
	ch := chars[0]

	var readVal []byte
	var writeErr1, writeErr2 error
	var notifications [][]byte
	var subEnded error
	app.PostTest(func() {
		if err := ch.Read(func(v []byte, err error) {
			if err != nil {
				t.Errorf("Read = %v", err)
			}
			readVal = v
		}); err != nil {
			t.Errorf("Read start = %v", err)
		}
		if err := ch.Write([]byte("cmd1"), ble.WriteOptions{Type: ble.WriteWithResponse}, func(err error) {
			writeErr1 = err
		}); err != nil {
			t.Errorf("Write 1 = %v", err)
		}
		if err := ch.Write([]byte("cmd2"), ble.WriteOptions{Type: ble.WriteWithoutResponse}, func(err error) {
			writeErr2 = err
		}); err != nil {
			t.Errorf("Write 2 = %v", err)
		}
		if _, err := ch.Subscribe(func(v []byte) {
			notifications = append(notifications, v)
		}, func(err error) {
			subEnded = err
		}); err != nil {
			t.Errorf("Subscribe = %v", err)
		}
	})
	app.Settle()

	if !bytes.Equal(readVal, []byte{0x00, 72}) {
		t.Fatalf("Read = %v, want [0 72]", readVal)
	}
	if writeErr1 != nil || writeErr2 != nil {
		t.Fatalf("write errs = (%v, %v)", writeErr1, writeErr2)
	}
	writes := app.BLEWrites()
	if len(writes) != 2 ||
		writes[0].DeviceID != string(devID) || writes[0].Characteristic != charUUID.String() || !bytes.Equal(writes[0].Data, []byte("cmd1")) || writes[0].WithoutResponse ||
		!bytes.Equal(writes[1].Data, []byte("cmd2")) || !writes[1].WithoutResponse {
		t.Fatalf("BLEWrites = %+v", writes)
	}

	app.EmitBLENotification(string(devID), "2a37", []byte{0x00, 75})
	app.EmitBLENotification(string(devID), charUUID.String(), []byte{0x00, 78})
	if len(notifications) != 2 || !bytes.Equal(notifications[0], []byte{0x00, 75}) || !bytes.Equal(notifications[1], []byte{0x00, 78}) {
		t.Fatalf("notifications = %v", notifications)
	}

	app.DisconnectBLE(string(devID), nil)
	if app.BLEConnected(string(devID)) {
		t.Fatal("BLEConnected = true after DisconnectBLE")
	}
	if !errors.Is(discErr, ble.ErrDisconnected) || !errors.Is(subEnded, ble.ErrDisconnected) {
		t.Fatalf("disconnect errs = (conn=%v, sub=%v), want ErrDisconnected", discErr, subEnded)
	}
}

func TestBLEPermissionsStateAndErrors(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	// 1. PermissionAnswers controls core.PermissionBluetooth.
	app.PermissionAnswers[core.PermissionBluetooth] = core.PermissionDenied
	var scanErr error
	app.PostTest(func() {
		_, _ = ble.StartScan(scope, ble.ScanOptions{}, nil, func(err error) { scanErr = err })
	})
	app.Settle()
	if !errors.Is(scanErr, ble.ErrDenied) {
		t.Fatalf("denied scan err = %v, want ErrDenied", scanErr)
	}

	// Grant Bluetooth permission for subsequent checks.
	app.Permissions[core.PermissionBluetooth] = core.PermissionGranted

	// 2. ConnectErr and unknown device errors.
	app.SetBLEDevices(nsgotest.BLEDevice{
		ID:         "flaky-dev",
		Name:       "Flaky",
		ConnectErr: ble.ErrTimeout,
	})
	var flakyErr, unknownErr error
	app.PostTest(func() {
		_, _ = ble.Connect(scope, "flaky-dev", ble.ConnectionOptions{
			OnState: func(_ ble.ConnectionState, err error) { flakyErr = err },
		})
		_, _ = ble.Connect(scope, "missing-dev", ble.ConnectionOptions{
			OnState: func(_ ble.ConnectionState, err error) { unknownErr = err },
		})
	})
	app.Settle()
	if !errors.Is(flakyErr, ble.ErrTimeout) {
		t.Fatalf("flakyErr = %v, want ErrTimeout", flakyErr)
	}
	if !errors.Is(unknownErr, ble.ErrUnknownDevice) {
		t.Fatalf("unknownErr = %v, want ErrUnknownDevice", unknownErr)
	}

	// 3. Adapter state transitions (poweredOff ends active scan).
	var changes []ble.AdapterState
	app.PostTest(func() {
		_ = ble.State(scope)
		ble.OnStateChange(scope, func(st ble.AdapterState) { changes = append(changes, st) })
	})
	app.Settle()
	var poweredOffScanErr error
	app.PostTest(func() {
		_, _ = ble.StartScan(scope, ble.ScanOptions{}, nil, func(err error) { poweredOffScanErr = err })
	})
	app.Settle()
	app.SetBLEState(nsgotest.BLEAdapterPoweredOff)
	if !errors.Is(poweredOffScanErr, ble.ErrPoweredOff) {
		t.Fatalf("scan err on poweredOff = %v, want ErrPoweredOff", poweredOffScanErr)
	}
	if len(changes) == 0 || changes[len(changes)-1] != ble.AdapterPoweredOff {
		t.Fatalf("state changes = %v, want final AdapterPoweredOff", changes)
	}

	// 4. SetBLESupported(false) reports Supported()==false and ErrUnsupported.
	app.SetBLESupported(false)
	var supported bool
	var unsupErr error
	app.PostTest(func() {
		supported = ble.Supported(scope)
		_, unsupErr = ble.StartScan(scope, ble.ScanOptions{}, nil, nil)
	})
	app.Settle()
	if supported || !errors.Is(unsupErr, ble.ErrUnsupported) {
		t.Fatalf("unsupported: supported=%v err=%v", supported, unsupErr)
	}
}
