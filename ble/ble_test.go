package ble

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type bleTestApp struct {
	t           testing.TB
	root        *core.Scope
	tree        *core.Tree
	Permissions map[core.Permission]core.PermissionStatus

	mu     sync.Mutex
	posted []func()
}

func newBLETestApp(t testing.TB) (*bleTestApp, *core.Scope) {
	t.Helper()
	a := &bleTestApp{
		t:           t,
		Permissions: map[core.Permission]core.PermissionStatus{},
	}
	a.root = core.NewRoot(core.RootOptions{
		Post: func(fn func()) {
			a.mu.Lock()
			a.posted = append(a.posted, fn)
			a.mu.Unlock()
		},
	})
	a.tree = core.NewTree(a.root, core.ApproxTextEngine{})
	a.tree.Mount(func(*core.Scope) core.Node { return core.View{} })
	a.Settle()
	t.Cleanup(func() {
		a.root.Dispose()
	})
	return a, a.root
}

func (a *bleTestApp) PostTest(fn func()) {
	a.mu.Lock()
	a.posted = append(a.posted, fn)
	a.mu.Unlock()
}

func (a *bleTestApp) Settle() {
	for range 128 {
		a.mu.Lock()
		batch := a.posted
		a.posted = nil
		a.mu.Unlock()
		for _, fn := range batch {
			fn()
		}
		mb := a.tree.Commit()
		answered := false
		if mb != nil {
			for i := range mb.Items {
				it := &mb.Items[i]
				if it.Kind != driver.ItemPermission {
					continue
				}
				r := it.Permission()
				p := core.Permission(r.Name)
				st := a.Permissions[p]
				if r.Command == driver.PermissionAsk && st == core.PermissionNotAsked {
					st = core.PermissionGranted
					a.Permissions[p] = st
				}
				a.tree.Dispatch(driver.Event{
					Kind:  driver.EventPermission,
					Count: it.Count,
					Index: int(st),
				})
				answered = true
			}
		}
		a.mu.Lock()
		more := len(a.posted) > 0
		a.mu.Unlock()
		if !answered && !more {
			return
		}
	}
}

type fakeBackend struct {
	mu            sync.Mutex
	supportedFlag bool
	watchFn       func(func(AdapterState)) func()
	scanFn        func(ScanOptions, func(ScanResult), func(error)) (func(), error)
	connectFn     func(DeviceID, Transport, time.Duration, func(ConnectionState, error)) (uint64, func() error, error)
	servicesFn    func(uint64, func([]serviceInfo, error)) error
	charsFn       func(uint64, uint64, func([]characteristicInfo, error)) error
	readFn        func(uint64, uint64, func([]byte, error)) error
	writeFn       func(uint64, uint64, []byte, bool, func(error)) error
	subscribeFn   func(uint64, uint64, func([]byte), func(error)) (func() error, error)
	maxWrite      int
	advertiseFn   func(AdvertiseOptions, func(error)) (func() error, error)
	serverFn      func([]localServiceInfo, func(error)) (uint64, func() error, error)
	notifyFn      func(uint64, uint64, []byte) error
	closeFn       func()
}

func (f *fakeBackend) supported() bool { return f.supportedFlag }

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

func (f *fakeBackend) connect(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
	if f.connectFn != nil {
		return f.connectFn(device, transport, timeout, onState)
	}
	return 0, nil, ErrUnsupported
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

func withBackend(t *testing.T, b platformBackend) {
	t.Helper()
	backendMu.Lock()
	old := backendFactory
	backendFactory = func() platformBackend { return b }
	backendMu.Unlock()
	t.Cleanup(func() {
		backendMu.Lock()
		backendFactory = old
		backendMu.Unlock()
	})
}

func withFake(t *testing.T, fb *fakeBackend) {
	t.Helper()
	withBackend(t, fb)
}

func startTest(t *testing.T, fb *fakeBackend) (*bleTestApp, *core.Scope) {
	t.Helper()
	withFake(t, fb)
	return newBLETestApp(t)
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
	var errs [4]error
	app.PostTest(func() {
		_, errs[0] = StartScan(child, ScanOptions{}, nil, nil)
		_, errs[1] = Connect(child, "ble1:bad", ConnectionOptions{})
		_, errs[2] = StartAdvertising(child, AdvertiseOptions{Name: "x"}, nil)
		_, errs[3] = StartServer(child, ServerOptions{Services: []LocalService{{
			UUID: MustParseUUID("180d"), Primary: true,
			Characteristics: []*LocalCharacteristic{NewLocalCharacteristic(CharacteristicSpec{UUID: MustParseUUID("2a37")})},
		}}}, nil)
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

func TestScanBusyReplaceAndFilters(t *testing.T) {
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
	var busyErr error
	var opts = ScanOptions{
		Services: []UUID{MustParseUUID("180d")},
		Name:     func(name string) bool { return strings.HasPrefix(name, "Polar") },
	}
	app.PostTest(func() {
		first, _ = StartScan(root, opts, func(r ScanResult) { received = append(received, r) }, func(err error) { ended = append(ended, err) })
	})
	app.Settle()
	app.PostTest(func() {
		first2, err := StartScan(root, opts, nil, nil)
		if first2 != nil {
			t.Error("second StartScan returned a scan")
		}
		busyErr = err
	})
	app.Settle()
	if !errors.Is(busyErr, ErrBusy) {
		t.Fatalf("second StartScan err = %v, want ErrBusy", busyErr)
	}
	mu.Lock()
	res := currentResult
	startsNow := starts
	mu.Unlock()
	if startsNow != 1 || res == nil {
		t.Fatalf("scan starts = %d, callback=%v", startsNow, res != nil)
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
	// Mutating the result after delivery must not affect the copy given to the callback.
	mu.Lock()
	app.PostTest(func() {
		second, _ = ReplaceScan(root, opts, func(r ScanResult) { received = append(received, r) }, func(err error) { ended = append(ended, err) })
	})
	mu.Unlock()
	app.Settle()
	if second == nil || len(ended) != 1 || ended[0] != nil {
		t.Fatalf("ReplaceScan = %v, ended = %v", second, ended)
	}
	mu.Lock()
	stopBefore := stopCalls
	startsNow = starts
	mu.Unlock()
	if stopBefore < 1 || startsNow != 2 {
		t.Fatalf("stop calls = %d, starts = %d, want >=1 and 2", stopBefore, startsNow)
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

func TestReplaceScanRespectsScanStartedByOnEnded(t *testing.T) {
	app, root := startTest(t, &fakeBackend{
		supportedFlag: true,
		scanFn: func(ScanOptions, func(ScanResult), func(error)) (func(), error) {
			return func() {}, nil
		},
	})
	app.PostTest(func() {
		_, err := StartScan(root, ScanOptions{}, nil, func(error) {
			if _, err := StartScan(root, ScanOptions{}, nil, nil); err != nil {
				t.Errorf("StartScan from onEnded: %v", err)
			}
		})
		if err != nil {
			t.Error(err)
			return
		}
		if _, err := ReplaceScan(root, ScanOptions{}, nil, nil); !errors.Is(err, ErrBusy) {
			t.Errorf("ReplaceScan = %v, want ErrBusy", err)
		}
	})
	app.Settle()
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

func TestDiscoveryDropsLateResultsAfterScopeDisposal(t *testing.T) {
	var complete func([]serviceInfo, error)
	app, root := startTest(t, &fakeBackend{
		supportedFlag: true,
		connectFn: func(_ DeviceID, _ Transport, _ time.Duration, state func(ConnectionState, error)) (uint64, func() error, error) {
			state(ConnectionConnected, nil)
			return 1, nil, nil
		},
		servicesFn: func(_ uint64, done func([]serviceInfo, error)) error {
			complete = done
			return nil
		},
	})
	var owner *core.Scope
	app.PostTest(func() {
		owner = root.Child()
		conn, err := Connect(owner, "device", ConnectionOptions{})
		if err != nil {
			t.Error(err)
			return
		}
		if err := conn.DiscoverServices(func([]Service, error) {
			t.Error("discovery callback after owner disposal")
		}); err != nil {
			t.Error(err)
		}
	})
	app.Settle()
	if complete == nil {
		t.Fatal("discovery did not start")
	}
	app.PostTest(owner.Dispose)
	app.Settle()
	complete(nil, nil)
	app.Settle()
}

func TestScanAndAdvertisementCopyOptions(t *testing.T) {
	var deliver func(ScanResult)
	var ad AdvertiseOptions
	app, root := startTest(t, &fakeBackend{
		supportedFlag: true,
		scanFn: func(_ ScanOptions, result func(ScanResult), _ func(error)) (func(), error) {
			deliver = result
			return nil, nil
		},
		advertiseFn: func(opts AdvertiseOptions, _ func(error)) (func() error, error) {
			ad = opts
			return nil, nil
		},
	})
	var received bool
	id := MustParseUUID("180d")
	app.PostTest(func() {
		ids, data, mask := []UUID{id}, []byte{1}, []byte{0xff}
		_, err := StartScan(root, ScanOptions{Services: ids, ManufacturerData: []ManufacturerFilter{{Data: data, Mask: mask}}}, func(ScanResult) { received = true }, nil)
		if err != nil {
			t.Error(err)
		}
		_, err = StartAdvertising(root, AdvertiseOptions{ServiceUUIDs: ids, ManufacturerData: []ManufacturerData{{Data: data}}}, nil)
		if err != nil {
			t.Error(err)
		}
		ids[0], data[0], mask[0] = UUID{}, 2, 0
	})
	app.Settle()
	if deliver == nil || len(ad.ServiceUUIDs) != 1 || len(ad.ManufacturerData) != 1 {
		t.Fatal("scan or advertisement did not start")
	}
	if ad.ServiceUUIDs[0] != id || !bytes.Equal(ad.ManufacturerData[0].Data, []byte{1}) {
		t.Error("advertisement reused caller buffers")
	}
	deliver(ScanResult{ServiceUUIDs: []UUID{id}, ManufacturerData: []ManufacturerData{{Data: []byte{1}}}})
	app.Settle()
	if !received {
		t.Error("scan filters reused caller buffers")
	}
}

func TestServerReservesCharacteristicsUntilClosed(t *testing.T) {
	app, root := startTest(t, &fakeBackend{supportedFlag: true})
	ch := NewLocalCharacteristic(CharacteristicSpec{UUID: MustParseUUID("2a37"), Properties: PropertyNotify})
	opts := ServerOptions{Services: []LocalService{{UUID: MustParseUUID("180d"), Characteristics: []*LocalCharacteristic{ch}}}}
	app.PostTest(func() {
		srv, err := StartServer(root, opts, nil)
		if err != nil {
			t.Error(err)
			return
		}
		if _, err := StartServer(root, opts, nil); !errors.Is(err, ErrBusy) {
			t.Errorf("second server with pending characteristic = %v, want ErrBusy", err)
		}
		srv.Close()
		if _, err := StartServer(root, opts, nil); err != nil {
			t.Errorf("reuse after close: %v", err)
		}
	})
	app.Settle()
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

func TestConnectionCloseWhileConnecting(t *testing.T) {
	var mu sync.Mutex
	var backendState func(ConnectionState, error)
	var stopCalls int
	fb := &fakeBackend{
		supportedFlag: true,
		connectFn: func(_ DeviceID, _ Transport, _ time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
			mu.Lock()
			backendState = onState
			mu.Unlock()
			return 9, func() error {
				mu.Lock()
				stopCalls++
				mu.Unlock()
				return nil
			}, nil
		},
	}
	app, root := startTest(t, fb)
	var conn *Connection
	var states []ConnectionState
	var stateErrs []error
	var discoverCalls int
	var discoverErr error
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, "ble1:device", ConnectionOptions{OnState: func(st ConnectionState, err error) {
			states = append(states, st)
			stateErrs = append(stateErrs, err)
		}})
		if err != nil {
			t.Fatalf("Connect = %v", err)
			return
		}
		if conn.State() != ConnectionConnecting {
			t.Errorf("initial connection state = %v, want Connecting", conn.State())
		}
		if err := conn.DiscoverServices(func(_ []Service, err error) {
			discoverCalls++
			discoverErr = err
		}); err != nil {
			t.Errorf("queued DiscoverServices = %v", err)
		}
	})
	app.Settle()
	mu.Lock()
	state := backendState
	mu.Unlock()
	if state == nil {
		t.Fatal("backend connect did not start")
	}
	app.PostTest(func() {
		conn.Close()
		conn.Close()
		if err := conn.DiscoverServices(nil); !errors.Is(err, ErrClosed) {
			t.Errorf("DiscoverServices after Close = %v, want ErrClosed", err)
		}
	})
	app.Settle()
	mu.Lock()
	calls := stopCalls
	mu.Unlock()
	if calls != 1 {
		t.Errorf("backend stop calls = %d, want 1", calls)
	}
	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) {
		t.Fatalf("after Close state=%v err=%v, want Disconnected and ErrClosed", conn.State(), conn.Err())
	}
	if discoverCalls != 1 || !errors.Is(discoverErr, ErrClosed) {
		t.Errorf("pending DiscoverServices callback = %d calls, err=%v; want one ErrClosed", discoverCalls, discoverErr)
	}
	if len(states) != 1 || states[0] != ConnectionDisconnected || stateErrs[0] != nil {
		t.Errorf("connection states after Close = %v errs=%v, want [Disconnected] [nil]", states, stateErrs)
	}
	// Backend events queued after Close must not revive or change the connection.
	state(ConnectionConnected, nil)
	app.Settle()
	state(ConnectionDisconnected, ErrDisconnected)
	app.Settle()
	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) {
		t.Errorf("late backend events changed connection: state=%v err=%v", conn.State(), conn.Err())
	}
	if len(states) != 1 {
		t.Errorf("late backend events delivered states %v, want no new callback", states)
	}
}

func TestConnectionScopeDisposalWhileConnecting(t *testing.T) {
	var mu sync.Mutex
	var backendState func(ConnectionState, error)
	var stopCalls int
	fb := &fakeBackend{
		supportedFlag: true,
		connectFn: func(_ DeviceID, _ Transport, _ time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
			mu.Lock()
			backendState = onState
			mu.Unlock()
			return 10, func() error {
				mu.Lock()
				stopCalls++
				mu.Unlock()
				return nil
			}, nil
		},
	}
	app, root := startTest(t, fb)
	var owner *core.Scope
	var conn *Connection
	var stateCalls int
	var discoverCalls int
	app.PostTest(func() {
		owner = root.Child()
		var err error
		conn, err = Connect(owner, "ble1:device", ConnectionOptions{OnState: func(ConnectionState, error) {
			stateCalls++
		}})
		if err != nil {
			t.Fatalf("Connect = %v", err)
			return
		}
		if err := conn.DiscoverServices(func([]Service, error) {
			discoverCalls++
		}); err != nil {
			t.Errorf("queued DiscoverServices = %v", err)
		}
	})
	app.Settle()
	mu.Lock()
	state := backendState
	mu.Unlock()
	if state == nil {
		t.Fatal("backend connect did not start")
	}
	app.PostTest(owner.Dispose)
	app.Settle()
	mu.Lock()
	calls := stopCalls
	mu.Unlock()
	if calls != 1 {
		t.Errorf("backend stop calls on scope disposal = %d, want 1", calls)
	}
	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) {
		t.Fatalf("after scope disposal state=%v err=%v, want Disconnected and ErrClosed", conn.State(), conn.Err())
	}
	if stateCalls != 0 || discoverCalls != 0 {
		t.Errorf("callbacks fired after scope disposal: state=%d discover=%d", stateCalls, discoverCalls)
	}
	state(ConnectionConnected, nil)
	app.Settle()
	if conn.State() != ConnectionDisconnected || !errors.Is(conn.Err(), ErrClosed) || stateCalls != 0 {
		t.Errorf("late backend event after scope disposal: state=%v err=%v callbacks=%d", conn.State(), conn.Err(), stateCalls)
	}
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
	late := make(chan error, 2)
	go func() {
		_, err := info.OnRead(0, 20)
		late <- err
		late <- info.OnWrite([]byte{1}, 0, true)
	}()
	for range 2 {
		deadline := time.Now().Add(5 * time.Second)
		for len(late) == 0 && time.Now().Before(deadline) {
			app.Settle()
			time.Sleep(time.Millisecond)
		}
		select {
		case err := <-late:
			if !errors.Is(err, ErrClosed) {
				t.Errorf("late request after Close = %v, want ErrClosed", err)
			}
		default:
			t.Fatal("closed server did not answer late request")
		}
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

func TestConnectTransportValidationAndForwarding(t *testing.T) {
	fb := &fakeBackend{supportedFlag: true}
	var got Transport
	fb.connectFn = func(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
		got = transport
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
	if got != TransportClassic {
		t.Fatalf("backend connect transport = %v, want Classic", got)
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
