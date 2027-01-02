package ble

import (
	"bytes"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type fakeCBEnv struct {
	mu              sync.Mutex
	supportedFlag   bool
	declaresUsage   bool
	auth            int
	initialState    int
	newManagerCalls int
	mgr             *fakeCBManager
	onNewManager    func(*fakeCBManager)
}

func (e *fakeCBEnv) supported() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.supportedFlag
}

func (e *fakeCBEnv) declaresBluetoothUsage() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.declaresUsage
}

func (e *fakeCBEnv) authorization() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.auth
}

func (e *fakeCBEnv) newManager(delegate appleDelegate) (cbManager, error) {
	e.mu.Lock()
	e.newManagerCalls++
	m := &fakeCBManager{
		delegate:  delegate,
		st:        e.initialState,
		retrieved: map[string]*fakeCBPeripheral{},
	}
	e.mgr = m
	cb := e.onNewManager
	e.mu.Unlock()
	if cb != nil {
		cb(m)
	}
	return m, nil
}

func (e *fakeCBEnv) managerCalls() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.newManagerCalls
}

type fakeCBWrite struct {
	charKey   uintptr
	data      []byte
	writeType int
}

type fakeCBNotifyCall struct {
	charKey uintptr
	enabled bool
}

type fakeCBManager struct {
	delegate appleDelegate

	mu                 sync.Mutex
	st                 int
	scanCalls          [][]string
	stopScanCalls      int
	connectCalls       []string
	cancelConnectCalls []string
	closed             bool
	retrieved          map[string]*fakeCBPeripheral
}

func (m *fakeCBManager) state() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st
}

func (m *fakeCBManager) setState(st int) {
	m.mu.Lock()
	m.st = st
	m.mu.Unlock()
	m.delegate.didUpdateState(st)
}

func (m *fakeCBManager) scanForPeripherals(serviceUUIDs []string) {
	m.mu.Lock()
	m.scanCalls = append(m.scanCalls, slices.Clone(serviceUUIDs))
	m.mu.Unlock()
}

func (m *fakeCBManager) stopScan() {
	m.mu.Lock()
	m.stopScanCalls++
	m.mu.Unlock()
}

func (m *fakeCBManager) retrievePeripherals(identifiers []string) []cbPeripheral {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []cbPeripheral
	for _, id := range identifiers {
		if p, ok := m.retrieved[id]; ok {
			out = append(out, p)
		}
	}
	return out
}

func (m *fakeCBManager) connect(p cbPeripheral) {
	m.mu.Lock()
	m.connectCalls = append(m.connectCalls, p.identifier())
	m.mu.Unlock()
}

func (m *fakeCBManager) cancelPeripheralConnection(p cbPeripheral) {
	m.mu.Lock()
	m.cancelConnectCalls = append(m.cancelConnectCalls, p.identifier())
	m.mu.Unlock()
}

func (m *fakeCBManager) close() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
}

type fakeCBPeripheral struct {
	id   string
	nm   string
	svcs []*fakeCBService

	mu                 sync.Mutex
	maxWriteWithoutRsp int
	maxWriteWithRsp    int
	discoverSvcCalls   int
	discoverCharCalls  []uintptr
	readCalls          []uintptr
	writeCalls         []fakeCBWrite
	notifyCalls        []fakeCBNotifyCall
}

func (p *fakeCBPeripheral) identifier() string { return p.id }
func (p *fakeCBPeripheral) name() string       { return p.nm }

func (p *fakeCBPeripheral) services() []cbService {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]cbService, len(p.svcs))
	for i, s := range p.svcs {
		out[i] = s
	}
	return out
}

func (p *fakeCBPeripheral) discoverServices([]string) {
	p.mu.Lock()
	p.discoverSvcCalls++
	p.mu.Unlock()
}

func (p *fakeCBPeripheral) discoverCharacteristics(_ []string, svc cbService) {
	p.mu.Lock()
	p.discoverCharCalls = append(p.discoverCharCalls, svc.key())
	p.mu.Unlock()
}

func (p *fakeCBPeripheral) readValue(ch cbCharacteristic) {
	p.mu.Lock()
	p.readCalls = append(p.readCalls, ch.key())
	p.mu.Unlock()
}

func (p *fakeCBPeripheral) writeValue(data []byte, ch cbCharacteristic, writeType int) {
	p.mu.Lock()
	p.writeCalls = append(p.writeCalls, fakeCBWrite{
		charKey:   ch.key(),
		data:      bytes.Clone(data),
		writeType: writeType,
	})
	p.mu.Unlock()
}

func (p *fakeCBPeripheral) maximumWriteValueLength(writeType int) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if writeType == cbWriteWithResponse && p.maxWriteWithRsp > 0 {
		return p.maxWriteWithRsp
	}
	return p.maxWriteWithoutRsp
}

func (p *fakeCBPeripheral) setNotifyValue(enabled bool, ch cbCharacteristic) {
	p.mu.Lock()
	p.notifyCalls = append(p.notifyCalls, fakeCBNotifyCall{charKey: ch.key(), enabled: enabled})
	p.mu.Unlock()
}

type fakeCBService struct {
	k       uintptr
	u       string
	primary bool
	chars   []*fakeCBCharacteristic
}

func (s *fakeCBService) key() uintptr    { return s.k }
func (s *fakeCBService) uuid() string    { return s.u }
func (s *fakeCBService) isPrimary() bool { return s.primary }
func (s *fakeCBService) characteristics() []cbCharacteristic {
	out := make([]cbCharacteristic, len(s.chars))
	for i, c := range s.chars {
		out[i] = c
	}
	return out
}

type fakeCBCharacteristic struct {
	k         uintptr
	u         string
	svcUUID   string
	props     uint32
	notifying atomic.Bool
}

func (c *fakeCBCharacteristic) key() uintptr        { return c.k }
func (c *fakeCBCharacteristic) uuid() string        { return c.u }
func (c *fakeCBCharacteristic) serviceUUID() string { return c.svcUUID }
func (c *fakeCBCharacteristic) properties() uint32  { return c.props }
func (c *fakeCBCharacteristic) isNotifying() bool   { return c.notifying.Load() }

func startAppleTest(t *testing.T, env *fakeCBEnv) (*bleTestApp, *core.Scope, *appleBackend) {
	t.Helper()
	b := newAppleBackend(env)
	withBackend(t, b)
	app, root := newBLETestApp(t)
	return app, root, b
}

func TestAppleAuthorizationReadWithoutManager(t *testing.T) {
	t.Run("not_determined_does_not_create_manager", func(t *testing.T) {
		env := &fakeCBEnv{
			supportedFlag: true,
			declaresUsage: true,
			auth:          cbAuthNotDetermined,
		}
		app, root, _ := startAppleTest(t, env)
		var st AdapterState
		app.PostTest(func() { st = State(root) })
		app.Settle()
		if st != AdapterUnknown {
			t.Fatalf("State = %v, want AdapterUnknown", st)
		}
		if got := env.managerCalls(); got != 0 {
			t.Fatalf("newManager called %d times when authorization is notDetermined, want 0", got)
		}
	})

	t.Run("denied_reports_unauthorized_without_manager", func(t *testing.T) {
		env := &fakeCBEnv{
			supportedFlag: true,
			declaresUsage: true,
			auth:          cbAuthDenied,
		}
		app, root, _ := startAppleTest(t, env)
		app.PostTest(func() { _ = State(root) })
		app.Settle()
		var st AdapterState
		app.PostTest(func() { st = State(root) })
		app.Settle()
		if st != AdapterUnauthorized {
			t.Fatalf("State = %v, want AdapterUnauthorized", st)
		}
		if got := env.managerCalls(); got != 0 {
			t.Fatalf("newManager called %d times when denied, want 0", got)
		}
	})

	t.Run("missing_usage_description_refuses_without_manager", func(t *testing.T) {
		env := &fakeCBEnv{
			supportedFlag: true,
			declaresUsage: false,
			auth:          cbAuthAllowedAlways,
		}
		app, root, _ := startAppleTest(t, env)
		var ended error
		app.PostTest(func() {
			_ = State(root)
			_, _ = StartScan(root, ScanOptions{}, nil, func(err error) { ended = err })
		})
		app.Settle()
		var st AdapterState
		app.PostTest(func() { st = State(root) })
		app.Settle()
		if st != AdapterUnauthorized {
			t.Fatalf("State = %v, want AdapterUnauthorized", st)
		}
		if !errors.Is(ended, ErrDenied) {
			t.Fatalf("StartScan without NSBluetoothAlwaysUsageDescription ended with %v, want ErrDenied", ended)
		}
		if got := env.managerCalls(); got != 0 {
			t.Fatalf("newManager called %d times without Info.plist usage description, want 0", got)
		}
	})
}

func TestAppleUnknownStateQueuesScanAndConnect(t *testing.T) {
	mgrReady := make(chan *fakeCBManager, 1)
	env := &fakeCBEnv{
		supportedFlag: true,
		declaresUsage: true,
		auth:          cbAuthAllowedAlways,
		initialState:  cbStateUnknown,
		onNewManager: func(m *fakeCBManager) {
			select {
			case mgrReady <- m:
			default:
			}
		},
	}
	app, root, _ := startAppleTest(t, env)

	svcUUID := MustParseUUID("180d")
	peer := &fakeCBPeripheral{id: "11111111-2222-3333-4444-555555555555", nm: "Sensor", maxWriteWithoutRsp: 185}

	var results []ScanResult
	var scanEnded error
	var connStates []ConnectionState
	var scan *Scan
	var conn *Connection
	app.PostTest(func() {
		var err error
		scan, err = StartScan(root, ScanOptions{Services: []UUID{svcUUID}}, func(r ScanResult) {
			results = append(results, r)
		}, func(err error) {
			scanEnded = err
		})
		if err != nil {
			t.Errorf("StartScan = %v", err)
		}
		conn, err = Connect(root, DeviceID(peer.id), ConnectionOptions{
			OnState: func(st ConnectionState, _ error) {
				connStates = append(connStates, st)
			},
		})
		if err != nil {
			t.Errorf("Connect = %v", err)
		}
	})
	app.Settle()

	var mgr *fakeCBManager
	select {
	case mgr = <-mgrReady:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for manager creation")
	}

	mgr.mu.Lock()
	mgr.retrieved[peer.id] = peer
	scansBefore := len(mgr.scanCalls)
	connectsBefore := len(mgr.connectCalls)
	mgr.mu.Unlock()
	if scansBefore != 0 || connectsBefore != 0 {
		t.Fatalf("commands ran while state=unknown: scans=%d connects=%d", scansBefore, connectsBefore)
	}

	// Transition to poweredOn: queued scan and connect must execute now.
	mgr.setState(cbStatePoweredOn)
	app.Settle()

	mgr.mu.Lock()
	scansAfter := slices.Clone(mgr.scanCalls)
	connectsAfter := slices.Clone(mgr.connectCalls)
	mgr.mu.Unlock()
	if len(scansAfter) != 1 || !slices.Equal(scansAfter[0], []string{svcUUID.String()}) {
		t.Fatalf("scanCalls = %v, want [[%s]]", scansAfter, svcUUID.String())
	}
	if !slices.Equal(connectsAfter, []string{peer.id}) {
		t.Fatalf("connectCalls = %v, want [%s]", connectsAfter, peer.id)
	}
	if scanEnded != nil {
		t.Fatalf("scan ended unexpectedly: %v", scanEnded)
	}

	// Emit discovery with manufacturer data (company ID 0x004C little-endian + payload).
	mgr.delegate.didDiscoverPeripheral(peer, cbAdvertisement{
		LocalName:        "Heart Rate",
		ServiceUUIDs:     []string{"180D"},
		ManufacturerRaw:  []byte{0x4c, 0x00, 0xaa, 0xbb},
		Connectable:      true,
		ConnectableKnown: true,
	}, -54)
	mgr.delegate.didConnectPeripheral(peer)
	app.Settle()

	if len(results) != 1 {
		t.Fatalf("results = %+v, want 1 result", results)
	}
	r := results[0]
	if r.DeviceID != DeviceID(peer.id) || r.Name != "Heart Rate" || r.RSSI != -54 || !r.Connectable || !r.ConnectableKnown {
		t.Fatalf("scan result = %+v", r)
	}
	if len(r.ManufacturerData) != 1 || r.ManufacturerData[0].CompanyID != 0x004c || !bytes.Equal(r.ManufacturerData[0].Data, []byte{0xaa, 0xbb}) {
		t.Fatalf("manufacturer data = %+v", r.ManufacturerData)
	}
	if len(connStates) != 1 || connStates[0] != ConnectionConnected {
		t.Fatalf("connStates = %v, want [Connected]", connStates)
	}
	if got := conn.MaxWriteLength(); got != 185 {
		t.Fatalf("MaxWriteLength = %d, want 185", got)
	}

	app.PostTest(func() {
		scan.Stop()
		conn.Close()
	})
	app.Settle()
	mgr.mu.Lock()
	stopScans := mgr.stopScanCalls
	cancels := slices.Clone(mgr.cancelConnectCalls)
	mgr.mu.Unlock()
	if stopScans != 1 || !slices.Equal(cancels, []string{peer.id}) {
		t.Fatalf("stopScanCalls=%d cancelConnectCalls=%v", stopScans, cancels)
	}
}

func TestAppleUnknownStateFailsQueuedOnPoweredOffAndCancelBeforeReady(t *testing.T) {
	mgrReady := make(chan *fakeCBManager, 1)
	env := &fakeCBEnv{
		supportedFlag: true,
		declaresUsage: true,
		auth:          cbAuthNotDetermined,
		initialState:  cbStateUnknown,
		onNewManager: func(m *fakeCBManager) {
			select {
			case mgrReady <- m:
			default:
			}
		},
	}
	app, root, _ := startAppleTest(t, env)

	var scan *Scan
	var scanEnded error
	var connErr error
	app.PostTest(func() {
		var err error
		scan, err = StartScan(root, ScanOptions{}, nil, func(err error) { scanEnded = err })
		if err != nil {
			t.Errorf("StartScan = %v", err)
		}
		_, err = Connect(root, "unknown-peer", ConnectionOptions{
			OnState: func(_ ConnectionState, err error) { connErr = err },
		})
		if err != nil {
			t.Errorf("Connect = %v", err)
		}
	})
	app.Settle()

	var mgr *fakeCBManager
	select {
	case mgr = <-mgrReady:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for manager")
	}

	// Cancel the queued scan before state arrives; connect remains queued.
	app.PostTest(func() { scan.Stop() })
	app.Settle()
	if scanEnded != nil {
		t.Fatalf("stopped queued scan ended with %v, want nil", scanEnded)
	}

	// Now adapter reports poweredOff: queued connect must fail with ErrPoweredOff.
	mgr.setState(cbStatePoweredOff)
	app.Settle()

	if !errors.Is(connErr, ErrPoweredOff) {
		t.Fatalf("queued connect err on poweredOff = %v, want ErrPoweredOff", connErr)
	}
	mgr.mu.Lock()
	scanCount := len(mgr.scanCalls)
	mgr.mu.Unlock()
	if scanCount != 0 {
		t.Fatalf("cancelled queued scan started %d times", scanCount)
	}
}

func TestAppleDiscoverReadWriteSubscribeAndDisconnect(t *testing.T) {
	mgrReady := make(chan *fakeCBManager, 1)
	env := &fakeCBEnv{
		supportedFlag: true,
		declaresUsage: true,
		auth:          cbAuthAllowedAlways,
		initialState:  cbStatePoweredOn,
		onNewManager: func(m *fakeCBManager) {
			select {
			case mgrReady <- m:
			default:
			}
		},
	}
	app, root, _ := startAppleTest(t, env)
	app.PostTest(func() { _ = State(root) })
	app.Settle()

	charRead := &fakeCBCharacteristic{
		k:       101,
		u:       "2A37",
		svcUUID: "180D",
		props:   cbPropRead | cbPropWrite | cbPropWriteWithoutResponse | cbPropNotifyEncryptionRequired,
	}
	svc := &fakeCBService{
		k:       11,
		u:       "180D",
		primary: true,
		chars:   []*fakeCBCharacteristic{charRead},
	}
	peer := &fakeCBPeripheral{
		id:                 "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE",
		nm:                 "HRM",
		svcs:               []*fakeCBService{svc},
		maxWriteWithoutRsp: 24,
	}

	var mgr *fakeCBManager
	select {
	case mgr = <-mgrReady:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for manager")
	}
	mgr.mu.Lock()
	mgr.retrieved[peer.id] = peer
	mgr.mu.Unlock()

	var conn *Connection
	var discErr error
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, DeviceID(peer.id), ConnectionOptions{
			OnState: func(st ConnectionState, err error) {
				if st == ConnectionDisconnected {
					discErr = err
				}
			},
		})
		if err != nil {
			t.Errorf("Connect = %v", err)
		}
	})
	app.Settle()

	mgr.delegate.didConnectPeripheral(peer)
	app.Settle()

	// Discover services & characteristics.
	var services []Service
	app.PostTest(func() {
		if err := conn.DiscoverServices(func(list []Service, err error) {
			if err != nil {
				t.Errorf("DiscoverServices err = %v", err)
			}
			services = list
		}); err != nil {
			t.Errorf("DiscoverServices = %v", err)
		}
	})
	app.Settle()
	mgr.delegate.didDiscoverServices(peer, nil)
	app.Settle()
	if len(services) != 1 || services[0].UUID != MustParseUUID("180d") || !services[0].Primary {
		t.Fatalf("services = %+v", services)
	}

	var chars []Characteristic
	app.PostTest(func() {
		if err := services[0].DiscoverCharacteristics(func(list []Characteristic, err error) {
			if err != nil {
				t.Errorf("DiscoverCharacteristics err = %v", err)
			}
			chars = list
		}); err != nil {
			t.Errorf("DiscoverCharacteristics = %v", err)
		}
	})
	app.Settle()
	mgr.delegate.didDiscoverCharacteristics(peer, svc, nil)
	app.Settle()
	if len(chars) != 1 || chars[0].UUID != MustParseUUID("2a37") || chars[0].Properties&PropertyNotify == 0 {
		t.Fatalf("chars = %+v", chars)
	}
	ch := chars[0]

	// Read ordering (two back-to-back reads) + subscription.
	var reads [][]byte
	var subValues [][]byte
	var subEnded error
	var sub *Subscription
	app.PostTest(func() {
		var err error
		sub, err = ch.Subscribe(func(v []byte) { subValues = append(subValues, v) }, func(err error) { subEnded = err })
		if err != nil {
			t.Errorf("Subscribe = %v", err)
		}
		if err := ch.Read(func(v []byte, err error) {
			if err != nil {
				t.Errorf("Read 1 = %v", err)
			}
			reads = append(reads, v)
		}); err != nil {
			t.Errorf("Read 1 start = %v", err)
		}
		if err := ch.Read(func(v []byte, err error) {
			if err != nil {
				t.Errorf("Read 2 = %v", err)
			}
			reads = append(reads, v)
		}); err != nil {
			t.Errorf("Read 2 start = %v", err)
		}
	})
	app.Settle()

	charRead.notifying.Store(true)
	mgr.delegate.didUpdateNotificationState(peer, charRead, nil)
	// First two value updates satisfy the two FIFO reads; third goes to the subscription.
	mgr.delegate.didUpdateValueForCharacteristic(peer, charRead, []byte{1, 2}, nil)
	mgr.delegate.didUpdateValueForCharacteristic(peer, charRead, []byte{3, 4}, nil)
	mgr.delegate.didUpdateValueForCharacteristic(peer, charRead, []byte{9, 8, 7}, nil)
	app.Settle()

	if len(reads) != 2 || !bytes.Equal(reads[0], []byte{1, 2}) || !bytes.Equal(reads[1], []byte{3, 4}) {
		t.Fatalf("reads = %v, want [[1 2] [3 4]]", reads)
	}
	if len(subValues) != 1 || !bytes.Equal(subValues[0], []byte{9, 8, 7}) {
		t.Fatalf("subValues = %v, want [[9 8 7]]", subValues)
	}

	// Write with response waits for delegate callback; write without response completes immediately.
	var writeWithDone bool
	var writeWithoutDone bool
	var tooLargeErr error
	app.PostTest(func() {
		if err := ch.Write([]byte("hello"), WriteOptions{Type: WriteWithResponse}, func(err error) {
			if err != nil {
				t.Errorf("WriteWithResponse err = %v", err)
			}
			writeWithDone = true
		}); err != nil {
			t.Errorf("WriteWithResponse = %v", err)
		}
		if err := ch.Write([]byte("fast"), WriteOptions{Type: WriteWithoutResponse}, func(err error) {
			if err != nil {
				t.Errorf("WriteWithoutResponse err = %v", err)
			}
			writeWithoutDone = true
		}); err != nil {
			t.Errorf("WriteWithoutResponse = %v", err)
		}
		tooLargeErr = ch.Write(make([]byte, 25), WriteOptions{Type: WriteWithResponse}, nil)
	})
	app.Settle()
	if writeWithDone {
		t.Fatal("WriteWithResponse completed before didWriteValueForCharacteristic")
	}
	if !writeWithoutDone {
		t.Fatal("WriteWithoutResponse did not complete immediately")
	}
	if !errors.Is(tooLargeErr, ErrPayloadTooLarge) {
		t.Fatalf("oversized write err = %v, want ErrPayloadTooLarge", tooLargeErr)
	}

	mgr.delegate.didWriteValueForCharacteristic(peer, charRead, nil)
	app.Settle()
	if !writeWithDone {
		t.Fatal("WriteWithResponse did not complete after didWriteValueForCharacteristic")
	}

	peer.mu.Lock()
	writes := slices.Clone(peer.writeCalls)
	notifies := slices.Clone(peer.notifyCalls)
	peer.mu.Unlock()
	if len(writes) != 2 || writes[0].writeType != cbWriteWithResponse || writes[1].writeType != cbWriteWithoutResponse {
		t.Fatalf("writeCalls = %+v", writes)
	}
	if len(notifies) != 1 || !notifies[0].enabled {
		t.Fatalf("notifyCalls = %+v, want [enabled=true]", notifies)
	}

	// Unexpected peripheral disconnect ends the subscription and reports ErrDisconnected.
	mgr.delegate.didDisconnectPeripheral(peer, cbError{Domain: "CBErrorDomain", Code: 7, Message: "disconnected"})
	app.Settle()
	if !errors.Is(discErr, ErrDisconnected) {
		t.Fatalf("disconnect err = %v, want ErrDisconnected", discErr)
	}
	if !errors.Is(subEnded, ErrDisconnected) {
		t.Fatalf("subEnded = %v, want ErrDisconnected", subEnded)
	}
	_ = sub
}

func TestAppleResettingAndNotificationErrorAndClassicUnsupported(t *testing.T) {
	mgrReady := make(chan *fakeCBManager, 1)
	env := &fakeCBEnv{
		supportedFlag: true,
		declaresUsage: true,
		auth:          cbAuthAllowedAlways,
		initialState:  cbStatePoweredOn,
		onNewManager: func(m *fakeCBManager) {
			select {
			case mgrReady <- m:
			default:
			}
		},
	}
	app, root, _ := startAppleTest(t, env)
	app.PostTest(func() { _ = State(root) })
	app.Settle()

	var mgr *fakeCBManager
	select {
	case mgr = <-mgrReady:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for manager")
	}

	// Classic transport is unsupported on Apple CoreBluetooth.
	var classicScanErr, classicConnErr error
	app.PostTest(func() {
		_, _ = StartScan(root, ScanOptions{Transport: TransportClassic}, nil, func(err error) { classicScanErr = err })
		_, _ = Connect(root, "peer", ConnectionOptions{Transport: TransportClassic, OnState: func(_ ConnectionState, err error) { classicConnErr = err }})
	})
	app.Settle()
	if !errors.Is(classicScanErr, ErrUnsupported) || !errors.Is(classicConnErr, ErrUnsupported) {
		t.Fatalf("classic errs = (%v, %v), want ErrUnsupported", classicScanErr, classicConnErr)
	}

	// Active connection + scan dropped on cbStateResetting; commands queued while resetting run once poweredOn.
	peer := &fakeCBPeripheral{id: "99999999-8888-7777-6666-555555555555"}
	mgr.mu.Lock()
	mgr.retrieved[peer.id] = peer
	mgr.mu.Unlock()

	var scanErr, connErr error
	app.PostTest(func() {
		_, _ = StartScan(root, ScanOptions{}, nil, func(err error) { scanErr = err })
		_, _ = Connect(root, DeviceID(peer.id), ConnectionOptions{
			OnState: func(st ConnectionState, err error) {
				if st == ConnectionDisconnected {
					connErr = err
				}
			},
		})
	})
	app.Settle()
	mgr.delegate.didConnectPeripheral(peer)
	app.Settle()

	mgr.setState(cbStateResetting)
	app.Settle()
	if !errors.Is(scanErr, ErrDisconnected) || !errors.Is(connErr, ErrDisconnected) {
		t.Fatalf("resetting errs = (scan=%v, conn=%v), want ErrDisconnected", scanErr, connErr)
	}

	// Start a new scan while resetting: it must wait until poweredOn.
	mgr.mu.Lock()
	beforeScans := len(mgr.scanCalls)
	mgr.mu.Unlock()
	app.PostTest(func() {
		_, _ = StartScan(root, ScanOptions{}, nil, nil)
	})
	app.Settle()
	mgr.mu.Lock()
	duringResetScans := len(mgr.scanCalls)
	mgr.mu.Unlock()
	if duringResetScans != beforeScans {
		t.Fatalf("scan started during resetting: before=%d during=%d", beforeScans, duringResetScans)
	}
	mgr.setState(cbStatePoweredOn)
	app.Settle()
	mgr.mu.Lock()
	afterScans := len(mgr.scanCalls)
	mgr.mu.Unlock()
	if afterScans != beforeScans+1 {
		t.Fatalf("queued scan did not run after resetting -> poweredOn: before=%d after=%d", beforeScans, afterScans)
	}
}

func TestAppleConnectTimeoutFailAndNotificationError(t *testing.T) {
	mgrReady := make(chan *fakeCBManager, 1)
	env := &fakeCBEnv{
		supportedFlag: true,
		declaresUsage: true,
		auth:          cbAuthAllowedAlways,
		initialState:  cbStatePoweredOn,
		onNewManager: func(m *fakeCBManager) {
			select {
			case mgrReady <- m:
			default:
			}
		},
	}
	app, root, _ := startAppleTest(t, env)
	app.PostTest(func() { _ = State(root) })
	app.Settle()

	var mgr *fakeCBManager
	select {
	case mgr = <-mgrReady:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for manager")
	}

	// 1. Unknown device fails with ErrUnknownDevice.
	var unknownErr error
	app.PostTest(func() {
		_, _ = Connect(root, "no-such-device", ConnectionOptions{
			OnState: func(_ ConnectionState, err error) { unknownErr = err },
		})
	})
	app.Settle()
	if !errors.Is(unknownErr, ErrUnknownDevice) {
		t.Fatalf("unknown device err = %v, want ErrUnknownDevice", unknownErr)
	}

	// 2. Connect timeout cancels peripheral connection and reports ErrTimeout.
	slowPeer := &fakeCBPeripheral{id: "slow-peer"}
	mgr.mu.Lock()
	mgr.retrieved[slowPeer.id] = slowPeer
	mgr.mu.Unlock()
	timeoutCh := make(chan error, 1)
	app.PostTest(func() {
		_, _ = Connect(root, DeviceID(slowPeer.id), ConnectionOptions{
			Timeout: 25 * time.Millisecond,
			OnState: func(st ConnectionState, err error) {
				if st == ConnectionDisconnected {
					timeoutCh <- err
				}
			},
		})
	})
	app.Settle()
	deadline := time.Now().Add(2 * time.Second)
	var timeoutErr error
	for timeoutErr == nil && time.Now().Before(deadline) {
		app.Settle()
		select {
		case timeoutErr = <-timeoutCh:
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !errors.Is(timeoutErr, ErrTimeout) {
		t.Fatalf("timeout err = %v, want ErrTimeout", timeoutErr)
	}
	mgr.mu.Lock()
	cancels := slices.Clone(mgr.cancelConnectCalls)
	mgr.mu.Unlock()
	if !slices.Contains(cancels, slowPeer.id) {
		t.Fatalf("cancelConnectCalls = %v, want %q", cancels, slowPeer.id)
	}

	// 3. Notification enable error maps CBATTErrorDomain to ErrDenied and ends subscription.
	chNotify := &fakeCBCharacteristic{k: 201, u: "2A37", svcUUID: "180D", props: cbPropNotify}
	svc := &fakeCBService{k: 21, u: "180D", primary: true, chars: []*fakeCBCharacteristic{chNotify}}
	peer := &fakeCBPeripheral{id: "notify-peer", svcs: []*fakeCBService{svc}, maxWriteWithoutRsp: 20}
	mgr.mu.Lock()
	mgr.retrieved[peer.id] = peer
	mgr.mu.Unlock()

	var conn *Connection
	var svcs []Service
	var chars []Characteristic
	var subEnded error
	app.PostTest(func() {
		var err error
		conn, err = Connect(root, DeviceID(peer.id), ConnectionOptions{})
		if err != nil {
			t.Errorf("Connect = %v", err)
		}
	})
	app.Settle()
	mgr.delegate.didConnectPeripheral(peer)
	app.Settle()
	app.PostTest(func() { _ = conn.DiscoverServices(func(list []Service, _ error) { svcs = list }) })
	app.Settle()
	mgr.delegate.didDiscoverServices(peer, nil)
	app.Settle()
	app.PostTest(func() { _ = svcs[0].DiscoverCharacteristics(func(list []Characteristic, _ error) { chars = list }) })
	app.Settle()
	mgr.delegate.didDiscoverCharacteristics(peer, svc, nil)
	app.Settle()
	app.PostTest(func() {
		_, err := chars[0].Subscribe(nil, func(err error) { subEnded = err })
		if err != nil {
			t.Errorf("Subscribe = %v", err)
		}
	})
	app.Settle()
	mgr.delegate.didUpdateNotificationState(peer, chNotify, cbError{Domain: "CBATTErrorDomain", Code: 0x05, Message: "auth required"})
	app.Settle()
	if !errors.Is(subEnded, ErrDenied) {
		t.Fatalf("notification error = %v, want ErrDenied", subEnded)
	}
}

// TestAppleReopenedConnectionOutlivesTheOldDisconnect checks that the end of a
// connection the app closed, which CoreBluetooth reports later, leaves alone the
// connection it has opened to the same peripheral since.
func TestAppleReopenedConnectionOutlivesTheOldDisconnect(t *testing.T) {
	b := newAppleBackend(&fakeCBEnv{supportedFlag: true, declaresUsage: true, auth: cbAuthAllowedAlways, initialState: cbStatePoweredOn})
	defer b.close()
	peer := &fakeCBPeripheral{id: "peer"}
	b.didDiscoverPeripheral(peer, cbAdvertisement{}, -40)
	_, closeFirst, err := b.connect("peer", TransportLE, time.Minute, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.didConnectPeripheral(peer)
	if err := closeFirst(); err != nil {
		t.Fatal(err)
	}
	var states []ConnectionState
	_, _, err = b.connect("peer", TransportLE, time.Minute, func(st ConnectionState, _ error) { states = append(states, st) })
	if err != nil {
		t.Fatal(err)
	}
	b.didDisconnectPeripheral(peer, nil)
	b.didConnectPeripheral(peer)
	if !slices.Equal(states, []ConnectionState{ConnectionConnected}) {
		t.Errorf("the reopened connection's states = %v, want connected only", states)
	}
}
