package ble

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type fakeBackend struct {
	mu             sync.Mutex
	supportedFlag  bool
	setPoweredFn   func(bool) error
	watchFn        func(func(AdapterState)) func()
	scanFn         func(ScanOptions, func(ScanResult), func(error)) (func(), error)
	scanAllFn      func(ScanOptions, func(ScanResult), func(error)) (func(), error)
	devicesFn      func() ([]Device, error)
	watchDevicesFn func(func()) func()
	connectFn      func(DeviceID, Transport, time.Duration, func(ConnectionState, error)) (uint64, func() error, error)
	disconnectFn   func(DeviceID) error
	forgetFn       func(DeviceID) error
	servicesFn     func(uint64, func([]serviceInfo, error)) error
	charsFn        func(uint64, uint64, func([]characteristicInfo, error)) error
	readFn         func(uint64, uint64, func([]byte, error)) error
	writeFn        func(uint64, uint64, []byte, bool, func(error)) error
	subscribeFn    func(uint64, uint64, func([]byte), func(error)) (func() error, error)
	maxWrite       int
	advertiseFn    func(AdvertiseOptions, func(error)) (func() error, error)
	serverFn       func([]localServiceInfo, func(error)) (uint64, func() error, error)
	notifyFn       func(uint64, uint64, []byte) error
	closeFn        func()
}

func (f *fakeBackend) supported() bool { return f.supportedFlag }

func (f *fakeBackend) setPowered(on bool) error {
	if f.setPoweredFn != nil {
		return f.setPoweredFn(on)
	}
	return ErrUnsupported
}

func (f *fakeBackend) watchState(fn func(AdapterState)) func() {
	if f.watchFn != nil {
		return f.watchFn(fn)
	}
	return func() {}
}

func (f *fakeBackend) startScan(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	if f.scanFn != nil {
		return f.scanFn(opts, onResult, onEnded)
	}
	return nil, ErrUnsupported
}

func (f *fakeBackend) startScanAll(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	if f.scanAllFn != nil {
		return f.scanAllFn(opts, onResult, onEnded)
	}
	return nil, ErrUnsupported
}

func (f *fakeBackend) listDevices() ([]Device, error) {
	if f.devicesFn != nil {
		return f.devicesFn()
	}
	return nil, ErrUnsupported
}

func (f *fakeBackend) watchDevices(fn func()) func() {
	if f.watchDevicesFn != nil {
		return f.watchDevicesFn(fn)
	}
	return func() {}
}

func (f *fakeBackend) connect(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
	if f.connectFn != nil {
		return f.connectFn(device, transport, timeout, onState)
	}
	return 0, nil, ErrUnsupported
}

func (f *fakeBackend) disconnectDevice(device DeviceID) error {
	if f.disconnectFn != nil {
		return f.disconnectFn(device)
	}
	return ErrUnsupported
}

func (f *fakeBackend) forgetDevice(device DeviceID) error {
	if f.forgetFn != nil {
		return f.forgetFn(device)
	}
	return ErrUnsupported
}

func (f *fakeBackend) discoverServices(conn uint64, done func([]serviceInfo, error)) error {
	if f.servicesFn != nil {
		return f.servicesFn(conn, done)
	}
	done(nil, ErrUnsupported)
	return nil
}

func (f *fakeBackend) discoverCharacteristics(conn, service uint64, done func([]characteristicInfo, error)) error {
	if f.charsFn != nil {
		return f.charsFn(conn, service, done)
	}
	done(nil, ErrUnsupported)
	return nil
}

func (f *fakeBackend) read(conn, characteristic uint64, done func([]byte, error)) error {
	if f.readFn != nil {
		return f.readFn(conn, characteristic, done)
	}
	done(nil, ErrUnsupported)
	return nil
}

func (f *fakeBackend) write(conn, characteristic uint64, data []byte, withoutResponse bool, done func(error)) error {
	if f.writeFn != nil {
		return f.writeFn(conn, characteristic, data, withoutResponse, done)
	}
	done(ErrUnsupported)
	return nil
}

func (f *fakeBackend) maxWriteLength(uint64) int {
	if f.maxWrite > 0 {
		return f.maxWrite
	}
	return 20
}

func (f *fakeBackend) subscribe(conn, characteristic uint64, onValue func([]byte), onEnded func(error)) (func() error, error) {
	if f.subscribeFn != nil {
		return f.subscribeFn(conn, characteristic, onValue, onEnded)
	}
	return nil, ErrUnsupported
}

func (f *fakeBackend) startAdvertising(opts AdvertiseOptions, onEnded func(error)) (func() error, error) {
	if f.advertiseFn != nil {
		return f.advertiseFn(opts, onEnded)
	}
	return nil, ErrUnsupported
}

func (f *fakeBackend) startServer(services []localServiceInfo, onReady func(error)) (uint64, func() error, error) {
	if f.serverFn != nil {
		return f.serverFn(services, onReady)
	}
	return 0, nil, ErrUnsupported
}

func (f *fakeBackend) notify(server, characteristic uint64, data []byte) error {
	if f.notifyFn != nil {
		return f.notifyFn(server, characteristic, data)
	}
	return nil
}

func (f *fakeBackend) close() {
	if f.closeFn != nil {
		f.closeFn()
	}
}

func withFake(t *testing.T, fb *fakeBackend) {
	t.Helper()
	backendMu.Lock()
	old := backendFactory
	backendFactory = func() platformBackend { return fb }
	backendMu.Unlock()
	t.Cleanup(func() {
		backendMu.Lock()
		backendFactory = old
		backendMu.Unlock()
	})
}

func startTest(t *testing.T, fb *fakeBackend) (*nsgotest.App, *core.Scope) {
	t.Helper()
	withFake(t, fb)
	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		return core.View{}
	})
	return app, root
}

func TestUUIDParseAndString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"180d", "0000180d-0000-1000-8000-00805f9b34fb"},
		{"180D", "0000180d-0000-1000-8000-00805f9b34fb"},
		{"2A37", "00002a37-0000-1000-8000-00805f9b34fb"},
		{"12345678", "12345678-0000-1000-8000-00805f9b34fb"},
		{"12345678-1234-5678-1234-56789abcdef0", "12345678-1234-5678-1234-56789abcdef0"},
	}
	for _, tc := range cases {
		u, err := ParseUUID(tc.in)
		if err != nil {
			t.Fatalf("ParseUUID(%q): %v", tc.in, err)
		}
		if got := u.String(); got != tc.want {
			t.Errorf("ParseUUID(%q).String() = %q, want %q", tc.in, got, tc.want)
		}
	}
	if _, err := ParseUUID("zzzz"); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("invalid UUID err = %v, want ErrInvalidOptions", err)
	}
}

type denyAccess struct{}

func (denyAccess) Allows(core.AccessRequest) bool { return false }
func (denyAccess) WebHosts() []string             { return nil }

func TestAccessIsChecked(t *testing.T) {
	fb := &fakeBackend{supportedFlag: true}
	app, root := startTest(t, fb)
	child := root.Child()
	child.ProvideAccess(denyAccess{})
	var errs [5]error
	app.PostTest(func() {
		_, errs[0] = StartScan(child, ScanOptions{}, nil, nil)
		_, errs[1] = Connect(child, "ble1:bad", ConnectionOptions{})
		_, errs[2] = StartAdvertising(child, AdvertiseOptions{Name: "x"}, nil)
		_, errs[3] = StartServer(child, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180d"), Primary: true,
			Characteristics: []*LocalCharacteristic{NewLocalCharacteristic(CharacteristicSpec{UUID: MustParseUUID("2a37")})},
		}}}, nil)
		errs[4] = SetPowered(child, true, nil)
	})
	app.Settle()
	for i, err := range errs {
		if core.ErrorCode(err) != core.CodeAccessDenied {
			t.Errorf("access check %d err = %v, want AccessDenied", i, err)
		}
	}
	child.Dispose()
}

func TestStateTrackedAndChangeCallback(t *testing.T) {
	var watchCb func(AdapterState)
	watchStopped := false
	fb := &fakeBackend{
		supportedFlag: true,
		watchFn: func(fn func(AdapterState)) func() {
			watchCb = fn
			return func() { watchStopped = true }
		},
	}
	app, root := startTest(t, fb)
	var graphRoot *core.Scope
	app.PostTest(func() {
		graphRoot, _, _ = core.FrameState(root)
	})
	app.Settle()
	var initial AdapterState
	var changes []AdapterState
	var reactive []AdapterState
	app.PostTest(func() {
		initial = State(root)
		OnStateChange(root, func(s AdapterState) { changes = append(changes, s) })
		root.Effect(func() { reactive = append(reactive, State(root)) })
	})
	app.Settle()
	if initial != AdapterUnknown {
		t.Fatalf("initial State = %v, want Unknown", initial)
	}
	watchCb(AdapterPoweredOn)
	app.Settle()
	app.PostTest(func() {
		if got := State(root); got != AdapterPoweredOn {
			t.Errorf("State = %v, want PoweredOn", got)
		}
	})
	app.Settle()
	if len(changes) != 1 || changes[0] != AdapterPoweredOn {
		t.Fatalf("state changes = %v, want [PoweredOn]", changes)
	}
	if len(reactive) < 2 || reactive[len(reactive)-1] != AdapterPoweredOn {
		t.Fatalf("reactive states = %v, want final PoweredOn", reactive)
	}
	watchStopped = false
	graphRoot.Dispose()
	if !watchStopped {
		t.Fatal("disposing the app did not stop the state watcher")
	}
}

func TestAdapterOffStopsHandles(t *testing.T) {
	var watchCb func(AdapterState)
	var scanEndCb, advEndCb func(error)
	var connStateCb func(ConnectionState, error)
	var mu sync.Mutex
	var scanStopped, advStopped, serverStopped bool
	fb := &fakeBackend{supportedFlag: true}
	fb.watchFn = func(fn func(AdapterState)) func() {
		watchCb = fn
		return func() {}
	}
	fb.scanFn = func(_ ScanOptions, _ func(ScanResult), onEnded func(error)) (func(), error) {
		scanEndCb = onEnded
		return func() { mu.Lock(); scanStopped = true; mu.Unlock() }, nil
	}
	fb.connectFn = func(_ DeviceID, _ Transport, _ time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
		connStateCb = onState
		return 7, func() error { return nil }, nil
	}
	fb.advertiseFn = func(_ AdvertiseOptions, onEnded func(error)) (func() error, error) {
		advEndCb = onEnded
		return func() error { mu.Lock(); advStopped = true; mu.Unlock(); return nil }, nil
	}
	fb.serverFn = func(_ []localServiceInfo, onReady func(error)) (uint64, func() error, error) {
		onReady(nil)
		return 9, func() error { mu.Lock(); serverStopped = true; mu.Unlock(); return nil }, nil
	}
	app, root := startTest(t, fb)
	var scan *Scan
	var conn *Connection
	var adv *Advertising
	var local *LocalCharacteristic
	var scanEnd, advEnd, connErr error
	var connState ConnectionState
	app.PostTest(func() {
		scan, _ = StartScan(root, ScanOptions{}, nil, func(err error) { scanEnd = err })
		conn, _ = Connect(root, "ble1:dev", ConnectionOptions{OnState: func(st ConnectionState, err error) {
			connState, connErr = st, err
		}})
		adv, _ = StartAdvertising(root, AdvertiseOptions{Name: "NSGo"}, func(err error) { advEnd = err })
		local = NewLocalCharacteristic(CharacteristicSpec{UUID: MustParseUUID("2a37"), Properties: PropertyRead | PropertyNotify})
		_, _ = StartServer(root, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180d"), Primary: true, Characteristics: []*LocalCharacteristic{local},
		}}}, func(error) {})
	})
	app.Settle()
	if scan == nil || conn == nil || adv == nil || local == nil || connStateCb == nil || scanEndCb == nil || advEndCb == nil {
		t.Fatal("handles did not start")
	}
	app.PostTest(func() { conn.backendState(ConnectionConnected, nil) })
	app.Settle()
	if conn.State() != ConnectionConnected {
		t.Fatalf("conn state before power off = %v", conn.State())
	}
	watchCb(AdapterPoweredOff)
	app.Settle()
	app.PostTest(func() {
		if got := State(root); got != AdapterPoweredOff {
			t.Errorf("State = %v, want PoweredOff", got)
		}
		if conn.State() != ConnectionDisconnected {
			t.Errorf("conn state = %v, want Disconnected", conn.State())
		}
		if !errors.Is(conn.Err(), ErrPoweredOff) {
			t.Errorf("conn Err = %v, want ErrPoweredOff", conn.Err())
		}
		if !errors.Is(connErr, ErrPoweredOff) || connState != ConnectionDisconnected {
			t.Errorf("conn callback = %v, %v, want Disconnected, ErrPoweredOff", connState, connErr)
		}
		if !errors.Is(scanEnd, ErrPoweredOff) {
			t.Errorf("scan end = %v, want ErrPoweredOff", scanEnd)
		}
		if !errors.Is(advEnd, ErrPoweredOff) || !errors.Is(adv.Err(), ErrPoweredOff) {
			t.Errorf("advertise end = %v, Err = %v, want ErrPoweredOff", advEnd, adv.Err())
		}
		if err := local.Notify([]byte{1}); !errors.Is(err, ErrClosed) {
			t.Errorf("Notify after power off = %v, want ErrClosed", err)
		}
	})
	mu.Lock()
	if !scanStopped || !advStopped || !serverStopped {
		t.Errorf("backend stops: scan=%v adv=%v server=%v, want all true", scanStopped, advStopped, serverStopped)
	}
	mu.Unlock()
}

func TestSetPoweredForwardsAndReports(t *testing.T) {
	var calls []bool
	fb := &fakeBackend{supportedFlag: true}
	fb.setPoweredFn = func(on bool) error {
		calls = append(calls, on)
		if !on {
			return ErrDenied
		}
		return nil
	}
	app, root := startTest(t, fb)
	done := make(chan error, 4)
	var syncErr error
	app.PostTest(func() {
		syncErr = SetPowered(root, true, func(err error) { done <- err })
	})
	app.Settle()
	if syncErr != nil {
		t.Fatalf("SetPowered(on) = %v", syncErr)
	}
	wait := func() error {
		t.Helper()
		var got error
		var ok bool
		app.WaitUntil(5*time.Second, func() bool {
			select {
			case got, ok = <-done:
				return true
			default:
				return false
			}
		})
		if !ok {
			t.Fatal("SetPowered callback did not run")
		}
		return got
	}
	if err := wait(); err != nil {
		t.Fatalf("SetPowered(on) done err = %v, want nil", err)
	}
	app.PostTest(func() {
		syncErr = SetPowered(root, false, func(err error) { done <- err })
	})
	app.Settle()
	if syncErr != nil {
		t.Fatalf("SetPowered(off) = %v", syncErr)
	}
	if err := wait(); !errors.Is(err, ErrDenied) {
		t.Fatalf("SetPowered(off) done err = %v, want ErrDenied", err)
	}
	// A denied permission fails through done without calling the backend.
	app.Permissions[core.PermissionBluetooth] = core.PermissionDenied
	app.PostTest(func() {
		syncErr = SetPowered(root, true, func(err error) { done <- err })
	})
	app.Settle()
	if syncErr != nil {
		t.Fatalf("denied SetPowered = %v", syncErr)
	}
	if err := wait(); !errors.Is(err, ErrDenied) {
		t.Fatalf("denied SetPowered done err = %v, want ErrDenied", err)
	}
	if len(calls) != 2 || !calls[0] || calls[1] {
		t.Fatalf("backend calls = %v, want [true false]", calls)
	}
}

func TestSetPoweredUnsupported(t *testing.T) {
	fb := &fakeBackend{}
	app, root := startTest(t, fb)
	var err error
	app.PostTest(func() { err = SetPowered(root, true, nil) })
	app.Settle()
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("SetPowered unsupported = %v, want ErrUnsupported", err)
	}
}

func TestDevicesListsAndReports(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	fb := &fakeBackend{supportedFlag: true}
	fb.devicesFn = func() ([]Device, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return []Device{{DeviceID: "ble1:dev", Name: "Pad", Transport: TransportClassic, Connected: true, Paired: true}}, nil
	}
	app, root := startTest(t, fb)
	type result struct {
		list []Device
		err  error
	}
	done := make(chan result, 4)
	wait := func() result {
		t.Helper()
		var got result
		var ok bool
		app.WaitUntil(5*time.Second, func() bool {
			select {
			case got = <-done:
				ok = true
				return true
			default:
				return false
			}
		})
		if !ok {
			t.Fatal("Devices callback did not run")
		}
		return got
	}
	var syncErr error
	app.PostTest(func() {
		syncErr = Devices(root, func(list []Device, err error) { done <- result{list, err} })
	})
	app.Settle()
	if syncErr != nil {
		t.Fatalf("Devices = %v", syncErr)
	}
	got := wait()
	if got.err != nil || len(got.list) != 1 || got.list[0].DeviceID != "ble1:dev" || !got.list[0].Connected {
		t.Fatalf("Devices result = %+v, err = %v", got.list, got.err)
	}
	// A denied permission reports through done without calling the backend.
	app.Permissions[core.PermissionBluetooth] = core.PermissionDenied
	app.PostTest(func() {
		syncErr = Devices(root, func(list []Device, err error) { done <- result{list, err} })
	})
	app.Settle()
	if syncErr != nil {
		t.Fatalf("denied Devices = %v", syncErr)
	}
	if got := wait(); !errors.Is(got.err, ErrDenied) || got.list != nil {
		t.Fatalf("denied Devices result = %+v, err = %v", got.list, got.err)
	}
	mu.Lock()
	if calls != 1 {
		t.Fatalf("backend list calls = %d, want 1", calls)
	}
	mu.Unlock()
}

func TestDevicesAccessAndUnsupported(t *testing.T) {
	fb := &fakeBackend{supportedFlag: true}
	app, root := startTest(t, fb)
	child := root.Child()
	child.ProvideAccess(denyAccess{})
	var accessErr error
	app.PostTest(func() { accessErr = Devices(child, nil) })
	app.Settle()
	if core.ErrorCode(accessErr) != core.CodeAccessDenied {
		t.Fatalf("Devices access err = %v, want AccessDenied", accessErr)
	}
	child.Dispose()

	unsupported := &fakeBackend{}
	app2, root2 := startTest(t, unsupported)
	var err error
	app2.PostTest(func() { err = Devices(root2, nil) })
	app2.Settle()
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Devices unsupported = %v, want ErrUnsupported", err)
	}
}

func TestOnDevicesChange(t *testing.T) {
	var mu sync.Mutex
	var devices []Device
	changed := make(chan struct{}, 4)
	fb := &fakeBackend{supportedFlag: true}
	fb.devicesFn = func() ([]Device, error) {
		mu.Lock()
		defer mu.Unlock()
		return append([]Device(nil), devices...), nil
	}
	var watchCb func()
	stopped := false
	fb.watchDevicesFn = func(fn func()) func() {
		watchCb = fn
		return func() { stopped = true }
	}
	app, root := startTest(t, fb)
	var got [][]Device
	var graphRoot *core.Scope
	app.PostTest(func() {
		graphRoot, _, _ = core.FrameState(root)
		mu.Lock()
		devices = []Device{{DeviceID: "ble1:a", Name: "Pad", Connected: true}}
		mu.Unlock()
		OnDevicesChange(root, func(list []Device) {
			got = append(got, list)
			changed <- struct{}{}
		})
	})
	app.Settle()
	app.WaitUntil(5*time.Second, func() bool {
		select {
		case <-changed:
			return true
		default:
			return false
		}
	})
	app.PostTest(func() {
		mu.Lock()
		devices = []Device{{DeviceID: "ble1:a", Name: "Pad", Connected: false, Trusted: true}}
		mu.Unlock()
		if watchCb != nil {
			watchCb()
		}
	})
	app.WaitUntil(5*time.Second, func() bool {
		select {
		case <-changed:
			return true
		default:
			return false
		}
	})
	app.PostTest(func() {
		if len(got) != 2 || !got[0][0].Connected || got[1][0].Connected || !got[1][0].Trusted {
			t.Errorf("OnDevicesChange lists = %+v", got)
		}
	})
	app.Settle()
	if graphRoot == nil {
		t.Fatal("no graph root")
	}
	graphRoot.Dispose()
	if !stopped {
		t.Fatal("disposing the app did not stop the device watcher")
	}
}

func TestScanReplaceAndFilters(t *testing.T) {
	var mu sync.Mutex
	var starts int
	var stopCalls int
	var received []ScanResult
	var ended []error
	var currentResult func(ScanResult)
	fb := &fakeBackend{
		supportedFlag: true,
		scanFn: func(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
			mu.Lock()
			starts++
			currentResult = onResult
			mu.Unlock()
			return func() { mu.Lock(); stopCalls++; mu.Unlock() }, nil
		},
	}
	app, root := startTest(t, fb)
	var first, second *Scan
	opts := ScanOptions{
		Services: []UUID{MustParseUUID("180d")},
		Name:     func(name string) bool { return strings.HasPrefix(name, "Polar") },
	}
	app.PostTest(func() {
		first, _ = StartScan(root, opts, func(r ScanResult) { received = append(received, r) }, func(err error) { ended = append(ended, err) })
	})
	app.Settle()
	app.PostTest(func() {
		var err error
		second, err = StartScan(root, opts, func(r ScanResult) { received = append(received, r) }, func(err error) { ended = append(ended, err) })
		if err != nil || second == nil {
			t.Fatalf("second StartScan = %v, %v", second, err)
		}
	})
	app.Settle()
	if len(ended) != 1 || ended[0] != nil {
		t.Fatalf("replaced scan ended = %v, want [nil]", ended)
	}
	mu.Lock()
	res := currentResult
	startsNow := starts
	stopBefore := stopCalls
	mu.Unlock()
	if startsNow != 2 || stopBefore < 1 || res == nil {
		t.Fatalf("starts=%d stops=%d callback=%v", startsNow, stopBefore, res != nil)
	}
	res(ScanResult{
		DeviceID: "ble1:abc", Name: "Polar H10", RSSI: -45,
		ServiceUUIDs:     []UUID{MustParseUUID("180d")},
		ManufacturerData: []ManufacturerData{{CompanyID: 1, Data: []byte{1, 2}}},
	})
	res(ScanResult{DeviceID: "ble1:def", Name: "Other", ServiceUUIDs: []UUID{MustParseUUID("180d")}})
	app.Settle()
	if len(received) != 1 || received[0].Name != "Polar H10" || received[0].RSSI != -45 {
		t.Fatalf("filtered results = %+v", received)
	}
	app.PostTest(func() { second.Stop(); second.Stop() })
	app.Settle()
	if len(ended) != 2 || ended[1] != nil {
		t.Fatalf("Stop ended = %v, want append nil", ended)
	}
	if second.Err() != nil {
		t.Fatalf("Scan.Err after Stop = %v, want nil", second.Err())
	}
	_ = first
}

func TestScanPermissionDenied(t *testing.T) {
	backendCalled := false
	fb := &fakeBackend{
		supportedFlag: true,
		scanFn: func(ScanOptions, func(ScanResult), func(error)) (func(), error) {
			backendCalled = true
			return func() {}, nil
		},
	}
	app, root := startTest(t, fb)
	app.Permissions[core.PermissionBluetooth] = core.PermissionDenied
	var ended error
	app.PostTest(func() {
		_, _ = StartScan(root, ScanOptions{}, nil, func(err error) { ended = err })
	})
	app.Settle()
	if !errors.Is(ended, ErrDenied) {
		t.Fatalf("denied scan ended = %v, want ErrDenied", ended)
	}
	if backendCalled {
		t.Fatal("backend started a scan without permission")
	}
}

func TestConnectionFlowAndGATT(t *testing.T) {
	var mu sync.Mutex
	var connCb func(ConnectionState, error)
	var serviceConn uint64
	var discoveredCh uint64
	var readData = []byte{0x10, 0x20}
	var written []byte
	var writtenWithoutResponse bool
	var writeDone error
	var subValues []func([]byte)
	var subStopped bool
	fb := &fakeBackend{
		supportedFlag: true,
		maxWrite:      20,
		connectFn: func(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
			if device != "ble1:device" {
				return 0, nil, ErrUnknownDevice
			}
			connCb = onState
			return 7, func() error { return nil }, nil
		},
		servicesFn: func(conn uint64, done func([]serviceInfo, error)) error {
			serviceConn = conn
			done([]serviceInfo{{UUID: MustParseUUID("180d"), Primary: true, handle: 11}}, nil)
			return nil
		},
		charsFn: func(conn, service uint64, done func([]characteristicInfo, error)) error {
			done([]characteristicInfo{
				{UUID: MustParseUUID("2a37"), ServiceUUID: MustParseUUID("180d"), Properties: PropertyRead | PropertyWrite | PropertyWriteWithoutResponse | PropertyNotify, handle: 21},
				{UUID: MustParseUUID("2a38"), ServiceUUID: MustParseUUID("180d"), Properties: PropertyRead, handle: 22},
			}, nil)
			return nil
		},
		readFn: func(conn, ch uint64, done func([]byte, error)) error {
			discoveredCh = ch
			done(bytes.Clone(readData), nil)
			return nil
		},
		writeFn: func(conn, ch uint64, data []byte, withoutResponse bool, done func(error)) error {
			mu.Lock()
			written = bytes.Clone(data)
			writtenWithoutResponse = withoutResponse
			mu.Unlock()
			done(nil)
			return nil
		},
		subscribeFn: func(conn, ch uint64, onValue func([]byte), onEnded func(error)) (func() error, error) {
			subValues = append(subValues, onValue)
			return func() error { subStopped = true; return nil }, nil
		},
	}
	app, root := startTest(t, fb)
	var conn *Connection
	var states []ConnectionState
	var stateErrs []error
	var services []Service
	var chars []Characteristic
	var svcErr, charErr error
	var readDone []byte
	var readErr error
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, "ble1:device", ConnectionOptions{OnState: func(st ConnectionState, err error) {
			states = append(states, st)
			stateErrs = append(stateErrs, err)
		}})
		if err != nil {
			t.Fatalf("Connect = %v", err)
		}
		if conn.State() != ConnectionConnecting {
			t.Errorf("initial connection state = %v, want Connecting", conn.State())
		}
		if err := conn.DiscoverServices(func(list []Service, err error) {
			services, svcErr = list, err
		}); err != nil {
			t.Errorf("queued DiscoverServices = %v", err)
		}
	})
	app.Settle()
	if serviceConn != 0 {
		t.Fatalf("backend discovered before connect completed (conn=%d)", serviceConn)
	}
	connCb(ConnectionConnected, nil)
	app.Settle()
	app.PostTest(func() {
		if conn.State() != ConnectionConnected {
			t.Errorf("connection state = %v, want Connected", conn.State())
		}
		if len(services) != 1 || services[0].UUID != MustParseUUID("180d") || svcErr != nil {
			t.Errorf("services = %+v err=%v", services, svcErr)
		}
		svcErr = services[0].DiscoverCharacteristics(func(list []Characteristic, err error) {
			chars, charErr = list, err
		})
	})
	app.Settle()
	if svcErr != nil || charErr != nil || len(chars) != 2 {
		t.Fatalf("chars = %+v svcErr=%v charErr=%v", chars, svcErr, charErr)
	}
	if serviceConn != 7 {
		t.Fatalf("service conn id = %d, want 7", serviceConn)
	}
	if got := conn.MaxWriteLength(); got != 20 {
		t.Fatalf("MaxWriteLength = %d, want 20", got)
	}
	app.PostTest(func() {
		if err := chars[0].Read(func(data []byte, err error) {
			readDone, readErr = data, err
		}); err != nil {
			t.Errorf("Read = %v", err)
		}
	})
	app.Settle()
	if readErr != nil || !bytes.Equal(readDone, readData) || discoveredCh != 21 {
		t.Fatalf("Read = %x err=%v ch=%d", readDone, readErr, discoveredCh)
	}
	// Mutate the returned slice; it must not change the backend's source.
	readDone[0] = 0xff
	if readData[0] == 0xff {
		t.Fatal("Read returned a slice aliasing backend data")
	}
	tooBig := make([]byte, 21)
	app.PostTest(func() {
		if err := chars[0].Write(tooBig, WriteOptions{}, nil); !errors.Is(err, ErrPayloadTooLarge) {
			t.Errorf("oversized Write = %v, want ErrPayloadTooLarge", err)
		}
		if err := chars[1].Write([]byte{1}, WriteOptions{}, nil); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("Write on read-only characteristic = %v, want ErrNotAllowed", err)
		}
		input := []byte("hello")
		if err := chars[0].Write(input, WriteOptions{Type: WriteWithoutResponse}, func(err error) { writeDone = err }); err != nil {
			t.Errorf("Write = %v", err)
		}
		input[0] = 'X'
	})
	app.Settle()
	mu.Lock()
	if writeDone != nil || string(written) != "hello" || !writtenWithoutResponse {
		t.Errorf("Write stored %q withoutResponse=%v err=%v", written, writtenWithoutResponse, writeDone)
	}
	mu.Unlock()
	var sub, sub2 *Subscription
	var values [][]byte
	var subEnd error
	var sub2End error
	app.PostTest(func() {
		var err error
		sub, err = chars[0].Subscribe(func(b []byte) { values = append(values, b) }, func(err error) { subEnd = err })
		if err != nil {
			t.Errorf("Subscribe = %v", err)
		}
		sub2, err = chars[0].Subscribe(func([]byte) {}, func(err error) { sub2End = err })
		if err != nil {
			t.Errorf("Subscribe 2 = %v", err)
		}
	})
	app.Settle()
	if sub == nil || sub2 == nil || len(subValues) < 2 {
		t.Fatal("Subscribe did not reach backend")
	}
	notif := []byte{1, 2, 3}
	for _, fn := range subValues {
		fn(notif)
	}
	notif[0] = 9
	app.Settle()
	if len(values) != 1 || !bytes.Equal(values[0], []byte{1, 2, 3}) {
		t.Fatalf("notification values = %v", values)
	}
	app.PostTest(func() { sub.Close(); sub.Close() })
	app.Settle()
	if !subStopped {
		t.Fatal("Subscription.Close did not stop backend subscription")
	}
	for _, fn := range subValues {
		fn([]byte{4, 5})
	}
	app.Settle()
	if len(values) != 1 {
		t.Fatalf("notification arrived after Close: %v", values)
	}
	app.PostTest(func() { conn.Close() })
	app.Settle()
	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) {
		t.Fatalf("after Close state=%v err=%v", conn.State(), conn.Err())
	}
	if !errors.Is(sub2End, ErrClosed) {
		t.Errorf("second subscription end = %v, want ErrClosed", sub2End)
	}
	if len(states) == 0 || states[len(states)-1] != ConnectionDisconnected {
		t.Errorf("states = %v", states)
	}
	_ = subEnd
}

func TestSubscribeRequiresNotifyProperty(t *testing.T) {
	fb := &fakeBackend{
		supportedFlag: true,
		connectFn: func(DeviceID, Transport, time.Duration, func(ConnectionState, error)) (uint64, func() error, error) {
			return 1, func() error { return nil }, nil
		},
	}
	app, root := startTest(t, fb)
	var conn *Connection
	app.PostTest(func() {
		conn, _ = Connect(root, "ble1:device", ConnectionOptions{})
	})
	app.Settle()
	if conn == nil {
		t.Fatal("Connect returned nil")
	}
	app.PostTest(func() {
		conn.backendState(ConnectionConnected, nil)
		ch := Characteristic{UUID: MustParseUUID("2a37"), Properties: PropertyRead, conn: conn, handle: 5}
		if _, err := ch.Subscribe(nil, nil); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("Subscribe without notify = %v, want ErrNotAllowed", err)
		}
		conn.Close()
	})
	app.Settle()
}

func TestAdvertising(t *testing.T) {
	var mu sync.Mutex
	var gotOpts AdvertiseOptions
	var stopCalled bool
	var endCb func(error)
	fb := &fakeBackend{
		supportedFlag: true,
		advertiseFn: func(opts AdvertiseOptions, onEnded func(error)) (func() error, error) {
			mu.Lock()
			gotOpts = opts
			endCb = onEnded
			mu.Unlock()
			return func() error { mu.Lock(); stopCalled = true; mu.Unlock(); return nil }, nil
		},
	}
	app, root := startTest(t, fb)
	var adv *Advertising
	var ended []error
	opts := AdvertiseOptions{Name: "NSGo", ServiceUUIDs: []UUID{MustParseUUID("180d")}, Connectable: true}
	app.PostTest(func() {
		adv, _ = StartAdvertising(root, opts, func(err error) { ended = append(ended, err) })
	})
	app.Settle()
	mu.Lock()
	if gotOpts.Name != "NSGo" || !gotOpts.Connectable || len(gotOpts.ServiceUUIDs) != 1 {
		t.Errorf("advertise opts = %+v", gotOpts)
	}
	cb := endCb
	mu.Unlock()
	if adv == nil {
		t.Fatal("StartAdvertising returned nil")
	}
	cb(errors.New("boom"))
	app.Settle()
	if adv.Err() == nil || len(ended) != 1 || ended[0] == nil {
		t.Fatalf("advertise end = %v, ended=%v", adv.Err(), ended)
	}
	mu.Lock()
	stopCalled = false
	mu.Unlock()
	var a2 *Advertising
	app.PostTest(func() {
		a2, _ = StartAdvertising(root, opts, func(err error) { ended = append(ended, err) })
	})
	app.Settle()
	app.PostTest(func() { a2.Stop() })
	app.Settle()
	mu.Lock()
	if !stopCalled {
		t.Error("Advertising.Stop did not stop backend advertising")
	}
	mu.Unlock()
	if len(ended) != 2 || ended[1] != nil {
		t.Fatalf("Stop ended = %v, want second nil", ended)
	}
}

func TestServerNotifyAndClose(t *testing.T) {
	var gotServices []localServiceInfo
	var stopCalled bool
	var notified []byte
	var notifyHandle uint64
	fb := &fakeBackend{
		supportedFlag: true,
		serverFn: func(services []localServiceInfo, onReady func(error)) (uint64, func() error, error) {
			gotServices = services
			onReady(nil)
			return 5, func() error { stopCalled = true; return nil }, nil
		},
		notifyFn: func(server, characteristic uint64, data []byte) error {
			if server != 5 {
				t.Errorf("notify server = %d, want 5", server)
			}
			notifyHandle = characteristic
			notified = bytes.Clone(data)
			return nil
		},
	}
	app, root := startTest(t, fb)
	local := NewLocalCharacteristic(CharacteristicSpec{
		UUID:       MustParseUUID("2a37"),
		Properties: PropertyRead | PropertyNotify,
		OnRead:     func(offset, mtu int) ([]byte, error) { return []byte{7}, nil },
		OnWrite:    func(data []byte, offset int, response bool) error { return nil },
	})
	var srv *Server
	var readyErr error
	app.PostTest(func() {
		var err error
		srv, err = StartServer(root, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180d"), Primary: true,
			Characteristics: []*LocalCharacteristic{local},
		}}}, func(err error) { readyErr = err })
		if err != nil {
			t.Fatalf("StartServer = %v", err)
		}
	})
	app.Settle()
	if readyErr != nil {
		t.Fatalf("onReady err = %v", readyErr)
	}
	if len(gotServices) != 1 || len(gotServices[0].Characteristics) != 1 {
		t.Fatalf("backend services = %+v", gotServices)
	}
	info := gotServices[0].Characteristics[0]
	if info.OnRead == nil || info.OnWrite == nil {
		t.Fatalf("backend characteristic callbacks missing: %+v", info)
	}
	if err := local.Notify([]byte{9, 8}); err != nil {
		t.Fatalf("Notify = %v", err)
	}
	if notifyHandle != local.handle || !bytes.Equal(notified, []byte{9, 8}) {
		t.Fatalf("notify handle=%d data=%v localHandle=%d", notifyHandle, notified, local.handle)
	}
	app.PostTest(func() { srv.Close() })
	app.Settle()
	if !stopCalled {
		t.Fatal("Server.Close did not stop backend server")
	}
	if err := local.Notify([]byte{1}); !errors.Is(err, ErrClosed) {
		t.Errorf("Notify after Close = %v, want ErrClosed", err)
	}
	noNotify := NewLocalCharacteristic(CharacteristicSpec{UUID: MustParseUUID("2a38"), Properties: PropertyRead})
	app.PostTest(func() {
		_, err := StartServer(root, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180e"), Primary: true,
			Characteristics: []*LocalCharacteristic{noNotify},
		}}}, func(error) {})
		if err != nil {
			t.Errorf("second StartServer = %v", err)
		}
	})
	app.Settle()
	if err := noNotify.Notify([]byte{1}); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("Notify without notify property = %v, want ErrNotAllowed", err)
	}
}

func TestScanTransportValidationAndForwarding(t *testing.T) {
	fb := &fakeBackend{supportedFlag: true}
	var got ScanOptions
	fb.scanFn = func(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
		got = opts
		onResult(ScanResult{Transport: opts.Transport, DeviceID: "ble1:dev", Name: "Phone"})
		return func() {}, nil
	}
	app, root := startTest(t, fb)
	var badErr error
	var results []ScanResult
	app.PostTest(func() {
		_, badErr = StartScan(root, ScanOptions{Transport: Transport(9)}, nil, nil)
		_, _ = StartScan(root, ScanOptions{Transport: TransportClassic}, func(res ScanResult) {
			results = append(results, res)
		}, nil)
	})
	app.Settle()
	if !errors.Is(badErr, ErrInvalidOptions) {
		t.Fatalf("invalid transport err = %v, want ErrInvalidOptions", badErr)
	}
	if got.Transport != TransportClassic {
		t.Fatalf("backend got transport %v, want Classic", got.Transport)
	}
	if len(results) != 1 || results[0].Transport != TransportClassic {
		t.Fatalf("result transport = %+v", results)
	}
}

func TestScanAllAndReplace(t *testing.T) {
	var mu sync.Mutex
	var starts int
	var stops int
	var results []ScanResult
	var ended []error
	fb := &fakeBackend{supportedFlag: true}
	fb.scanAllFn = func(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
		mu.Lock()
		starts++
		mu.Unlock()
		onResult(ScanResult{Transport: TransportLE, DeviceID: "ble1:le", Name: "ble"})
		onResult(ScanResult{Transport: TransportClassic, DeviceID: "ble1:classic", Name: "classic"})
		return func() {
			mu.Lock()
			stops++
			mu.Unlock()
		}, nil
	}
	app, root := startTest(t, fb)
	var scanErr, secondErr error
	var first, second *Scan
	app.PostTest(func() {
		first, scanErr = StartScanAll(root, ScanOptions{Transport: Transport(9), Name: func(name string) bool {
			return name == "classic"
		}}, func(res ScanResult) {
			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}, func(err error) {
			mu.Lock()
			ended = append(ended, err)
			mu.Unlock()
		})
	})
	app.Settle()
	if scanErr != nil {
		t.Fatalf("StartScanAll = %v", scanErr)
	}
	mu.Lock()
	if len(results) != 1 || results[0].Transport != TransportClassic || results[0].Name != "classic" {
		t.Fatalf("filtered results = %+v", results)
	}
	mu.Unlock()
	app.PostTest(func() {
		second, secondErr = StartScan(root, ScanOptions{}, nil, func(err error) {
			mu.Lock()
			ended = append(ended, err)
			mu.Unlock()
		})
	})
	app.Settle()
	if secondErr != nil || second == nil {
		t.Fatalf("replacement StartScan = %v, %v", second, secondErr)
	}
	mu.Lock()
	if starts != 1 || stops < 1 {
		t.Fatalf("starts = %d, stops = %d, want 1 and >=1", starts, stops)
	}
	mu.Unlock()
	app.PostTest(func() { second.Stop() })
	app.Settle()
	_ = first
}

func TestConnectTransportValidationAndForwarding(t *testing.T) {
	fb := &fakeBackend{supportedFlag: true}
	var transports []Transport
	fb.connectFn = func(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
		transports = append(transports, transport)
		return 1, func() error { return nil }, nil
	}
	app, root := startTest(t, fb)
	var badErr error
	var conn *Connection
	app.PostTest(func() {
		_, badErr = Connect(root, "ble1:dev", ConnectionOptions{Transport: Transport(9)})
		conn, _ = Connect(root, "ble1:dev", ConnectionOptions{Transport: TransportClassic})
	})
	app.Settle()
	if !errors.Is(badErr, ErrInvalidOptions) {
		t.Fatalf("invalid connection transport err = %v, want ErrInvalidOptions", badErr)
	}
	if len(transports) != 1 || transports[0] != TransportClassic {
		t.Fatalf("backend connect transports = %v, want [Classic]", transports)
	}
	app.PostTest(func() {
		if conn != nil {
			conn.Close()
		}
	})
	app.Settle()
}

func TestInvalidOptions(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"write type", func() error {
			_, err := StartServer(nil, ServerOptions{}, nil)
			return err
		}()},
		{"write opts", func() error {
			c := &Connection{rt: &runtimeState{closed: false, backend: &fakeBackend{}}, st: ConnectionConnected}
			ch := Characteristic{conn: c, handle: 1, Properties: PropertyWrite}
			return ch.Write(nil, WriteOptions{Type: WriteType(9)}, nil)
		}()},
		{"advertise timeout", func() error {
			_, err := StartAdvertising(nil, AdvertiseOptions{Timeout: -1}, nil)
			return err
		}()},
	}
	for _, tc := range cases {
		if tc.err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}
