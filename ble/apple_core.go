package ble

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/logging"
)

// CoreBluetooth CBManagerState values.
const (
	cbStateUnknown      = 0
	cbStateResetting    = 1
	cbStateUnsupported  = 2
	cbStateUnauthorized = 3
	cbStatePoweredOff   = 4
	cbStatePoweredOn    = 5
)

// CoreBluetooth CBManagerAuthorization values.
const (
	cbAuthNotDetermined = 0
	cbAuthRestricted    = 1
	cbAuthDenied        = 2
	cbAuthAllowedAlways = 3
)

// CoreBluetooth CBCharacteristicWriteType values.
const (
	cbWriteWithResponse    = 0
	cbWriteWithoutResponse = 1
)

// CoreBluetooth CBCharacteristicProperties bit flags.
const (
	cbPropBroadcast                  = 0x01
	cbPropRead                       = 0x02
	cbPropWriteWithoutResponse       = 0x04
	cbPropWrite                      = 0x08
	cbPropNotify                     = 0x10
	cbPropIndicate                   = 0x20
	cbPropAuthenticatedSignedWrites  = 0x40
	cbPropExtendedProperties         = 0x80
	cbPropNotifyEncryptionRequired   = 0x100
	cbPropIndicateEncryptionRequired = 0x200
)

const appleBluetoothUsageKey = "NSBluetoothAlwaysUsageDescription"

type cbError struct {
	Domain  string
	Code    int
	Message string
}

func (e cbError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("CoreBluetooth %s (%d): %s", e.Domain, e.Code, e.Message)
	}
	return fmt.Sprintf("CoreBluetooth %s (%d)", e.Domain, e.Code)
}

func mapCBError(err error) error {
	if err == nil {
		return nil
	}
	for _, sentinel := range []error{
		ErrUnsupported, ErrDenied, ErrPoweredOff, ErrBusy, ErrUnknownDevice,
		ErrClosed, ErrDisconnected, ErrInvalidOptions, ErrNotFound, ErrNotAllowed,
		ErrPayloadTooLarge, ErrTimeout,
	} {
		if errors.Is(err, sentinel) {
			return err
		}
	}
	if ce, ok := errors.AsType[cbError](err); ok {
		switch ce.Domain {
		case "CBErrorDomain":
			switch ce.Code {
			case 1: // CBErrorInvalidParameters
				return fmt.Errorf("%w: %v", ErrInvalidOptions, ce)
			case 3, 4, 7: // CBErrorNotConnected, CBErrorConnectionFailed, CBErrorPeripheralDisconnected
				return fmt.Errorf("%w: %v", ErrDisconnected, ce)
			case 6: // CBErrorConnectionTimeout
				return fmt.Errorf("%w: %v", ErrTimeout, ce)
			case 10: // CBErrorConnectionLimitReached
				return fmt.Errorf("%w: %v", ErrBusy, ce)
			case 13: // CBErrorOperationNotSupported
				return fmt.Errorf("%w: %v", ErrUnsupported, ce)
			}
		case "CBATTErrorDomain":
			switch ce.Code {
			case 0x02, 0x03, 0x06: // ReadNotPermitted, WriteNotPermitted, RequestNotSupported
				return fmt.Errorf("%w: %v", ErrNotAllowed, ce)
			case 0x05, 0x08, 0x0F: // InsufficientAuthentication, InsufficientAuthorization, InsufficientEncryption
				return fmt.Errorf("%w: %v", ErrDenied, ce)
			case 0x0A: // AttributeNotFound
				return fmt.Errorf("%w: %v", ErrNotFound, ce)
			case 0x0D: // InvalidAttributeValueLength
				return fmt.Errorf("%w: %v", ErrPayloadTooLarge, ce)
			}
		}
	}
	return err
}

func mapCBAdapterState(state int) AdapterState {
	switch state {
	case cbStateUnsupported:
		return AdapterUnsupported
	case cbStateUnauthorized:
		return AdapterUnauthorized
	case cbStatePoweredOff:
		return AdapterPoweredOff
	case cbStatePoweredOn:
		return AdapterPoweredOn
	default:
		return AdapterUnknown
	}
}

func cbStateErr(state int) error {
	switch state {
	case cbStatePoweredOff:
		return ErrPoweredOff
	case cbStateUnauthorized:
		return ErrDenied
	case cbStateUnsupported:
		return ErrUnsupported
	case cbStateResetting:
		return ErrDisconnected
	default:
		return ErrUnsupported
	}
}

func mapCBProperties(raw uint32) Properties {
	var out Properties
	if raw&cbPropBroadcast != 0 {
		out |= PropertyBroadcast
	}
	if raw&cbPropRead != 0 {
		out |= PropertyRead
	}
	if raw&cbPropWriteWithoutResponse != 0 {
		out |= PropertyWriteWithoutResponse
	}
	if raw&cbPropWrite != 0 {
		out |= PropertyWrite
	}
	if raw&(cbPropNotify|cbPropNotifyEncryptionRequired) != 0 {
		out |= PropertyNotify
	}
	if raw&(cbPropIndicate|cbPropIndicateEncryptionRequired) != 0 {
		out |= PropertyIndicate
	}
	if raw&cbPropAuthenticatedSignedWrites != 0 {
		out |= PropertyAuthenticatedSignedWrites
	}
	if raw&cbPropExtendedProperties != 0 {
		out |= PropertyExtendedProperties
	}
	return out
}

func parseCBManufacturerData(raw []byte) []ManufacturerData {
	if len(raw) < 2 {
		return nil
	}
	companyID := binary.LittleEndian.Uint16(raw[:2])
	return []ManufacturerData{{
		CompanyID: companyID,
		Data:      bytes.Clone(raw[2:]),
	}}
}

type cbAdvertisement struct {
	LocalName        string
	ServiceUUIDs     []string
	ManufacturerRaw  []byte
	Connectable      bool
	ConnectableKnown bool
}

type cbEnv interface {
	supported() bool
	declaresBluetoothUsage() bool
	authorization() int
	newManager(delegate appleDelegate) (cbManager, error)
}

type cbManager interface {
	state() int
	scanForPeripherals(serviceUUIDs []string)
	stopScan()
	retrievePeripherals(identifiers []string) []cbPeripheral
	connect(p cbPeripheral)
	cancelPeripheralConnection(p cbPeripheral)
	close()
}

type cbPeripheral interface {
	identifier() string
	name() string
	services() []cbService
	discoverServices(serviceUUIDs []string)
	discoverCharacteristics(charUUIDs []string, svc cbService)
	readValue(ch cbCharacteristic)
	writeValue(data []byte, ch cbCharacteristic, writeType int)
	maximumWriteValueLength(writeType int) int
	setNotifyValue(enabled bool, ch cbCharacteristic)
}

type cbService interface {
	key() uintptr
	uuid() string
	isPrimary() bool
	characteristics() []cbCharacteristic
}

type cbCharacteristic interface {
	key() uintptr
	uuid() string
	serviceUUID() string
	properties() uint32
	isNotifying() bool
}

type appleDelegate interface {
	didUpdateState(state int)
	didDiscoverPeripheral(p cbPeripheral, adv cbAdvertisement, rssi int)
	didConnectPeripheral(p cbPeripheral)
	didFailToConnectPeripheral(p cbPeripheral, err error)
	didDisconnectPeripheral(p cbPeripheral, err error)
	didDiscoverServices(p cbPeripheral, err error)
	didDiscoverCharacteristics(p cbPeripheral, svc cbService, err error)
	didUpdateValueForCharacteristic(p cbPeripheral, ch cbCharacteristic, value []byte, err error)
	didWriteValueForCharacteristic(p cbPeripheral, ch cbCharacteristic, err error)
	didUpdateNotificationState(p cbPeripheral, ch cbCharacteristic, err error)
}

type appleQueuedCmd struct {
	cancelled atomic.Bool
	run       func(cbManager)
	fail      func(error)
}

type appleActiveScan struct {
	id           uint64
	serviceUUIDs []string
	onResult     func(ScanResult)
	onEnded      func(error)
	started      bool
	stopped      bool
	queued       *appleQueuedCmd
}

type appleSub struct {
	id      uint64
	onValue func([]byte)
	onEnded func(error)
}

type appleConn struct {
	id          uint64
	deviceID    DeviceID
	peripheral  cbPeripheral
	peerID      string
	timeout     time.Duration
	timer       *time.Timer
	onState     func(ConnectionState, error)
	queued      *appleQueuedCmd
	connected   bool
	closed      bool
	maxWrite    int
	services    map[uint64]cbService
	svcByKey    map[uintptr]uint64
	chars       map[uint64]cbCharacteristic
	charByKey   map[uintptr]uint64
	svcWaiters  []func([]serviceInfo, error)
	charWaiters map[uint64][]func([]characteristicInfo, error)
	reads       map[uint64][]func([]byte, error)
	writes      map[uint64][]func(error)
	subs        map[uint64][]*appleSub
}

type appleBackend struct {
	env   cbEnv
	mgrMu sync.Mutex

	mu          sync.Mutex
	mgr         cbManager
	cbState     int
	closed      bool
	watchers    map[uint64]func(AdapterState)
	queued      []*appleQueuedCmd
	activeScan  *appleActiveScan
	peripherals map[DeviceID]cbPeripheral
	conns       map[uint64]*appleConn
	connsByPeer map[string]*appleConn
	nextID      atomic.Uint64
	warnOnce    sync.Once
}

func newAppleBackend(env cbEnv) *appleBackend {
	return &appleBackend{
		env:         env,
		cbState:     cbStateUnknown,
		watchers:    map[uint64]func(AdapterState){},
		peripherals: map[DeviceID]cbPeripheral{},
		conns:       map[uint64]*appleConn{},
		connsByPeer: map[string]*appleConn{},
	}
}

func (b *appleBackend) supported() bool {
	return b.env != nil && b.env.supported()
}

func (b *appleBackend) warnMissingUsage() {
	b.warnOnce.Do(func() {
		logging.Errorf("nsgo: package ble needs %s in the app's Info.plist (nsgo.yaml's apple.info)", appleBluetoothUsageKey)
	})
}

func (b *appleBackend) ensureManager() (cbManager, error) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	if b.mgr != nil {
		mgr := b.mgr
		b.mu.Unlock()
		return mgr, nil
	}
	b.mu.Unlock()

	if !b.supported() {
		return nil, ErrUnsupported
	}
	if !b.env.declaresBluetoothUsage() {
		b.warnMissingUsage()
		return nil, ErrDenied
	}
	switch b.env.authorization() {
	case cbAuthDenied, cbAuthRestricted:
		return nil, ErrDenied
	}

	b.mgrMu.Lock()
	defer b.mgrMu.Unlock()

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	if b.mgr != nil {
		mgr := b.mgr
		b.mu.Unlock()
		return mgr, nil
	}
	b.mu.Unlock()

	mgr, err := b.env.newManager(b)
	if err != nil {
		return nil, mapCBError(err)
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		mgr.close()
		return nil, ErrClosed
	}
	b.mgr = mgr
	curState := b.cbState
	b.mu.Unlock()

	if st := mgr.state(); curState == cbStateUnknown && st != cbStateUnknown {
		b.didUpdateState(st)
	}
	return mgr, nil
}

func (b *appleBackend) watchState(fn func(AdapterState)) func() {
	if fn == nil {
		return func() {}
	}
	id := b.nextID.Add(1)
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return func() {}
	}
	b.watchers[id] = fn
	hasMgr := b.mgr != nil
	curState := b.cbState
	b.mu.Unlock()

	stop := func() {
		b.mu.Lock()
		delete(b.watchers, id)
		b.mu.Unlock()
	}

	if !b.supported() {
		fn(AdapterUnsupported)
		return stop
	}
	if hasMgr {
		if st := mapCBAdapterState(curState); st != AdapterUnknown {
			fn(st)
		}
		return stop
	}

	// Read CBManager.authorization without instantiating CBCentralManager so
	// watching adapter state never triggers the system permission prompt.
	switch b.env.authorization() {
	case cbAuthDenied, cbAuthRestricted:
		fn(AdapterUnauthorized)
	case cbAuthAllowedAlways:
		if !b.env.declaresBluetoothUsage() {
			b.warnMissingUsage()
			fn(AdapterUnauthorized)
			return stop
		}
		go func() {
			if _, err := b.ensureManager(); err != nil {
				b.mu.Lock()
				_, stillWatching := b.watchers[id]
				b.mu.Unlock()
				if stillWatching {
					switch {
					case errors.Is(err, ErrDenied):
						fn(AdapterUnauthorized)
					case errors.Is(err, ErrUnsupported):
						fn(AdapterUnsupported)
					}
				}
			}
		}()
	case cbAuthNotDetermined:
		// Keep AdapterUnknown until an operation or permission request creates
		// the manager.
	}
	return stop
}

func (b *appleBackend) enqueueOrRun(run func(cbManager), fail func(error)) (*appleQueuedCmd, error) {
	mgr, err := b.ensureManager()
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	state := b.cbState
	switch state {
	case cbStatePoweredOn:
		b.mu.Unlock()
		run(mgr)
		return nil, nil
	case cbStateUnknown, cbStateResetting:
		cmd := &appleQueuedCmd{run: run, fail: fail}
		b.queued = append(b.queued, cmd)
		b.mu.Unlock()
		return cmd, nil
	default:
		b.mu.Unlock()
		return nil, cbStateErr(state)
	}
}

func (b *appleBackend) startScan(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	if opts.Transport != TransportLE {
		return nil, ErrUnsupported
	}
	var serviceUUIDs []string
	if len(opts.Services) > 0 {
		serviceUUIDs = make([]string, len(opts.Services))
		for i, u := range opts.Services {
			serviceUUIDs[i] = u.String()
		}
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	if b.activeScan != nil && !b.activeScan.stopped {
		b.mu.Unlock()
		return nil, ErrBusy
	}
	scan := &appleActiveScan{
		id:           b.nextID.Add(1),
		serviceUUIDs: serviceUUIDs,
		onResult:     onResult,
		onEnded:      onEnded,
	}
	b.activeScan = scan
	b.mu.Unlock()

	cmd, err := b.enqueueOrRun(func(mgr cbManager) {
		b.mu.Lock()
		if scan.stopped || b.closed || b.activeScan != scan {
			b.mu.Unlock()
			return
		}
		scan.started = true
		uuids := slices.Clone(scan.serviceUUIDs)
		b.mu.Unlock()
		mgr.scanForPeripherals(uuids)
	}, func(err error) {
		b.mu.Lock()
		if scan.stopped || b.activeScan != scan {
			b.mu.Unlock()
			return
		}
		scan.stopped = true
		b.activeScan = nil
		cb := scan.onEnded
		b.mu.Unlock()
		if cb != nil {
			cb(err)
		}
	})
	if err != nil {
		b.mu.Lock()
		if b.activeScan == scan {
			scan.stopped = true
			b.activeScan = nil
		}
		b.mu.Unlock()
		return nil, err
	}
	b.mu.Lock()
	scan.queued = cmd
	b.mu.Unlock()

	stop := func() {
		b.mu.Lock()
		if scan.stopped {
			b.mu.Unlock()
			return
		}
		scan.stopped = true
		if scan.queued != nil {
			scan.queued.cancelled.Store(true)
		}
		wasStarted := scan.started
		if b.activeScan == scan {
			b.activeScan = nil
		}
		mgr := b.mgr
		b.mu.Unlock()
		if wasStarted && mgr != nil {
			mgr.stopScan()
		}
	}
	return stop, nil
}

func (b *appleBackend) connect(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
	if transport != TransportLE {
		return 0, nil, ErrUnsupported
	}
	if device == "" {
		return 0, nil, ErrUnknownDevice
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	id := b.nextID.Add(1)
	conn := &appleConn{
		id:          id,
		deviceID:    device,
		timeout:     timeout,
		onState:     onState,
		maxWrite:    20,
		services:    map[uint64]cbService{},
		svcByKey:    map[uintptr]uint64{},
		chars:       map[uint64]cbCharacteristic{},
		charByKey:   map[uintptr]uint64{},
		charWaiters: map[uint64][]func([]characteristicInfo, error){},
		reads:       map[uint64][]func([]byte, error){},
		writes:      map[uint64][]func(error){},
		subs:        map[uint64][]*appleSub{},
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, nil, ErrClosed
	}
	b.conns[id] = conn
	b.mu.Unlock()

	cmd, err := b.enqueueOrRun(func(mgr cbManager) {
		b.beginConnect(mgr, conn)
	}, func(err error) {
		b.failConn(conn, err, true)
	})
	if err != nil {
		b.mu.Lock()
		delete(b.conns, id)
		conn.closed = true
		b.mu.Unlock()
		return 0, nil, err
	}
	b.mu.Lock()
	conn.queued = cmd
	b.mu.Unlock()

	stop := func() error {
		b.closeConn(conn, ErrClosed, false)
		return nil
	}
	return id, stop, nil
}

func (b *appleBackend) beginConnect(mgr cbManager, conn *appleConn) {
	b.mu.Lock()
	if conn.closed || b.closed {
		b.mu.Unlock()
		return
	}
	p := b.peripherals[conn.deviceID]
	b.mu.Unlock()

	if p == nil {
		found := mgr.retrievePeripherals([]string{string(conn.deviceID)})
		if len(found) > 0 && found[0] != nil {
			p = found[0]
			b.mu.Lock()
			if !b.closed {
				b.peripherals[DeviceID(p.identifier())] = p
			}
			b.mu.Unlock()
		}
	}
	if p == nil {
		b.failConn(conn, ErrUnknownDevice, true)
		return
	}

	peerID := p.identifier()
	b.mu.Lock()
	if conn.closed || b.closed {
		b.mu.Unlock()
		return
	}
	if existing, busy := b.connsByPeer[peerID]; busy && existing != conn && !existing.closed {
		b.mu.Unlock()
		b.failConn(conn, ErrBusy, true)
		return
	}
	conn.peripheral = p
	conn.peerID = peerID
	b.connsByPeer[peerID] = conn
	conn.timer = time.AfterFunc(conn.timeout, func() {
		b.handleConnectTimeout(conn)
	})
	b.mu.Unlock()

	mgr.connect(p)
}

func (b *appleBackend) handleConnectTimeout(conn *appleConn) {
	b.mu.Lock()
	if conn.closed || conn.connected {
		b.mu.Unlock()
		return
	}
	mgr := b.mgr
	p := conn.peripheral
	b.mu.Unlock()

	b.failConn(conn, ErrTimeout, true)
	if mgr != nil && p != nil {
		mgr.cancelPeripheralConnection(p)
	}
}

func (b *appleBackend) closeConn(conn *appleConn, cause error, notifyState bool) {
	b.mu.Lock()
	if conn.closed {
		b.mu.Unlock()
		return
	}
	conn.closed = true
	if conn.queued != nil {
		conn.queued.cancelled.Store(true)
	}
	if conn.timer != nil {
		conn.timer.Stop()
		conn.timer = nil
	}
	delete(b.conns, conn.id)
	if conn.peerID != "" && b.connsByPeer[conn.peerID] == conn {
		delete(b.connsByPeer, conn.peerID)
	}
	mgr := b.mgr
	p := conn.peripheral
	onState := conn.onState
	svcWaiters := conn.svcWaiters
	conn.svcWaiters = nil
	charWaiters := conn.charWaiters
	conn.charWaiters = nil
	reads := conn.reads
	conn.reads = nil
	writes := conn.writes
	conn.writes = nil
	subs := conn.subs
	conn.subs = nil
	b.mu.Unlock()

	if mgr != nil && p != nil && !notifyState {
		mgr.cancelPeripheralConnection(p)
	}
	for _, fn := range svcWaiters {
		if fn != nil {
			fn(nil, cause)
		}
	}
	for _, list := range charWaiters {
		for _, fn := range list {
			if fn != nil {
				fn(nil, cause)
			}
		}
	}
	for _, list := range reads {
		for _, fn := range list {
			if fn != nil {
				fn(nil, cause)
			}
		}
	}
	for _, list := range writes {
		for _, fn := range list {
			if fn != nil {
				fn(cause)
			}
		}
	}
	for _, list := range subs {
		for _, sub := range list {
			if sub.onEnded != nil {
				sub.onEnded(cause)
			}
		}
	}
	if notifyState && onState != nil {
		onState(ConnectionDisconnected, cause)
	}
}

func (b *appleBackend) failConn(conn *appleConn, cause error, notifyState bool) {
	b.closeConn(conn, cause, notifyState)
}

func (b *appleBackend) discoverServices(connID uint64, done func([]serviceInfo, error)) error {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed || !conn.connected || conn.peripheral == nil {
		b.mu.Unlock()
		return ErrClosed
	}
	first := len(conn.svcWaiters) == 0
	conn.svcWaiters = append(conn.svcWaiters, done)
	p := conn.peripheral
	b.mu.Unlock()

	if first {
		p.discoverServices(nil)
	}
	return nil
}

func (b *appleBackend) discoverCharacteristics(connID, serviceHandle uint64, done func([]characteristicInfo, error)) error {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed || !conn.connected || conn.peripheral == nil {
		b.mu.Unlock()
		return ErrClosed
	}
	svc, ok := conn.services[serviceHandle]
	if !ok {
		b.mu.Unlock()
		return ErrNotFound
	}
	first := len(conn.charWaiters[serviceHandle]) == 0
	conn.charWaiters[serviceHandle] = append(conn.charWaiters[serviceHandle], done)
	p := conn.peripheral
	b.mu.Unlock()

	if first {
		p.discoverCharacteristics(nil, svc)
	}
	return nil
}

func (b *appleBackend) read(connID, charHandle uint64, done func([]byte, error)) error {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed || !conn.connected || conn.peripheral == nil {
		b.mu.Unlock()
		return ErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		b.mu.Unlock()
		return ErrNotFound
	}
	conn.reads[charHandle] = append(conn.reads[charHandle], done)
	p := conn.peripheral
	b.mu.Unlock()

	p.readValue(ch)
	return nil
}

func (b *appleBackend) write(connID, charHandle uint64, data []byte, withoutResponse bool, done func(error)) error {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed || !conn.connected || conn.peripheral == nil {
		b.mu.Unlock()
		return ErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		b.mu.Unlock()
		return ErrNotFound
	}
	p := conn.peripheral
	if !withoutResponse {
		conn.writes[charHandle] = append(conn.writes[charHandle], done)
	}
	b.mu.Unlock()

	if withoutResponse {
		p.writeValue(bytes.Clone(data), ch, cbWriteWithoutResponse)
		if done != nil {
			done(nil)
		}
		return nil
	}
	p.writeValue(bytes.Clone(data), ch, cbWriteWithResponse)
	return nil
}

func (b *appleBackend) maxWriteLength(connID uint64) int {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return 0
	}
	p := conn.peripheral
	cached := conn.maxWrite
	b.mu.Unlock()

	if p != nil {
		if n := p.maximumWriteValueLength(cbWriteWithoutResponse); n > 0 {
			b.mu.Lock()
			if !conn.closed {
				conn.maxWrite = n
			}
			b.mu.Unlock()
			return n
		}
	}
	if cached > 0 {
		return cached
	}
	return 20
}

func (b *appleBackend) subscribe(connID, charHandle uint64, onValue func([]byte), onEnded func(error)) (func() error, error) {
	b.mu.Lock()
	conn := b.conns[connID]
	if conn == nil || conn.closed || !conn.connected || conn.peripheral == nil {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		b.mu.Unlock()
		return nil, ErrNotFound
	}
	sub := &appleSub{
		id:      b.nextID.Add(1),
		onValue: onValue,
		onEnded: onEnded,
	}
	enable := len(conn.subs[charHandle]) == 0
	conn.subs[charHandle] = append(conn.subs[charHandle], sub)
	p := conn.peripheral
	b.mu.Unlock()

	if enable {
		p.setNotifyValue(true, ch)
	}
	stop := func() error {
		b.mu.Lock()
		if conn.closed || conn.subs == nil {
			b.mu.Unlock()
			return nil
		}
		list := conn.subs[charHandle]
		idx := -1
		for i, s := range list {
			if s.id == sub.id {
				idx = i
				break
			}
		}
		if idx < 0 {
			b.mu.Unlock()
			return nil
		}
		list = slices.Delete(list, idx, idx+1)
		disable := len(list) == 0
		if disable {
			delete(conn.subs, charHandle)
		} else {
			conn.subs[charHandle] = list
		}
		p := conn.peripheral
		b.mu.Unlock()

		if disable && p != nil {
			p.setNotifyValue(false, ch)
		}
		return nil
	}
	return stop, nil
}

func (b *appleBackend) startAdvertising(AdvertiseOptions, func(error)) (func() error, error) {
	return nil, ErrUnsupported
}

func (b *appleBackend) startServer([]localServiceInfo, func(error)) (uint64, func() error, error) {
	return 0, nil, ErrUnsupported
}

func (b *appleBackend) notify(uint64, uint64, []byte) error {
	return ErrUnsupported
}

func (b *appleBackend) close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	mgr := b.mgr
	b.mgr = nil
	scan := b.activeScan
	b.activeScan = nil
	if scan != nil {
		scan.stopped = true
	}
	queued := b.queued
	b.queued = nil
	conns := make([]*appleConn, 0, len(b.conns))
	for _, c := range b.conns {
		conns = append(conns, c)
	}
	b.watchers = map[uint64]func(AdapterState){}
	b.peripherals = map[DeviceID]cbPeripheral{}
	b.mu.Unlock()

	for _, cmd := range queued {
		cmd.cancelled.Store(true)
	}
	for _, c := range conns {
		b.closeConn(c, ErrClosed, false)
	}
	if mgr != nil {
		if scan != nil && scan.started {
			mgr.stopScan()
		}
		mgr.close()
	}
}

// --- appleDelegate callbacks ---

func (b *appleBackend) didUpdateState(state int) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.cbState = state
	mgr := b.mgr
	watchers := make([]func(AdapterState), 0, len(b.watchers))
	for _, w := range b.watchers {
		watchers = append(watchers, w)
	}

	var dropScan *appleActiveScan
	var dropConns []*appleConn
	var drain []*appleQueuedCmd

	if state != cbStatePoweredOn && state != cbStateUnknown {
		// On resetting, poweredOff, unauthorized, or unsupported, CoreBluetooth
		// invalidates active scans and drops open connections.
		if b.activeScan != nil && b.activeScan.started && !b.activeScan.stopped {
			dropScan = b.activeScan
			dropScan.stopped = true
			b.activeScan = nil
		}
		for _, c := range b.conns {
			if c.peripheral != nil {
				dropConns = append(dropConns, c)
			}
		}
	}
	if state != cbStateUnknown && state != cbStateResetting {
		drain = b.queued
		b.queued = nil
	}
	b.mu.Unlock()

	mapped := mapCBAdapterState(state)
	for _, w := range watchers {
		w(mapped)
	}
	if dropScan != nil && dropScan.onEnded != nil {
		dropScan.onEnded(cbStateErr(state))
	}
	for _, c := range dropConns {
		cause := ErrDisconnected
		if state == cbStatePoweredOff {
			cause = ErrPoweredOff
		} else if state == cbStateUnauthorized {
			cause = ErrDenied
		} else if state == cbStateUnsupported {
			cause = ErrUnsupported
		}
		b.failConn(c, cause, true)
	}
	for _, cmd := range drain {
		if cmd.cancelled.Load() {
			continue
		}
		if state == cbStatePoweredOn && mgr != nil {
			cmd.run(mgr)
		} else if cmd.fail != nil {
			cmd.fail(cbStateErr(state))
		}
	}
}

func (b *appleBackend) didDiscoverPeripheral(p cbPeripheral, adv cbAdvertisement, rssi int) {
	if p == nil {
		return
	}
	id := DeviceID(p.identifier())
	if id == "" {
		return
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.peripherals[id] = p
	scan := b.activeScan
	var onResult func(ScanResult)
	if scan != nil && !scan.stopped {
		onResult = scan.onResult
	}
	b.mu.Unlock()

	if onResult == nil {
		return
	}
	name := adv.LocalName
	if name == "" {
		name = p.name()
	}
	var uuids []UUID
	for _, raw := range adv.ServiceUUIDs {
		if u, err := ParseUUID(raw); err == nil {
			uuids = append(uuids, u)
		}
	}
	res := ScanResult{
		Transport:        TransportLE,
		DeviceID:         id,
		Name:             name,
		RSSI:             rssi,
		ServiceUUIDs:     uuids,
		ManufacturerData: parseCBManufacturerData(adv.ManufacturerRaw),
		Connectable:      adv.Connectable,
		ConnectableKnown: adv.ConnectableKnown,
	}
	onResult(res)
}

func (b *appleBackend) didConnectPeripheral(p cbPeripheral) {
	if p == nil {
		return
	}
	peerID := p.identifier()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	if conn.timer != nil {
		conn.timer.Stop()
		conn.timer = nil
	}
	conn.connected = true
	onState := conn.onState
	b.mu.Unlock()

	if n := p.maximumWriteValueLength(cbWriteWithoutResponse); n > 0 {
		b.mu.Lock()
		if !conn.closed {
			conn.maxWrite = n
		}
		b.mu.Unlock()
	}
	if onState != nil {
		onState(ConnectionConnected, nil)
	}
}

func (b *appleBackend) didFailToConnectPeripheral(p cbPeripheral, err error) {
	if p == nil {
		return
	}
	peerID := p.identifier()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	b.mu.Unlock()
	if conn == nil {
		return
	}
	cause := mapCBError(err)
	if cause == nil {
		cause = ErrDisconnected
	}
	b.failConn(conn, cause, true)
}

func (b *appleBackend) didDisconnectPeripheral(p cbPeripheral, err error) {
	if p == nil {
		return
	}
	peerID := p.identifier()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	// A connection that has not opened cannot drop: this one is the end of an
	// earlier connection to the peripheral, which the app closed and reopened.
	stale := conn == nil || !conn.connected
	b.mu.Unlock()
	if stale {
		return
	}
	cause := mapCBError(err)
	if cause == nil {
		cause = ErrDisconnected
	}
	b.failConn(conn, cause, true)
}

func (b *appleBackend) didDiscoverServices(p cbPeripheral, err error) {
	if p == nil {
		return
	}
	peerID := p.identifier()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	waiters := conn.svcWaiters
	conn.svcWaiters = nil
	if err != nil {
		b.mu.Unlock()
		mapped := mapCBError(err)
		for _, fn := range waiters {
			if fn != nil {
				fn(nil, mapped)
			}
		}
		return
	}
	b.mu.Unlock()

	rawServices := p.services()
	infos := make([]serviceInfo, 0, len(rawServices))

	b.mu.Lock()
	if conn.closed {
		b.mu.Unlock()
		for _, fn := range waiters {
			if fn != nil {
				fn(nil, ErrClosed)
			}
		}
		return
	}
	for _, svc := range rawServices {
		if svc == nil {
			continue
		}
		u, parseErr := ParseUUID(svc.uuid())
		if parseErr != nil {
			continue
		}
		k := svc.key()
		handle, exists := conn.svcByKey[k]
		if !exists {
			handle = b.nextID.Add(1)
			conn.svcByKey[k] = handle
		}
		conn.services[handle] = svc
		infos = append(infos, serviceInfo{
			UUID:    u,
			Primary: svc.isPrimary(),
			handle:  handle,
		})
	}
	b.mu.Unlock()

	for _, fn := range waiters {
		if fn != nil {
			fn(slices.Clone(infos), nil)
		}
	}
}

func (b *appleBackend) didDiscoverCharacteristics(p cbPeripheral, svc cbService, err error) {
	if p == nil || svc == nil {
		return
	}
	peerID := p.identifier()
	svcKey := svc.key()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	svcHandle, ok := conn.svcByKey[svcKey]
	if !ok {
		b.mu.Unlock()
		return
	}
	waiters := conn.charWaiters[svcHandle]
	delete(conn.charWaiters, svcHandle)
	if err != nil {
		b.mu.Unlock()
		mapped := mapCBError(err)
		for _, fn := range waiters {
			if fn != nil {
				fn(nil, mapped)
			}
		}
		return
	}
	b.mu.Unlock()

	svcUUID, _ := ParseUUID(svc.uuid())
	rawChars := svc.characteristics()
	infos := make([]characteristicInfo, 0, len(rawChars))

	b.mu.Lock()
	if conn.closed {
		b.mu.Unlock()
		for _, fn := range waiters {
			if fn != nil {
				fn(nil, ErrClosed)
			}
		}
		return
	}
	for _, ch := range rawChars {
		if ch == nil {
			continue
		}
		u, parseErr := ParseUUID(ch.uuid())
		if parseErr != nil {
			continue
		}
		sUUID := svcUUID
		if sRaw := ch.serviceUUID(); sRaw != "" {
			if parsed, perr := ParseUUID(sRaw); perr == nil {
				sUUID = parsed
			}
		}
		k := ch.key()
		handle, exists := conn.charByKey[k]
		if !exists {
			handle = b.nextID.Add(1)
			conn.charByKey[k] = handle
		}
		conn.chars[handle] = ch
		infos = append(infos, characteristicInfo{
			UUID:        u,
			ServiceUUID: sUUID,
			Properties:  mapCBProperties(ch.properties()),
			handle:      handle,
		})
	}
	b.mu.Unlock()

	for _, fn := range waiters {
		if fn != nil {
			fn(slices.Clone(infos), nil)
		}
	}
}

func (b *appleBackend) didUpdateValueForCharacteristic(p cbPeripheral, ch cbCharacteristic, value []byte, err error) {
	if p == nil || ch == nil {
		return
	}
	peerID := p.identifier()
	chKey := ch.key()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	charHandle, ok := conn.charByKey[chKey]
	if !ok {
		b.mu.Unlock()
		return
	}
	if queue := conn.reads[charHandle]; len(queue) > 0 {
		done := queue[0]
		if len(queue) == 1 {
			delete(conn.reads, charHandle)
		} else {
			conn.reads[charHandle] = queue[1:]
		}
		b.mu.Unlock()
		if done != nil {
			if err != nil {
				done(nil, mapCBError(err))
			} else {
				done(bytes.Clone(value), nil)
			}
		}
		return
	}
	subs := slices.Clone(conn.subs[charHandle])
	b.mu.Unlock()

	if err != nil {
		return
	}
	for _, sub := range subs {
		if sub.onValue != nil {
			sub.onValue(bytes.Clone(value))
		}
	}
}

func (b *appleBackend) didWriteValueForCharacteristic(p cbPeripheral, ch cbCharacteristic, err error) {
	if p == nil || ch == nil {
		return
	}
	peerID := p.identifier()
	chKey := ch.key()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	charHandle, ok := conn.charByKey[chKey]
	if !ok {
		b.mu.Unlock()
		return
	}
	queue := conn.writes[charHandle]
	if len(queue) == 0 {
		b.mu.Unlock()
		return
	}
	done := queue[0]
	if len(queue) == 1 {
		delete(conn.writes, charHandle)
	} else {
		conn.writes[charHandle] = queue[1:]
	}
	b.mu.Unlock()

	if done != nil {
		done(mapCBError(err))
	}
}

func (b *appleBackend) didUpdateNotificationState(p cbPeripheral, ch cbCharacteristic, err error) {
	if p == nil || ch == nil {
		return
	}
	peerID := p.identifier()
	chKey := ch.key()
	b.mu.Lock()
	conn := b.connsByPeer[peerID]
	if conn == nil || conn.closed {
		b.mu.Unlock()
		return
	}
	charHandle, ok := conn.charByKey[chKey]
	if !ok {
		b.mu.Unlock()
		return
	}
	if err == nil && ch.isNotifying() {
		b.mu.Unlock()
		return
	}
	subs := conn.subs[charHandle]
	delete(conn.subs, charHandle)
	b.mu.Unlock()

	cause := mapCBError(err)
	if cause == nil {
		cause = ErrDisconnected
	}
	for _, sub := range subs {
		if sub.onEnded != nil {
			sub.onEnded(cause)
		}
	}
}
