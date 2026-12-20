//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"errors"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestClassicScanResultConversion(t *testing.T) {
	props := map[string]dbus.Variant{
		"Address":     dbus.MakeVariant("3C:CA:61:19:A3:7C"),
		"Name":        dbus.MakeVariant("TECNO SPARK 20"),
		"RSSI":        dbus.MakeVariant(int16(-51)),
		"UUIDs":       dbus.MakeVariant([]string{"0000110a-0000-1000-8000-00805f9b34fb", "bad"}),
		"Class":       dbus.MakeVariant(uint32(0x005a020c)),
		"Connectable": dbus.MakeVariant(true),
	}
	res, ok := classicScanResult(props)
	if !ok {
		t.Fatal("classicScanResult returned !ok")
	}
	if res.Transport != TransportClassic || res.Name != "TECNO SPARK 20" || res.RSSI != -51 || len(res.ServiceUUIDs) != 1 || !res.Connectable {
		t.Fatalf("classicScanResult = %+v", res)
	}
	mac, err := decodeDeviceID(res.DeviceID)
	if err != nil || mac != "3C:CA:61:19:A3:7C" {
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
		t.Fatal("Supported = false on Linux with BlueZ")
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
	if state == AdapterUnknown {
		t.Fatal("adapter state stayed unknown")
	}
	t.Logf("BlueZ adapter state: %v", state)
	if state == AdapterUnsupported {
		t.Skip("BlueZ has no adapter")
	}
	if state != AdapterPoweredOff && state != AdapterPoweredOn && state != AdapterUnauthorized {
		t.Fatalf("adapter state = %v, want powered on/off or unauthorized", state)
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
