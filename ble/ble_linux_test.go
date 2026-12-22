//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestClassicScanResultConversion(t *testing.T) {
	props := map[string]dbus.Variant{
		"Address":     dbus.MakeVariant("12:34:56:78:9A:BC"),
		"Name":        dbus.MakeVariant("Classic headset"),
		"RSSI":        dbus.MakeVariant(int16(-51)),
		"UUIDs":       dbus.MakeVariant([]string{"0000110a-0000-1000-8000-00805f9b34fb", "bad"}),
		"Class":       dbus.MakeVariant(uint32(0x005a020c)),
		"Connectable": dbus.MakeVariant(true),
	}
	res, ok := bluezScanResult(TransportClassic, props)
	if !ok {
		t.Fatal("bluezScanResult returned !ok")
	}
	if res.Transport != TransportClassic || res.Kind != DeviceKindPhone || res.Name != "Classic headset" || res.RSSI != -51 || len(res.ServiceUUIDs) != 1 || !res.Connectable {
		t.Fatalf("bluezScanResult = %+v", res)
	}
	mac, err := decodeDeviceID(res.DeviceID)
	if err != nil || mac != "12:34:56:78:9A:BC" {
		t.Fatalf("decodeDeviceID(%q) = %q, %v", res.DeviceID, mac, err)
	}
}

func TestLEScanResultConversion(t *testing.T) {
	data := []byte{1, 2}
	res, ok := bluezScanResult(TransportLE, map[string]dbus.Variant{
		"Address":          dbus.MakeVariant("12:34:56:78:9A:BC"),
		"Alias":            dbus.MakeVariant("Heart rate monitor"),
		"ManufacturerData": dbus.MakeVariant(map[uint16]dbus.Variant{42: dbus.MakeVariant(data)}),
	})
	data[0] = 0
	if !ok || res.Transport != TransportLE || res.Kind != DeviceKindUnknown || res.Name != "Heart rate monitor" || len(res.ManufacturerData) != 1 || res.ManufacturerData[0].CompanyID != 42 || !bytes.Equal(res.ManufacturerData[0].Data, []byte{1, 2}) {
		t.Fatalf("LE device = %+v", res)
	}
}

func TestLinuxScanResultKind(t *testing.T) {
	cases := []struct {
		name  string
		props map[string]dbus.Variant
		want  DeviceKind
	}{
		{
			"Classic Class",
			map[string]dbus.Variant{
				"Address": dbus.MakeVariant("12:34:56:78:9A:BC"),
				"Class":   dbus.MakeVariant(uint32(0x0418)),
			},
			DeviceKindHeadphones,
		},
		{
			"LE Appearance",
			map[string]dbus.Variant{
				"Address":    dbus.MakeVariant("12:34:56:78:9A:BC"),
				"Appearance": dbus.MakeVariant(uint16(0x0040)),
			},
			DeviceKindPhone,
		},
		{
			"LE Class fallback",
			map[string]dbus.Variant{
				"Address": dbus.MakeVariant("12:34:56:78:9A:BC"),
				"Class":   dbus.MakeVariant(int32(0x0100)),
			},
			DeviceKindComputer,
		},
		{
			"service UUID",
			map[string]dbus.Variant{
				"Address": dbus.MakeVariant("12:34:56:78:9A:BC"),
				"UUIDs":   dbus.MakeVariant([]string{"00001108-0000-1000-8000-00805f9b34fb"}),
			},
			DeviceKindHeadset,
		},
		{
			"unknown",
			map[string]dbus.Variant{
				"Address": dbus.MakeVariant("12:34:56:78:9A:BC"),
			},
			DeviceKindUnknown,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, ok := bluezScanResult(TransportLE, tc.props)
			if !ok {
				t.Fatal("bluezScanResult returned !ok")
			}
			if res.Kind != tc.want {
				t.Fatalf("Kind = %v, want %v", res.Kind, tc.want)
			}
		})
	}
}

func TestLinuxScanTransportSelection(t *testing.T) {
	discovery := []struct {
		name      string
		transport Transport
		want      string
	}{
		{"LE", TransportLE, "le"},
		{"Classic", TransportClassic, "bredr"},
		{"All", TransportAll, "auto"},
	}
	for _, tc := range discovery {
		t.Run("discovery "+tc.name, func(t *testing.T) {
			if got := scanDiscoveryFilter(tc.transport); got != tc.want {
				t.Fatalf("scanDiscoveryFilter(%v) = %q, want %q", tc.transport, got, tc.want)
			}
		})
	}
	classicProps := map[string]dbus.Variant{"Class": dbus.MakeVariant(uint32(0x005a020c))}
	leProps := map[string]dbus.Variant{"Address": dbus.MakeVariant("12:34:56:78:9A:BC")}
	results := []struct {
		name      string
		transport Transport
		props     map[string]dbus.Variant
		connected bool
		initial   bool
		want      Transport
		wantOK    bool
	}{
		{"LE event even with Class", TransportLE, classicProps, false, false, TransportLE, true},
		{"LE initial requires connected", TransportLE, leProps, false, true, 0, false},
		{"LE initial connected", TransportLE, leProps, true, true, TransportLE, true},
		{"Classic event", TransportClassic, classicProps, false, false, TransportClassic, true},
		{"Classic ignores non-classic", TransportClassic, leProps, false, false, 0, false},
		{"All Classic initial", TransportAll, classicProps, false, true, TransportClassic, true},
		{"All LE initial connected", TransportAll, leProps, true, true, TransportLE, true},
		{"All LE initial disconnected", TransportAll, leProps, false, true, 0, false},
		{"All LE event", TransportAll, leProps, false, false, TransportLE, true},
		{"All Classic event", TransportAll, classicProps, false, false, TransportClassic, true},
	}
	for _, tc := range results {
		t.Run("result "+tc.name, func(t *testing.T) {
			got, ok := scanResultTransport(tc.transport, tc.props, tc.connected, tc.initial)
			if got != tc.want || ok != tc.wantOK {
				t.Fatalf("scanResultTransport(%v) = %v, %v; want %v, %v", tc.transport, got, ok, tc.want, tc.wantOK)
			}
		})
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
		if queryAdapterState(bus) == AdapterUnsupported {
			t.Skip("BlueZ has no adapter")
		}
		t.Fatal("Supported = false on Linux with a BlueZ adapter")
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
