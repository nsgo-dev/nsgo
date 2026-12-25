//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"tinygo.org/x/bluetooth"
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
	if res.Transport != TransportClassic || res.Name != "Classic headset" || res.RSSI != -51 || len(res.ServiceUUIDs) != 1 || !res.Connectable {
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
	if !ok || res.Transport != TransportLE || res.Name != "Heart rate monitor" || len(res.ManufacturerData) != 1 || res.ManufacturerData[0].CompanyID != 42 || !bytes.Equal(res.ManufacturerData[0].Data, []byte{1, 2}) {
		t.Fatalf("LE device = %+v", res)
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

type fakeBlueZObject struct {
	mu      sync.Mutex
	calls   []string
	handler func(ctx context.Context, method string, args ...any) error
}

func (f *fakeBlueZObject) CallWithContext(ctx context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	f.mu.Lock()
	f.calls = append(f.calls, method)
	h := f.handler
	f.mu.Unlock()
	var err error
	if h != nil {
		err = h(ctx, method, args...)
	}
	return &dbus.Call{Err: err}
}

func (f *fakeBlueZObject) methods() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

type fakeLinuxDevice struct {
	connected      atomic.Bool
	disconnects    atomic.Int32
	disconnectedCh chan struct{}
	once           sync.Once
}

func newFakeLinuxDevice() *fakeLinuxDevice {
	d := &fakeLinuxDevice{disconnectedCh: make(chan struct{})}
	d.connected.Store(true)
	return d
}

func (d *fakeLinuxDevice) Connected() (bool, error) {
	return d.connected.Load(), nil
}

func (d *fakeLinuxDevice) Disconnect() error {
	d.connected.Store(false)
	d.disconnects.Add(1)
	d.once.Do(func() { close(d.disconnectedCh) })
	return nil
}

func (d *fakeLinuxDevice) DiscoverServices([]bluetooth.UUID) ([]bluetooth.DeviceService, error) {
	return nil, nil
}

type testLinuxBackend struct {
	*linuxBackend
}

func (testLinuxBackend) supported() bool { return true }

func (testLinuxBackend) watchState(func(AdapterState)) func() { return func() {} }

func newTestLinuxBackend(obj bluezObject, connectDev func(bluetooth.Address) (linuxDevice, error), onDone func()) *linuxBackend {
	return &linuxBackend{
		adapterID:     "hci0",
		conns:         map[uint64]*linuxConn{},
		ads:           map[uint64]*linuxAdv{},
		servers:       map[uint64]*linuxServer{},
		bluezObjectFn: func(dbus.ObjectPath) (bluezObject, error) { return obj, nil },
		connectDevFn:  connectDev,
		connectDoneFn: onDone,
	}
}

func withLinuxBackend(t *testing.T, b *linuxBackend) (*nsgotest.App, *core.Scope) {
	t.Helper()
	backendMu.Lock()
	old := backendFactory
	backendFactory = func() platformBackend { return testLinuxBackend{linuxBackend: b} }
	backendMu.Unlock()
	t.Cleanup(func() {
		backendMu.Lock()
		backendFactory = old
		backendMu.Unlock()
	})
	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		return core.View{}
	})
	return app, root
}

func waitChan[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		var zero T
		t.Fatalf("timed out waiting for %s", what)
		return zero
	}
}

func TestLinuxConnectCloseAbortsInFlightBearer(t *testing.T) {
	bearerStarted := make(chan struct{})
	connectDone := make(chan struct{})
	var devConnectCalls atomic.Int32
	obj := &fakeBlueZObject{
		handler: func(ctx context.Context, method string, _ ...any) error {
			switch method {
			case "org.bluez.Bearer.LE1.Connect":
				close(bearerStarted)
				<-ctx.Done()
				return ctx.Err()
			case "org.bluez.Bearer.LE1.Disconnect":
				return nil
			default:
				return nil
			}
		},
	}
	b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
		devConnectCalls.Add(1)
		return newFakeLinuxDevice(), nil
	}, func() { close(connectDone) })
	app, root := withLinuxBackend(t, b)

	devID := encodeDeviceID("12:34:56:78:9A:BC")
	var conn *Connection
	var states []ConnectionState
	var discoverErr error
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, devID, ConnectionOptions{
			Timeout: 10 * time.Second,
			OnState: func(st ConnectionState, _ error) {
				states = append(states, st)
			},
		})
		if err != nil {
			t.Fatalf("Connect = %v", err)
		}
		if err := conn.DiscoverServices(func(_ []Service, err error) {
			discoverErr = err
		}); err != nil {
			t.Fatalf("DiscoverServices = %v", err)
		}
	})
	app.Settle()
	waitChan(t, bearerStarted, "Bearer.LE1.Connect to start")

	app.PostTest(func() { conn.Close() })
	app.Settle()
	waitChan(t, connectDone, "connect goroutine to finish")

	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) {
		t.Fatalf("after Close state=%v err=%v, want Disconnected and ErrClosed", conn.State(), conn.Err())
	}
	if !errors.Is(discoverErr, ErrClosed) {
		t.Fatalf("queued DiscoverServices err = %v, want ErrClosed", discoverErr)
	}
	if len(states) != 1 || states[0] != ConnectionDisconnected {
		t.Fatalf("states = %v, want [Disconnected]", states)
	}
	if devConnectCalls.Load() != 0 {
		t.Fatalf("device connect called %d times after bearer cancel, want 0", devConnectCalls.Load())
	}
	wantMethods := []string{"org.bluez.Bearer.LE1.Connect", "org.bluez.Bearer.LE1.Disconnect"}
	if got := obj.methods(); !slices.Equal(got, wantMethods) {
		t.Fatalf("D-Bus calls = %v, want %v", got, wantMethods)
	}
}

func TestLinuxConnectCloseAbortsInFlightPreferredBearerWithoutDisconnect(t *testing.T) {
	setStarted := make(chan struct{})
	connectDone := make(chan struct{})
	var devConnectCalls atomic.Int32
	obj := &fakeBlueZObject{
		handler: func(ctx context.Context, method string, _ ...any) error {
			switch method {
			case "org.bluez.Bearer.LE1.Connect":
				return dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownInterface"}
			case "org.freedesktop.DBus.Properties.Set":
				close(setStarted)
				<-ctx.Done()
				return ctx.Err()
			default:
				return nil
			}
		},
	}
	b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
		devConnectCalls.Add(1)
		return newFakeLinuxDevice(), nil
	}, func() { close(connectDone) })
	app, root := withLinuxBackend(t, b)

	var conn *Connection
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, encodeDeviceID("12:34:56:78:9A:BC"), ConnectionOptions{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Connect = %v", err)
		}
	})
	app.Settle()
	waitChan(t, setStarted, "PreferredBearer set to start")

	app.PostTest(func() { conn.Close() })
	app.Settle()
	waitChan(t, connectDone, "connect goroutine to finish")

	if devConnectCalls.Load() != 0 {
		t.Fatalf("device connect called %d times, want 0", devConnectCalls.Load())
	}
	wantMethods := []string{"org.bluez.Bearer.LE1.Connect", "org.freedesktop.DBus.Properties.Set"}
	if got := obj.methods(); !slices.Equal(got, wantMethods) {
		t.Fatalf("D-Bus calls = %v, want %v (no Disconnect should run before connect starts)", got, wantMethods)
	}
}

func TestLinuxConnectCloseAbortsInFlightDeviceConnect(t *testing.T) {
	devStarted := make(chan struct{})
	releaseDev := make(chan struct{})
	connectDone := make(chan struct{})
	lateDev := newFakeLinuxDevice()
	obj := &fakeBlueZObject{
		handler: func(_ context.Context, method string, _ ...any) error {
			switch method {
			case "org.bluez.Bearer.LE1.Connect":
				return dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownInterface"}
			case "org.freedesktop.DBus.Properties.Set":
				return nil
			case "org.bluez.Device1.Disconnect":
				return nil
			default:
				return nil
			}
		},
	}
	b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
		close(devStarted)
		<-releaseDev
		return lateDev, nil
	}, func() { close(connectDone) })
	app, root := withLinuxBackend(t, b)

	var conn *Connection
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, encodeDeviceID("12:34:56:78:9A:BC"), ConnectionOptions{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Connect = %v", err)
		}
	})
	app.Settle()
	waitChan(t, devStarted, "device connect to start")

	app.PostTest(func() { conn.Close() })
	app.Settle()
	waitChan(t, connectDone, "connect goroutine to finish")

	wantMethods := []string{
		"org.bluez.Bearer.LE1.Connect",
		"org.freedesktop.DBus.Properties.Set",
		"org.bluez.Device1.Disconnect",
	}
	if got := obj.methods(); !slices.Equal(got, wantMethods) {
		t.Fatalf("D-Bus calls = %v, want %v", got, wantMethods)
	}
	// If the underlying TinyGo connect still completes afterward, its handle must also be disconnected.
	close(releaseDev)
	waitChan(t, lateDev.disconnectedCh, "late device disconnect")
}

func TestLinuxConnectBearerFailureDoesNotDisconnect(t *testing.T) {
	cases := []struct {
		name      string
		bearerErr error
		checkErr  func(t *testing.T, err error)
	}{
		{
			name:      "powered_off",
			bearerErr: dbus.Error{Name: "org.bluez.Error.NotReady", Body: []any{"Resource Not Ready"}},
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrPoweredOff) {
					t.Fatalf("err = %v, want ErrPoweredOff", err)
				}
			},
		},
		{
			name:      "unknown_device",
			bearerErr: ErrUnknownDevice,
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrUnknownDevice) {
					t.Fatalf("err = %v, want ErrUnknownDevice", err)
				}
			},
		},
		{
			name:      "does_not_exist",
			bearerErr: dbus.Error{Name: "org.bluez.Error.DoesNotExist", Body: []any{"Does Not Exist"}},
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrNotFound) {
					t.Fatalf("err = %v, want ErrNotFound", err)
				}
			},
		},
		{
			name:      "permission_access_denied",
			bearerErr: dbus.Error{Name: "org.freedesktop.DBus.Error.AccessDenied", Body: []any{"Access Denied"}},
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrDenied) {
					t.Fatalf("err = %v, want ErrDenied", err)
				}
			},
		},
		{
			name:      "permission_not_permitted",
			bearerErr: dbus.Error{Name: "org.bluez.Error.NotPermitted", Body: []any{"Not Permitted"}},
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrDenied) {
					t.Fatalf("err = %v, want ErrDenied", err)
				}
			},
		},
		{
			name:      "already_connected",
			bearerErr: dbus.Error{Name: "org.bluez.Error.AlreadyConnected", Body: []any{"Already Connected"}},
			checkErr: func(t *testing.T, err error) {
				de, ok := errors.AsType[dbus.Error](err)
				if !ok || de.Name != "org.bluez.Error.AlreadyConnected" {
					t.Fatalf("err = %v, want org.bluez.Error.AlreadyConnected", err)
				}
			},
		},
		{
			name:      "busy",
			bearerErr: dbus.Error{Name: "org.bluez.Error.InProgress", Body: []any{"Operation already in progress"}},
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, ErrBusy) {
					t.Fatalf("err = %v, want ErrBusy", err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			connectDone := make(chan struct{})
			stateCh := make(chan error, 1)
			var devConnectCalls atomic.Int32
			obj := &fakeBlueZObject{
				handler: func(_ context.Context, method string, _ ...any) error {
					if method == "org.bluez.Bearer.LE1.Connect" {
						return tc.bearerErr
					}
					return nil
				},
			}
			b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
				devConnectCalls.Add(1)
				return newFakeLinuxDevice(), nil
			}, func() { close(connectDone) })

			_, _, err := b.connect(encodeDeviceID("12:34:56:78:9A:BC"), TransportLE, time.Second, func(st ConnectionState, err error) {
				if st == ConnectionDisconnected {
					stateCh <- err
				}
			})
			if err != nil {
				t.Fatalf("connect = %v", err)
			}
			gotErr := waitChan(t, stateCh, "disconnected callback")
			waitChan(t, connectDone, "connect goroutine to finish")
			tc.checkErr(t, gotErr)
			if devConnectCalls.Load() != 0 {
				t.Fatalf("device connect called %d times, want 0", devConnectCalls.Load())
			}
			wantMethods := []string{"org.bluez.Bearer.LE1.Connect"}
			if got := obj.methods(); !slices.Equal(got, wantMethods) {
				t.Fatalf("D-Bus calls = %v, want %v (must not disconnect on bearer connect error)", got, wantMethods)
			}
		})
	}
}

func TestLinuxConnectDeviceFailureAfterUnsupportedBearerDoesNotDisconnect(t *testing.T) {
	cases := []struct {
		name   string
		devErr error
	}{
		{name: "powered_off", devErr: dbus.Error{Name: "org.bluez.Error.NotReady"}},
		{name: "unknown_device", devErr: ErrUnknownDevice},
		{name: "permission", devErr: dbus.Error{Name: "org.bluez.Error.NotPermitted"}},
		{name: "already_connected", devErr: dbus.Error{Name: "org.bluez.Error.AlreadyConnected"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			connectDone := make(chan struct{})
			stateCh := make(chan error, 1)
			obj := &fakeBlueZObject{
				handler: func(_ context.Context, method string, _ ...any) error {
					if method == "org.bluez.Bearer.LE1.Connect" {
						return dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownInterface"}
					}
					return nil
				},
			}
			b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
				return nil, tc.devErr
			}, func() { close(connectDone) })

			_, _, err := b.connect(encodeDeviceID("12:34:56:78:9A:BC"), TransportLE, time.Second, func(st ConnectionState, err error) {
				if st == ConnectionDisconnected {
					stateCh <- err
				}
			})
			if err != nil {
				t.Fatalf("connect = %v", err)
			}
			waitChan(t, stateCh, "disconnected callback")
			waitChan(t, connectDone, "connect goroutine to finish")
			wantMethods := []string{"org.bluez.Bearer.LE1.Connect", "org.freedesktop.DBus.Properties.Set"}
			if got := obj.methods(); !slices.Equal(got, wantMethods) {
				t.Fatalf("D-Bus calls = %v, want %v (must not disconnect on device connect failure)", got, wantMethods)
			}
		})
	}
}

func TestLinuxConnectBearerTimeoutDisconnectsWithoutDeviceFallbackOnNotConnected(t *testing.T) {
	connectDone := make(chan struct{})
	stateCh := make(chan error, 1)
	obj := &fakeBlueZObject{
		handler: func(ctx context.Context, method string, _ ...any) error {
			switch method {
			case "org.bluez.Bearer.LE1.Connect":
				<-ctx.Done()
				return ctx.Err()
			case "org.bluez.Bearer.LE1.Disconnect":
				return dbus.Error{Name: "org.bluez.Error.NotConnected"}
			default:
				return nil
			}
		},
	}
	b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
		t.Error("device connect should not run after bearer timeout")
		return nil, errors.New("unexpected")
	}, func() { close(connectDone) })

	_, _, err := b.connect(encodeDeviceID("12:34:56:78:9A:BC"), TransportLE, 25*time.Millisecond, func(st ConnectionState, err error) {
		if st == ConnectionDisconnected {
			stateCh <- err
		}
	})
	if err != nil {
		t.Fatalf("connect = %v", err)
	}
	gotErr := waitChan(t, stateCh, "timeout callback")
	waitChan(t, connectDone, "connect goroutine to finish")
	if !errors.Is(gotErr, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", gotErr)
	}
	wantMethods := []string{"org.bluez.Bearer.LE1.Connect", "org.bluez.Bearer.LE1.Disconnect"}
	if got := obj.methods(); !slices.Equal(got, wantMethods) {
		t.Fatalf("D-Bus calls = %v, want %v", got, wantMethods)
	}
}

func TestLinuxConnectDeviceFailureAfterBearerConnectReleasesBearer(t *testing.T) {
	connectDone := make(chan struct{})
	stateCh := make(chan error, 1)
	obj := &fakeBlueZObject{
		handler: func(_ context.Context, _ string, _ ...any) error {
			return nil
		},
	}
	b := newTestLinuxBackend(obj, func(bluetooth.Address) (linuxDevice, error) {
		return nil, errors.New("tinygo connect failed")
	}, func() { close(connectDone) })

	_, _, err := b.connect(encodeDeviceID("12:34:56:78:9A:BC"), TransportLE, time.Second, func(st ConnectionState, err error) {
		if st == ConnectionDisconnected {
			stateCh <- err
		}
	})
	if err != nil {
		t.Fatalf("connect = %v", err)
	}
	waitChan(t, stateCh, "disconnected callback")
	waitChan(t, connectDone, "connect goroutine to finish")
	wantMethods := []string{"org.bluez.Bearer.LE1.Connect", "org.bluez.Bearer.LE1.Disconnect"}
	if got := obj.methods(); !slices.Equal(got, wantMethods) {
		t.Fatalf("D-Bus calls = %v, want %v", got, wantMethods)
	}
}
