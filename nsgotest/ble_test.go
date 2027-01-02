package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBLEModelIsolatedWithoutImportingBLE(t *testing.T) {
	app := Start(t, func(*core.Scope) core.Node { return core.View{} })
	host := driver.BLEFor(app.root)
	if host == nil {
		t.Fatal("driver.BLEFor(root) = nil")
	}
	if !host.Supported() {
		t.Fatal("default Supported() = false, want true")
	}

	app.SetBLEDevices(BLEDevice{
		ID:           "dev-1",
		Name:         "Sensor",
		RSSI:         -50,
		ServiceUUIDs: []string{"180d"},
		Services: []BLEService{{
			UUID:    "180d",
			Primary: true,
			Characteristics: []BLECharacteristic{{
				UUID:       "2a37",
				Properties: BLEPropertyRead | BLEPropertyWrite | BLEPropertyNotify,
				Value:      []byte{1, 2},
			}},
		}},
	})

	var results []driver.BLEScanResult
	stop, err := host.StartScan(driver.BLETransportLE, func(r driver.BLEScanResult) {
		results = append(results, r)
	}, nil)
	if err != nil {
		t.Fatalf("StartScan: %v", err)
	}
	if !app.BLEScanning() || len(results) != 1 || results[0].DeviceID != "dev-1" {
		t.Fatalf("scanning=%v results=%+v", app.BLEScanning(), results)
	}
	stop()
	if app.BLEScanning() {
		t.Fatal("BLEScanning = true after stop")
	}

	app.SetBLEState(BLEAdapterPoweredOff)
	if _, err := host.StartScan(driver.BLETransportLE, nil, nil); err != driver.BLEErrPoweredOff {
		t.Fatalf("StartScan when powered off = %v, want BLEErrPoweredOff", err)
	}

	app.SetBLESupported(false)
	if host.Supported() {
		t.Fatal("Supported() = true after SetBLESupported(false)")
	}
}
