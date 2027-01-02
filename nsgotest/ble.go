package nsgotest

import (
	"bytes"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// BLETransport selects the simulated Bluetooth radio transport in nsgotest's
// Bluetooth model (matching ble.Transport values without importing package ble).
type BLETransport uint8

const (
	// BLETransportLE is Bluetooth Low Energy.
	BLETransportLE BLETransport = BLETransport(driver.BLETransportLE)
	// BLETransportClassic is BR/EDR Classic Bluetooth.
	BLETransportClassic BLETransport = BLETransport(driver.BLETransportClassic)
)

// BLEAdapterState is the simulated Bluetooth adapter state in nsgotest's
// Bluetooth model (matching ble.AdapterState values).
type BLEAdapterState uint8

const (
	BLEAdapterUnknown      BLEAdapterState = BLEAdapterState(driver.BLEAdapterUnknown)
	BLEAdapterUnsupported  BLEAdapterState = BLEAdapterState(driver.BLEAdapterUnsupported)
	BLEAdapterUnauthorized BLEAdapterState = BLEAdapterState(driver.BLEAdapterUnauthorized)
	BLEAdapterPoweredOff   BLEAdapterState = BLEAdapterState(driver.BLEAdapterPoweredOff)
	BLEAdapterPoweredOn    BLEAdapterState = BLEAdapterState(driver.BLEAdapterPoweredOn)
)

// BLEProperties are simulated GATT characteristic property flags (matching
// ble.Properties bit values).
type BLEProperties uint32

const (
	BLEPropertyBroadcast BLEProperties = 1 << iota
	BLEPropertyRead
	BLEPropertyWriteWithoutResponse
	BLEPropertyWrite
	BLEPropertyNotify
	BLEPropertyIndicate
	BLEPropertyAuthenticatedSignedWrites
	BLEPropertyExtendedProperties
)

// BLEManufacturerData is manufacturer-specific advertisement data in nsgotest's
// Bluetooth model.
type BLEManufacturerData struct {
	CompanyID uint16
	Data      []byte
}

// BLEScanResult is one advertisement emitted by EmitBLEScanResult.
// ServiceUUIDs accept 16-bit, 32-bit, or 128-bit hexadecimal UUID strings.
type BLEScanResult struct {
	Transport        BLETransport
	DeviceID         string
	Name             string
	RSSI             int
	ServiceUUIDs     []string
	ManufacturerData []BLEManufacturerData
	Connectable      bool
	ConnectableKnown bool
}

// BLEDevice describes a simulated Bluetooth peripheral in nsgotest's headless
// Bluetooth model. UUID fields accept 16-bit, 32-bit, or 128-bit hexadecimal
// strings (such as "180d" or canonical 128-bit UUIDs).
type BLEDevice struct {
	ID               string
	Transport        BLETransport
	Name             string
	RSSI             int
	ServiceUUIDs     []string
	ManufacturerData []BLEManufacturerData
	Connectable      bool
	ConnectableKnown bool
	MaxWriteLength   int // zero defaults to 20
	ConnectErr       error
	Services         []BLEService
}

// BLEService describes a simulated GATT service on a BLEDevice.
type BLEService struct {
	UUID            string
	Primary         bool
	Characteristics []BLECharacteristic
}

// BLECharacteristic describes a simulated GATT characteristic on a BLEService.
type BLECharacteristic struct {
	UUID         string
	Properties   BLEProperties
	Value        []byte
	ReadErr      error
	WriteErr     error
	SubscribeErr error
}

// BLEWrite records one Write issued by the app in nsgotest's Bluetooth model.
// ServiceUUID and Characteristic hold canonical lowercase 128-bit UUID strings.
type BLEWrite struct {
	DeviceID        string
	ServiceUUID     string
	Characteristic  string
	Data            []byte
	WithoutResponse bool
}

type fakeBLEScan struct {
	transport uint8
	onResult  func(driver.BLEScanResult)
	onEnded   func(error)
	stopped   bool
}

type fakeBLECharState struct {
	handle       uint64
	uuid         [16]byte
	serviceUUID  [16]byte
	properties   uint32
	value        []byte
	readErr      error
	writeErr     error
	subscribeErr error
}

type fakeBLEServiceState struct {
	handle  uint64
	uuid    [16]byte
	primary bool
	chars   []*fakeBLECharState
}

type fakeBLESub struct {
	id      uint64
	onValue func([]byte)
	onEnded func(error)
}

type fakeBLEConn struct {
	id       uint64
	deviceID string
	maxWrite int
	onState  func(uint8, error)
	closed   bool
	services map[uint64]*fakeBLEServiceState
	svcOrder []*fakeBLEServiceState
	chars    map[uint64]*fakeBLECharState
	subs     map[uint64][]*fakeBLESub
}

type fakeBLE struct {
	t   testing.TB
	app *App

	mu        sync.Mutex
	supported bool
	state     uint8
	devices   []BLEDevice
	watchers  map[uint64]func(uint8)
	scan      *fakeBLEScan
	conns     map[uint64]*fakeBLEConn
	writes    []BLEWrite
	nextID    atomic.Uint64
}

func newFakeBLE(t testing.TB, app *App) *fakeBLE {
	return &fakeBLE{
		t:         t,
		app:       app,
		supported: true,
		state:     driver.BLEAdapterPoweredOn,
		watchers:  map[uint64]func(uint8){},
		conns:     map[uint64]*fakeBLEConn{},
	}
}

func (f *fakeBLE) host() *driver.BLETest {
	return &driver.BLETest{
		Supported:               f.isSupported,
		WatchState:              f.watchState,
		StartScan:               f.startScan,
		Connect:                 f.connect,
		DiscoverServices:        f.discoverServices,
		DiscoverCharacteristics: f.discoverCharacteristics,
		Read:                    f.read,
		Write:                   f.write,
		MaxWriteLength:          f.maxWriteLength,
		Subscribe:               f.subscribe,
		StartAdvertising:        f.startAdvertising,
		StartServer:             f.startServer,
		Notify:                  f.notify,
		Close:                   f.close,
	}
}

func (f *fakeBLE) isSupported() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.supported
}

func (f *fakeBLE) effectiveStateLocked() uint8 {
	if !f.supported {
		return driver.BLEAdapterUnsupported
	}
	return f.state
}

func (f *fakeBLE) stateErrLocked() error {
	if !f.supported {
		return driver.BLEErrUnsupported
	}
	switch f.state {
	case driver.BLEAdapterPoweredOn:
		return nil
	case driver.BLEAdapterPoweredOff:
		return driver.BLEErrPoweredOff
	case driver.BLEAdapterUnauthorized:
		return driver.BLEErrDenied
	default:
		return driver.BLEErrUnsupported
	}
}

func (f *fakeBLE) watchState(fn func(uint8)) func() {
	if fn == nil {
		return func() {}
	}
	id := f.nextID.Add(1)
	f.mu.Lock()
	f.watchers[id] = fn
	st := f.effectiveStateLocked()
	f.mu.Unlock()

	fn(st)
	return func() {
		f.mu.Lock()
		delete(f.watchers, id)
		f.mu.Unlock()
	}
}

func cloneBLEDevice(d BLEDevice) BLEDevice {
	out := d
	out.ServiceUUIDs = slices.Clone(d.ServiceUUIDs)
	if len(d.ManufacturerData) > 0 {
		out.ManufacturerData = make([]BLEManufacturerData, len(d.ManufacturerData))
		for i, m := range d.ManufacturerData {
			out.ManufacturerData[i] = BLEManufacturerData{CompanyID: m.CompanyID, Data: bytes.Clone(m.Data)}
		}
	}
	if len(d.Services) > 0 {
		out.Services = make([]BLEService, len(d.Services))
		for i, s := range d.Services {
			sc := s
			if len(s.Characteristics) > 0 {
				sc.Characteristics = make([]BLECharacteristic, len(s.Characteristics))
				for j, c := range s.Characteristics {
					cc := c
					cc.Value = bytes.Clone(c.Value)
					sc.Characteristics[j] = cc
				}
			}
			out.Services[i] = sc
		}
	}
	return out
}

func parseBLEUUIDs(raw []string) [][16]byte {
	if len(raw) == 0 {
		return nil
	}
	out := make([][16]byte, 0, len(raw))
	for _, s := range raw {
		if u, err := driver.ParseBLEUUID(s); err == nil {
			out = append(out, u)
		}
	}
	return out
}

func (f *fakeBLE) startScan(transport uint8, onResult func(driver.BLEScanResult), onEnded func(error)) (func(), error) {
	f.mu.Lock()
	if err := f.stateErrLocked(); err != nil {
		f.mu.Unlock()
		return nil, err
	}
	if f.scan != nil && !f.scan.stopped {
		f.mu.Unlock()
		return nil, driver.BLEErrBusy
	}
	sc := &fakeBLEScan{
		transport: transport,
		onResult:  onResult,
		onEnded:   onEnded,
	}
	f.scan = sc
	var initial []driver.BLEScanResult
	for _, d := range f.devices {
		if uint8(d.Transport) != transport {
			continue
		}
		mdata := make([]driver.BLEManufacturerData, len(d.ManufacturerData))
		for i, m := range d.ManufacturerData {
			mdata[i] = driver.BLEManufacturerData{CompanyID: m.CompanyID, Data: bytes.Clone(m.Data)}
		}
		initial = append(initial, driver.BLEScanResult{
			Transport:        uint8(d.Transport),
			DeviceID:         d.ID,
			Name:             d.Name,
			RSSI:             d.RSSI,
			ServiceUUIDs:     parseBLEUUIDs(d.ServiceUUIDs),
			ManufacturerData: mdata,
			Connectable:      d.Connectable,
			ConnectableKnown: d.ConnectableKnown,
		})
	}
	f.mu.Unlock()

	if onResult != nil {
		for _, r := range initial {
			onResult(r)
		}
	}
	stop := func() {
		f.mu.Lock()
		sc.stopped = true
		if f.scan == sc {
			f.scan = nil
		}
		f.mu.Unlock()
	}
	return stop, nil
}

func (f *fakeBLE) connect(device string, transport uint8, _ int64, onState func(uint8, error)) (uint64, func() error, error) {
	f.mu.Lock()
	if err := f.stateErrLocked(); err != nil {
		f.mu.Unlock()
		return 0, nil, err
	}
	var found *BLEDevice
	for i := range f.devices {
		if f.devices[i].ID == device && uint8(f.devices[i].Transport) == transport {
			found = &f.devices[i]
			break
		}
	}
	if found == nil {
		f.mu.Unlock()
		return 0, nil, driver.BLEErrUnknownDevice
	}
	if found.ConnectErr != nil {
		err := found.ConnectErr
		f.mu.Unlock()
		return 0, nil, err
	}
	id := f.nextID.Add(1)
	maxWrite := found.MaxWriteLength
	if maxWrite <= 0 {
		maxWrite = 20
	}
	conn := &fakeBLEConn{
		id:       id,
		deviceID: device,
		maxWrite: maxWrite,
		onState:  onState,
		services: map[uint64]*fakeBLEServiceState{},
		chars:    map[uint64]*fakeBLECharState{},
		subs:     map[uint64][]*fakeBLESub{},
	}
	for _, s := range found.Services {
		svcUUID, err := driver.ParseBLEUUID(s.UUID)
		if err != nil {
			continue
		}
		svcHandle := f.nextID.Add(1)
		ss := &fakeBLEServiceState{
			handle:  svcHandle,
			uuid:    svcUUID,
			primary: s.Primary,
		}
		for _, c := range s.Characteristics {
			charUUID, err := driver.ParseBLEUUID(c.UUID)
			if err != nil {
				continue
			}
			chHandle := f.nextID.Add(1)
			cs := &fakeBLECharState{
				handle:       chHandle,
				uuid:         charUUID,
				serviceUUID:  svcUUID,
				properties:   uint32(c.Properties),
				value:        bytes.Clone(c.Value),
				readErr:      c.ReadErr,
				writeErr:     c.WriteErr,
				subscribeErr: c.SubscribeErr,
			}
			ss.chars = append(ss.chars, cs)
			conn.chars[chHandle] = cs
		}
		conn.services[svcHandle] = ss
		conn.svcOrder = append(conn.svcOrder, ss)
	}
	f.conns[id] = conn
	f.mu.Unlock()

	if onState != nil {
		onState(driver.BLEConnectionConnected, nil)
	}
	stop := func() error {
		f.mu.Lock()
		conn.closed = true
		delete(f.conns, id)
		conn.subs = nil
		f.mu.Unlock()
		return nil
	}
	return id, stop, nil
}

func (f *fakeBLE) discoverServices(connID uint64, done func([]driver.BLEServiceInfo, error)) error {
	f.mu.Lock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		f.mu.Unlock()
		return driver.BLEErrClosed
	}
	out := make([]driver.BLEServiceInfo, len(conn.svcOrder))
	for i, s := range conn.svcOrder {
		out[i] = driver.BLEServiceInfo{
			UUID:    s.uuid,
			Primary: s.primary,
			Handle:  s.handle,
		}
	}
	f.mu.Unlock()
	if done != nil {
		done(out, nil)
	}
	return nil
}

func (f *fakeBLE) discoverCharacteristics(connID, svcHandle uint64, done func([]driver.BLECharacteristicInfo, error)) error {
	f.mu.Lock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		f.mu.Unlock()
		return driver.BLEErrClosed
	}
	svc, ok := conn.services[svcHandle]
	if !ok {
		f.mu.Unlock()
		return driver.BLEErrNotFound
	}
	out := make([]driver.BLECharacteristicInfo, len(svc.chars))
	for i, c := range svc.chars {
		out[i] = driver.BLECharacteristicInfo{
			UUID:        c.uuid,
			ServiceUUID: c.serviceUUID,
			Properties:  c.properties,
			Handle:      c.handle,
		}
	}
	f.mu.Unlock()
	if done != nil {
		done(out, nil)
	}
	return nil
}

func (f *fakeBLE) read(connID, charHandle uint64, done func([]byte, error)) error {
	f.mu.Lock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		f.mu.Unlock()
		return driver.BLEErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		f.mu.Unlock()
		return driver.BLEErrNotFound
	}
	err := ch.readErr
	val := bytes.Clone(ch.value)
	f.mu.Unlock()
	if done != nil {
		if err != nil {
			done(nil, err)
		} else {
			done(val, nil)
		}
	}
	return nil
}

func (f *fakeBLE) write(connID, charHandle uint64, data []byte, withoutResponse bool, done func(error)) error {
	f.mu.Lock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		f.mu.Unlock()
		return driver.BLEErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		f.mu.Unlock()
		return driver.BLEErrNotFound
	}
	if ch.writeErr != nil {
		err := ch.writeErr
		f.mu.Unlock()
		if done != nil {
			done(err)
		}
		return nil
	}
	cloned := bytes.Clone(data)
	ch.value = cloned
	f.writes = append(f.writes, BLEWrite{
		DeviceID:        conn.deviceID,
		ServiceUUID:     driver.FormatBLEUUID(ch.serviceUUID),
		Characteristic:  driver.FormatBLEUUID(ch.uuid),
		Data:            bytes.Clone(cloned),
		WithoutResponse: withoutResponse,
	})
	f.mu.Unlock()
	if done != nil {
		done(nil)
	}
	return nil
}

func (f *fakeBLE) maxWriteLength(connID uint64) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		return 0
	}
	return conn.maxWrite
}

func (f *fakeBLE) subscribe(connID, charHandle uint64, onValue func([]byte), onEnded func(error)) (func() error, error) {
	f.mu.Lock()
	conn := f.conns[connID]
	if conn == nil || conn.closed {
		f.mu.Unlock()
		return nil, driver.BLEErrClosed
	}
	ch, ok := conn.chars[charHandle]
	if !ok {
		f.mu.Unlock()
		return nil, driver.BLEErrNotFound
	}
	if ch.subscribeErr != nil {
		err := ch.subscribeErr
		f.mu.Unlock()
		return nil, err
	}
	sub := &fakeBLESub{
		id:      f.nextID.Add(1),
		onValue: onValue,
		onEnded: onEnded,
	}
	conn.subs[charHandle] = append(conn.subs[charHandle], sub)
	f.mu.Unlock()

	stop := func() error {
		f.mu.Lock()
		if !conn.closed && conn.subs != nil {
			list := conn.subs[charHandle]
			for i, s := range list {
				if s.id == sub.id {
					conn.subs[charHandle] = slices.Delete(list, i, i+1)
					break
				}
			}
		}
		f.mu.Unlock()
		return nil
	}
	return stop, nil
}

func (f *fakeBLE) startAdvertising(_ func(error)) (func() error, error) {
	f.mu.Lock()
	err := f.stateErrLocked()
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return func() error { return nil }, nil
}

func (f *fakeBLE) startServer(_ []driver.BLELocalServiceInfo, onReady func(error)) (uint64, func() error, error) {
	f.mu.Lock()
	err := f.stateErrLocked()
	f.mu.Unlock()
	if err != nil {
		return 0, nil, err
	}
	id := f.nextID.Add(1)
	if onReady != nil {
		onReady(nil)
	}
	return id, func() error { return nil }, nil
}

func (f *fakeBLE) notify(_, _ uint64, _ []byte) error {
	f.mu.Lock()
	err := f.stateErrLocked()
	f.mu.Unlock()
	return err
}

func (f *fakeBLE) close() {
	f.mu.Lock()
	f.scan = nil
	f.conns = map[uint64]*fakeBLEConn{}
	f.watchers = map[uint64]func(uint8){}
	f.mu.Unlock()
}

func (f *fakeBLE) notifyWatchers(st uint8, dropErr error) {
	f.mu.Lock()
	watchers := make([]func(uint8), 0, len(f.watchers))
	for _, w := range f.watchers {
		watchers = append(watchers, w)
	}
	var endedScan *fakeBLEScan
	var dropConns []*fakeBLEConn
	if dropErr != nil {
		if f.scan != nil && !f.scan.stopped {
			endedScan = f.scan
			endedScan.stopped = true
			f.scan = nil
		}
		for id, c := range f.conns {
			if !c.closed {
				c.closed = true
				dropConns = append(dropConns, c)
			}
			delete(f.conns, id)
		}
	}
	f.mu.Unlock()

	for _, w := range watchers {
		w(st)
	}
	if endedScan != nil && endedScan.onEnded != nil {
		endedScan.onEnded(dropErr)
	}
	for _, c := range dropConns {
		if c.onState != nil {
			c.onState(driver.BLEConnectionDisconnected, dropErr)
		}
	}
}

func (a *App) bleRoot() *App {
	if a.owner != nil {
		return a.owner
	}
	return a
}

// SetBLESupported controls whether this app's fake Bluetooth backend reports
// support (true by default in headless tests). When false, ble.Supported
// returns false, ble.State reports ble.AdapterUnsupported, and operations
// return ble.ErrUnsupported.
func (a *App) SetBLESupported(supported bool) {
	r := a.bleRoot()
	r.ble.mu.Lock()
	r.ble.supported = supported
	st := r.ble.effectiveStateLocked()
	r.ble.mu.Unlock()
	var dropErr error
	if !supported {
		dropErr = driver.BLEErrUnsupported
	}
	r.ble.notifyWatchers(st, dropErr)
	a.Settle()
}

// SetBLEState updates the simulated Bluetooth adapter state (BLEAdapterPoweredOn
// by default in headless tests) and settles reactive updates. Transitioning out
// of BLEAdapterPoweredOn ends active scans and disconnects open connections.
func (a *App) SetBLEState(state BLEAdapterState) {
	r := a.bleRoot()
	r.ble.mu.Lock()
	r.ble.state = uint8(state)
	st := r.ble.effectiveStateLocked()
	dropErr := r.ble.stateErrLocked()
	r.ble.mu.Unlock()
	r.ble.notifyWatchers(st, dropErr)
	a.Settle()
}

// SetBLEDevices sets the simulated Bluetooth peripherals discoverable and
// connectable in this app's headless Bluetooth model.
func (a *App) SetBLEDevices(devices ...BLEDevice) {
	r := a.bleRoot()
	cloned := make([]BLEDevice, len(devices))
	for i, d := range devices {
		cloned[i] = cloneBLEDevice(d)
	}
	r.ble.mu.Lock()
	r.ble.devices = cloned
	r.ble.mu.Unlock()
}

// EmitBLEScanResult delivers an additional advertisement to an active ble.StartScan
// session and settles posted callbacks.
func (a *App) EmitBLEScanResult(res BLEScanResult) {
	a.t.Helper()
	r := a.bleRoot()
	r.ble.mu.Lock()
	sc := r.ble.scan
	var onResult func(driver.BLEScanResult)
	if sc != nil && !sc.stopped && sc.transport == uint8(res.Transport) {
		onResult = sc.onResult
	}
	r.ble.mu.Unlock()
	if onResult != nil {
		mdata := make([]driver.BLEManufacturerData, len(res.ManufacturerData))
		for i, m := range res.ManufacturerData {
			mdata[i] = driver.BLEManufacturerData{CompanyID: m.CompanyID, Data: bytes.Clone(m.Data)}
		}
		onResult(driver.BLEScanResult{
			Transport:        uint8(res.Transport),
			DeviceID:         res.DeviceID,
			Name:             res.Name,
			RSSI:             res.RSSI,
			ServiceUUIDs:     parseBLEUUIDs(res.ServiceUUIDs),
			ManufacturerData: mdata,
			Connectable:      res.Connectable,
			ConnectableKnown: res.ConnectableKnown,
		})
	}
	a.Settle()
}

// EmitBLENotification delivers data to any active subscription on charUUID
// (16-bit, 32-bit, or 128-bit hexadecimal UUID string) for device and settles
// posted callbacks.
func (a *App) EmitBLENotification(device string, charUUID string, data []byte) {
	a.t.Helper()
	wantUUID, err := driver.ParseBLEUUID(charUUID)
	if err != nil {
		a.t.Fatalf("nsgotest: EmitBLENotification: %v", err)
	}
	r := a.bleRoot()
	var targets []func([]byte)
	r.ble.mu.Lock()
	for _, conn := range r.ble.conns {
		if conn.closed || conn.deviceID != device {
			continue
		}
		for handle, ch := range conn.chars {
			if ch.uuid != wantUUID {
				continue
			}
			for _, sub := range conn.subs[handle] {
				if sub.onValue != nil {
					targets = append(targets, sub.onValue)
				}
			}
		}
	}
	r.ble.mu.Unlock()
	for _, fn := range targets {
		fn(bytes.Clone(data))
	}
	a.Settle()
}

// DisconnectBLE simulates an unexpected disconnect for open connections to
// device and settles posted callbacks. Passing nil defaults to ble.ErrDisconnected.
func (a *App) DisconnectBLE(device string, err error) {
	a.t.Helper()
	if err == nil {
		err = driver.BLEErrDisconnected
	}
	r := a.bleRoot()
	var dropped []*fakeBLEConn
	r.ble.mu.Lock()
	for id, conn := range r.ble.conns {
		if conn.closed || conn.deviceID != device {
			continue
		}
		conn.closed = true
		dropped = append(dropped, conn)
		delete(r.ble.conns, id)
	}
	r.ble.mu.Unlock()
	for _, conn := range dropped {
		if conn.onState != nil {
			conn.onState(driver.BLEConnectionDisconnected, err)
		}
	}
	a.Settle()
}

// BLEWrites returns a snapshot of all characteristic writes performed by the
// app in this test's Bluetooth model.
func (a *App) BLEWrites() []BLEWrite {
	r := a.bleRoot()
	r.ble.mu.Lock()
	defer r.ble.mu.Unlock()
	out := make([]BLEWrite, len(r.ble.writes))
	for i, w := range r.ble.writes {
		w.Data = bytes.Clone(w.Data)
		out[i] = w
	}
	return out
}

// BLEScanning reports whether a ble.StartScan session is currently active on
// this app.
func (a *App) BLEScanning() bool {
	r := a.bleRoot()
	r.ble.mu.Lock()
	defer r.ble.mu.Unlock()
	return r.ble.scan != nil && !r.ble.scan.stopped
}

// BLEConnected reports whether this app currently holds an open connection to
// device.
func (a *App) BLEConnected(device string) bool {
	r := a.bleRoot()
	r.ble.mu.Lock()
	defer r.ble.mu.Unlock()
	for _, conn := range r.ble.conns {
		if !conn.closed && conn.deviceID == device {
			return true
		}
	}
	return false
}
