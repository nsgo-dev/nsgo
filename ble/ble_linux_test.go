//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestClassicScanResultConversion(t *testing.T) {
	props := map[string]dbus.Variant{
		"Address":     dbus.MakeVariant("00:11:22:33:44:55"),
		"Name":        dbus.MakeVariant("Classic Device"),
		"RSSI":        dbus.MakeVariant(int16(-51)),
		"UUIDs":       dbus.MakeVariant([]string{"0000110a-0000-1000-8000-00805f9b34fb", "bad"}),
		"Class":       dbus.MakeVariant(uint32(0x005a020c)),
		"Connectable": dbus.MakeVariant(true),
	}
	res, ok := classicScanResult(props)
	if !ok {
		t.Fatal("classicScanResult returned !ok")
	}
	if res.Transport != TransportClassic || res.Name != "Classic Device" || res.RSSI != -51 || len(res.ServiceUUIDs) != 1 || !res.Connectable || res.Kind != DeviceKindPhone || res.KindIcon != res.Kind.Icon() {
		t.Fatalf("classicScanResult = %+v", res)
	}
	mac, err := decodeDeviceID(res.DeviceID)
	if err != nil || mac != "00:11:22:33:44:55" {
		t.Fatalf("decodeDeviceID(%q) = %q, %v", res.DeviceID, mac, err)
	}
}

func TestLinuxBlueZAdapterState(t *testing.T) {
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		t.Skipf("no system bus: %v", err)
	}
	defer bus.Close()
	var hasBlueZ bool
	if err := bus.Object("org.freedesktop.DBus", "/org/freedesktop/DBus").
		Call("org.freedesktop.DBus.NameHasOwner", 0, "org.bluez").Store(&hasBlueZ); err != nil || !hasBlueZ {
		t.Skip("BlueZ is not running on the system bus")
	}
	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		return core.View{}
	})
	var supported bool
	app.PostTest(func() { supported = Supported(root) })
	app.Settle()
	if !supported {
		t.Skip("no Bluetooth adapter available on this machine")
	}
	var state AdapterState
	deadline := time.Now().Add(5 * time.Second)
	for {
		app.PostTest(func() { state = State(root) })
		app.Settle()
		if state != AdapterUnknown || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Logf("BlueZ adapter state: %v", state)
	if state == AdapterUnknown || state == AdapterUnsupported || state == AdapterUnauthorized {
		t.Skipf("Bluetooth adapter unavailable: %v", state)
	}
	if state != AdapterPoweredOff && state != AdapterPoweredOn {
		t.Fatalf("adapter state = %v, want powered on or off", state)
	}
	if state != AdapterPoweredOff {
		return
	}
	// The adapter is off: starting a scan must reach the real BlueZ backend
	// and end with ErrPoweredOff.
	var ended error
	var scan *Scan
	app.PostTest(func() {
		var err error
		scan, err = StartScan(root, ScanOptions{}, nil, func(err error) { ended = err })
		if err != nil {
			t.Errorf("StartScan = %v", err)
		}
	})
	deadline = time.Now().Add(5 * time.Second)
	for {
		app.Settle()
		if ended != nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if scan != nil {
		app.PostTest(func() { scan.Stop() })
		app.Settle()
	}
	if !errors.Is(ended, ErrPoweredOff) {
		t.Fatalf("scan on powered-off adapter ended with %v, want ErrPoweredOff", ended)
	}
	// Advertising and the GATT server also report the powered-off adapter.
	var advEnded, serverReady error
	app.PostTest(func() {
		_, err := StartAdvertising(root, AdvertiseOptions{Name: "NSGo", Connectable: true}, func(err error) { advEnded = err })
		if err != nil {
			t.Errorf("StartAdvertising = %v", err)
		}
		_, err = StartServer(root, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180d"), Primary: true,
			Characteristics: []*LocalCharacteristic{NewLocalCharacteristic(CharacteristicSpec{
				UUID: MustParseUUID("2a37"), Properties: PropertyRead,
			})},
		}}}, func(err error) { serverReady = err })
		if err != nil {
			t.Errorf("StartServer = %v", err)
		}
	})
	deadline = time.Now().Add(5 * time.Second)
	for {
		app.Settle()
		if (advEnded != nil && serverReady != nil) || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !errors.Is(advEnded, ErrPoweredOff) {
		t.Fatalf("advertise on powered-off adapter ended with %v, want ErrPoweredOff", advEnded)
	}
	if !errors.Is(serverReady, ErrPoweredOff) {
		t.Fatalf("GATT server on powered-off adapter ended with %v, want ErrPoweredOff", serverReady)
	}
}

func TestLinuxDevicePropsChanged(t *testing.T) {
	if !devicePropsChanged(map[string]dbus.Variant{"Connected": dbus.MakeVariant(true)}) {
		t.Fatal("Connected change was not noticed")
	}
	if devicePropsChanged(map[string]dbus.Variant{"RSSI": dbus.MakeVariant(int16(-40))}) {
		t.Fatal("RSSI-only change was noticed")
	}
}

func TestLinuxKnownDeviceConversion(t *testing.T) {
	props := map[string]dbus.Variant{
		"Address":          dbus.MakeVariant("00:11:22:33:44:55"),
		"Name":             dbus.MakeVariant("Gamepad"),
		"Class":            dbus.MakeVariant(uint32(0x00000508)),
		"Connected":        dbus.MakeVariant(true),
		"Paired":           dbus.MakeVariant(true),
		"Trusted":          dbus.MakeVariant(true),
		"RSSI":             dbus.MakeVariant(int16(-41)),
		"UUIDs":            dbus.MakeVariant([]string{"180d", "bad"}),
		"ManufacturerData": dbus.MakeVariant(map[uint16]dbus.Variant{0x004c: dbus.MakeVariant([]byte{1, 2})}),
	}
	dev, ok := linuxKnownDevice(props)
	if !ok {
		t.Fatal("linuxKnownDevice rejected a connected Classic device")
	}
	if dev.Transport != TransportClassic || dev.Name != "Gamepad" || !dev.Connected || !dev.Paired || !dev.Trusted || dev.RSSI != -41 {
		t.Fatalf("linuxKnownDevice = %+v", dev)
	}
	if len(dev.ServiceUUIDs) != 1 || dev.ServiceUUIDs[0] != MustParseUUID("180d") {
		t.Fatalf("linuxKnownDevice ServiceUUIDs = %v", dev.ServiceUUIDs)
	}
	if len(dev.ManufacturerData) != 1 || dev.ManufacturerData[0].CompanyID != 0x004c || !bytes.Equal(dev.ManufacturerData[0].Data, []byte{1, 2}) {
		t.Fatalf("linuxKnownDevice ManufacturerData = %v", dev.ManufacturerData)
	}
	if dev.Kind != DeviceKindGamepad {
		t.Fatalf("linuxKnownDevice Kind = %v, want gamepad", dev.Kind)
	}
	if dev.KindIcon != dev.Kind.Icon() {
		t.Fatalf("linuxKnownDevice KindIcon = %v, want %v", dev.KindIcon, dev.Kind.Icon())
	}
	mac, err := decodeDeviceID(dev.DeviceID)
	if err != nil || mac != "00:11:22:33:44:55" {
		t.Fatalf("decodeDeviceID(%q) = %q, %v", dev.DeviceID, mac, err)
	}
	// Devices seen only during a scan are not remembered or connected.
	if _, ok := linuxKnownDevice(map[string]dbus.Variant{
		"Address": dbus.MakeVariant("00:11:22:33:44:55"),
		"Name":    dbus.MakeVariant("Gamepad"),
	}); ok {
		t.Fatal("linuxKnownDevice included an unpaired, unconnected device")
	}
}

func TestLinuxReplaceScan(t *testing.T) {
	b := newPlatformBackend().(*linuxBackend)
	defer b.close()
	info, err := b.bluezAdapter()
	if err != nil {
		t.Skipf("BlueZ adapter unavailable: %v", err)
	}
	if !info.powered {
		t.Skip("Bluetooth adapter is powered off")
	}
	cases := []struct {
		name     string
		first    ScanOptions
		allFirst bool
		second   ScanOptions
	}{
		{"BLE to BLE", ScanOptions{}, false, ScanOptions{}},
		{"Classic to BLE", ScanOptions{Transport: TransportClassic}, false, ScanOptions{}},
		{"All to BLE", ScanOptions{}, true, ScanOptions{}},
	}
	type scanState struct {
		mu      sync.Mutex
		ended   bool
		err     error
		results int
	}
	start := func(t *testing.T, opts ScanOptions, all bool) (func(), *scanState) {
		t.Helper()
		st := &scanState{}
		onResult := func(ScanResult) {
			st.mu.Lock()
			st.results++
			st.mu.Unlock()
		}
		onEnded := func(err error) {
			st.mu.Lock()
			st.ended = true
			st.err = err
			st.mu.Unlock()
		}
		var stop func()
		if all {
			stop, err = b.startScanAll(opts, onResult, onEnded)
		} else {
			stop, err = b.startScan(opts, onResult, onEnded)
		}
		if err != nil {
			t.Fatalf("start scan = %v", err)
		}
		return stop, st
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stopFirst, _ := start(t, tc.first, tc.allFirst)
			time.Sleep(400 * time.Millisecond)
			stopFirst()
			stopSecond, second := start(t, tc.second, false)
			deadline := time.Now().Add(1500 * time.Millisecond)
			for time.Now().Before(deadline) {
				second.mu.Lock()
				ended, err := second.ended, second.err
				second.mu.Unlock()
				if ended {
					t.Fatalf("replacement scan ended early: %v", err)
				}
				time.Sleep(25 * time.Millisecond)
			}
			second.mu.Lock()
			results := second.results
			second.mu.Unlock()
			t.Logf("replacement scan active, results=%d", results)
			stopSecond()
			deadline = time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				second.mu.Lock()
				ended := second.ended
				second.mu.Unlock()
				if ended {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}
