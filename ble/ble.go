// Package ble provides Bluetooth Low Energy (BLE) central and peripheral
// operations and Classic Bluetooth discovery through BlueZ on Linux.
//
// Apps check and ask for Bluetooth permission with core.Scope.PermissionStatus
// and core.Scope.RequestPermission of core.PermissionBluetooth. Operations are
// asynchronous: every callback runs on the engine's goroutine, and the bytes
// an operation takes or returns are copied so callers may reuse their buffers.
//
// Handles (Scan, Connection, Service, Characteristic, Subscription,
// Advertising and Server) belong to the scope that created them. Disposing
// that scope stops or closes them, cancels pending operations and removes
// subscriptions; no callback runs after the scope is disposed. Public methods
// are called on the engine's goroutine; other goroutines reach them through
// core.Scope.Post.
//
// On Linux the backend uses tinygo.org/x/bluetooth for BLE central
// operations and BlueZ over D-Bus for adapter state and power, Classic
// discovery, connection bearer selection, pairing and trust of Classic
// devices, connectable advertisements and the GATT server. On Windows it uses
// tinygo.org/x/bluetooth and WinRT for BLE central and peripheral operations
// and adapter power, and Win32/Winsock for Classic discovery and RFCOMM
// connections. Other targets report ErrUnsupported.
//
// Experimental: this package's API may change without a deprecation window
// while cross-platform BLE support settles.
package ble

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	// ErrUnsupported says this target or adapter does not support the operation.
	ErrUnsupported = errors.New("ble: not supported on this platform")
	// ErrDenied says the system denied Bluetooth permission or D-Bus access.
	ErrDenied = errors.New("ble: Bluetooth permission denied")
	// ErrPoweredOff says the adapter is powered off.
	ErrPoweredOff = errors.New("ble: Bluetooth is off")
	// ErrBusy says an operation is already in progress, such as a scan.
	ErrBusy = errors.New("ble: resource busy")
	// ErrUnknownDevice says the device ID is invalid or the device is unknown.
	ErrUnknownDevice = errors.New("ble: unknown device")
	// ErrClosed says the handle or its owner was closed or disposed.
	ErrClosed = errors.New("ble: closed")
	// ErrDisconnected says the connection to the device ended.
	ErrDisconnected = errors.New("ble: disconnected")
	// ErrInvalidOptions says the options are invalid.
	ErrInvalidOptions = errors.New("ble: invalid options")
	// ErrNotFound says the requested service or characteristic was not found.
	ErrNotFound = errors.New("ble: service or characteristic not found")
	// ErrNotAllowed says the characteristic's properties do not allow the operation.
	ErrNotAllowed = errors.New("ble: attribute does not allow this operation")
	// ErrPayloadTooLarge says a write exceeds the connection's write limit.
	ErrPayloadTooLarge = errors.New("ble: payload exceeds write limit")
	// ErrTimeout says an operation did not finish in time.
	ErrTimeout = errors.New("ble: timeout")
)

// UUID is a 128-bit Bluetooth UUID.
type UUID [16]byte

var baseUUID = [16]byte{
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00,
	0x80, 0x00, 0x00, 0x80, 0x5f, 0x9b, 0x34, 0xfb,
}

// ParseUUID parses a 16-bit, 32-bit or 128-bit UUID in hexadecimal. Short
// forms are expanded with the Bluetooth Base UUID.
func ParseUUID(s string) (UUID, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	clean := strings.ReplaceAll(s, "-", "")
	var b [16]byte
	switch len(clean) {
	case 4:
		b = baseUUID
		v, err := parseNibblePair(clean[0:2])
		if err != nil {
			return UUID{}, fmt.Errorf("%w: invalid UUID %q", ErrInvalidOptions, s)
		}
		b[2] = v
		v, err = parseNibblePair(clean[2:4])
		if err != nil {
			return UUID{}, fmt.Errorf("%w: invalid UUID %q", ErrInvalidOptions, s)
		}
		b[3] = v
	case 8:
		b = baseUUID
		for i := range 4 {
			v, err := parseNibblePair(clean[i*2 : i*2+2])
			if err != nil {
				return UUID{}, fmt.Errorf("%w: invalid UUID %q", ErrInvalidOptions, s)
			}
			b[i] = v
		}
	case 32:
		for i := range 16 {
			v, err := parseNibblePair(clean[i*2 : i*2+2])
			if err != nil {
				return UUID{}, fmt.Errorf("%w: invalid UUID %q", ErrInvalidOptions, s)
			}
			b[i] = v
		}
	default:
		return UUID{}, fmt.Errorf("%w: invalid UUID %q", ErrInvalidOptions, s)
	}
	return UUID(b), nil
}

func parseNibblePair(s string) (byte, error) {
	if len(s) != 2 {
		return 0, ErrInvalidOptions
	}
	hi, ok1 := fromHex(s[0])
	lo, ok2 := fromHex(s[1])
	if !ok1 || !ok2 {
		return 0, ErrInvalidOptions
	}
	return hi<<4 | lo, nil
}

func fromHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// MustParseUUID parses s and panics if it is invalid.
func MustParseUUID(s string) UUID {
	u, err := ParseUUID(s)
	if err != nil {
		panic(err)
	}
	return u
}

// String returns the canonical lowercase 128-bit UUID.
func (u UUID) String() string {
	const hex = "0123456789abcdef"
	buf := make([]byte, 0, 36)
	for i, b := range u {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			buf = append(buf, '-')
		}
		buf = append(buf, hex[b>>4], hex[b&0x0f])
	}
	return string(buf)
}

// DeviceID is an opaque, stable identifier for a device. Apps must not parse it
// or treat it as a MAC address.
type DeviceID string

// Transport selects the radio transport for scanning. The zero value is BLE.
type Transport uint8

const (
	// TransportLE scans Bluetooth Low Energy advertisements.
	TransportLE Transport = iota
	// TransportClassic scans BR/EDR (Classic Bluetooth) devices.
	TransportClassic
)

// ManufacturerData is manufacturer-specific advertisement data.
type ManufacturerData struct {
	CompanyID uint16
	Data      []byte
}

// ManufacturerFilter matches manufacturer data. Data is the requested prefix
// or masked pattern; when Mask is non-empty it has the same length as Data.
type ManufacturerFilter struct {
	CompanyID uint16
	Data      []byte
	Mask      []byte
}

// AdapterState is the adapter's state.
type AdapterState uint8

const (
	AdapterUnknown AdapterState = iota
	AdapterUnsupported
	AdapterUnauthorized
	AdapterPoweredOff
	AdapterPoweredOn
)

// ScanOptions filters scan results. Services requires at least one advertised
// service UUID to match; ManufacturerData requires at least one filter to
// match; Kinds requires at least one device kind to match; Name optionally
// filters by advertised name.
type ScanOptions struct {
	// Transport selects BLE (the default) or Classic Bluetooth discovery.
	Transport        Transport
	Services         []UUID
	ManufacturerData []ManufacturerFilter
	Kinds            []DeviceKind
	Name             func(string) bool
}

// ScanResult is an advertisement from a device.
type ScanResult struct {
	Transport        Transport
	DeviceID         DeviceID
	Name             string
	RSSI             int
	ServiceUUIDs     []UUID
	ManufacturerData []ManufacturerData
	Kind             DeviceKind
	KindIcon         *core.SVG
	Connectable      bool
	ConnectableKnown bool
}

// Device describes a device the system knows, either connected or remembered
// from an earlier pairing or saved connection. ServiceUUIDs,
// ManufacturerData and KindIcon hold advertised metadata when the platform
// exposes it; UIs may show KindIcon or ignore it.
type Device struct {
	DeviceID         DeviceID
	Name             string
	Transport        Transport
	Connected        bool
	Paired           bool
	Bonded           bool
	Trusted          bool
	RSSI             int
	ServiceUUIDs     []UUID
	ManufacturerData []ManufacturerData
	Kind             DeviceKind
	KindIcon         *core.SVG
}

// Properties are a characteristic's GATT properties.
type Properties uint32

const (
	PropertyBroadcast Properties = 1 << iota
	PropertyRead
	PropertyWriteWithoutResponse
	PropertyWrite
	PropertyNotify
	PropertyIndicate
	PropertyAuthenticatedSignedWrites
	PropertyExtendedProperties
)

// WriteType selects a write with or without a response.
type WriteType uint8

const (
	WriteWithResponse WriteType = iota
	WriteWithoutResponse
)

// WriteOptions configures a Write.
type WriteOptions struct {
	Type WriteType
}

// ConnectionState is the state of a GATT connection.
type ConnectionState uint8

const (
	ConnectionConnecting ConnectionState = iota
	ConnectionConnected
	ConnectionDisconnected
)

// ConnectionOptions are a connection's transport, timeout and state callback.
type ConnectionOptions struct {
	// Transport selects BLE (the default) or Classic Bluetooth. Use the
	// Transport of the ScanResult that found the device.
	Transport Transport
	// Timeout bounds the connection attempt; zero uses 20 seconds.
	Timeout time.Duration
	OnState func(ConnectionState, error)
}

// AdvertiseOptions configures StartAdvertising.
type AdvertiseOptions struct {
	Name             string
	ServiceUUIDs     []UUID
	ManufacturerData []ManufacturerData
	Connectable      bool
	Timeout          time.Duration
}

// CharacteristicSpec defines a local GATT characteristic.
type CharacteristicSpec struct {
	UUID       UUID
	Properties Properties
	OnRead     func(offset, mtu int) ([]byte, error)
	OnWrite    func(data []byte, offset int, response bool) error
}

// LocalService groups local characteristics for a Server.
type LocalService struct {
	UUID            UUID
	Primary         bool
	Characteristics []*LocalCharacteristic
}

// ServerOptions defines the local GATT server.
type ServerOptions struct {
	Services []LocalService
}

// Supported reports whether this platform has a BLE backend.
func Supported(cx *core.Scope) bool {
	rt := runtimeFor(cx)
	if rt == nil {
		return false
	}
	return rt.backend.supported()
}

// SetPowered turns the adapter on or off. It validates cx, access and platform
// support synchronously, asks for Bluetooth permission if needed, and reports
// the platform result to done on the engine goroutine.
func SetPowered(cx *core.Scope, on bool, done func(error)) error {
	if cx == nil || cx.Disposed() {
		return ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return ErrClosed
	}
	if !rt.backend.supported() {
		return ErrUnsupported
	}
	requestBluetooth(cx, func() {
		if rt.closed {
			return
		}
		go func() {
			err := rt.backend.setPowered(on)
			rt.post(func() {
				if done != nil {
					done(err)
				}
			})
		}()
	}, func(err error) {
		rt.post(func() {
			if done != nil {
				done(err)
			}
		})
	})
	return nil
}

// State reports the adapter state as a tracked reactive read.
func State(cx *core.Scope) AdapterState {
	rt := runtimeFor(cx)
	if rt == nil {
		return AdapterUnsupported
	}
	return rt.state.Get()
}

// OnStateChange calls fn on the engine goroutine whenever the adapter state changes.
func OnStateChange(cx *core.Scope, fn func(AdapterState)) {
	if cx == nil || fn == nil || cx.Disposed() {
		return
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return
	}
	first := true
	var last AdapterState
	cx.Effect(func() {
		s := rt.state.Get()
		if first {
			first = false
			last = s
			return
		}
		if s == last {
			return
		}
		last = s
		fn(s)
	})
}

// Devices lists the devices the system knows: connected devices and devices
// remembered from earlier connections, with connected devices first. done runs
// on the engine goroutine.
func Devices(cx *core.Scope, done func([]Device, error)) error {
	if cx == nil || cx.Disposed() {
		return ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return ErrClosed
	}
	if !rt.backend.supported() {
		return ErrUnsupported
	}
	requestBluetooth(cx, func() {
		if rt.closed {
			return
		}
		go func() {
			list, err := rt.backend.listDevices()
			rt.post(func() {
				if done != nil {
					done(list, err)
				}
			})
		}()
	}, func(err error) {
		rt.post(func() {
			if done != nil {
				done(nil, err)
			}
		})
	})
	return nil
}

// OnDevicesChange calls fn on the engine goroutine whenever the connected or
// remembered device list changes. It starts watching the platform's device
// list and delivers the current list when non-empty.
func OnDevicesChange(cx *core.Scope, fn func([]Device)) {
	if cx == nil || fn == nil || cx.Disposed() {
		return
	}
	rt := runtimeFor(cx)
	if rt == nil || !rt.backend.supported() {
		return
	}
	rt.startDevicesWatch()
	first := true
	var last []Device
	cx.Effect(func() {
		list := rt.devices.Get()
		if first {
			first = false
			last = list
			if len(list) > 0 {
				fn(list)
			}
			return
		}
		if !deviceListsEqual(list, last) {
			last = list
			fn(list)
		}
	})
}

func (rt *runtimeState) startDevicesWatch() {
	if rt.closed || rt.devicesStop != nil {
		return
	}
	rt.devicesStop = rt.backend.watchDevices(func() {
		rt.root.Post(func() {
			if !rt.closed {
				rt.refreshDevices()
			}
		})
	})
	rt.refreshDevices()
}

func (rt *runtimeState) refreshDevices() {
	rt.devicesSeq++
	seq := rt.devicesSeq
	go func() {
		list, err := rt.backend.listDevices()
		if err != nil {
			return
		}
		rt.post(func() {
			if seq == rt.devicesSeq {
				rt.devices.Set(list)
			}
		})
	}()
}

func validateScanOptions(opts ScanOptions) error {
	if opts.Transport != TransportLE && opts.Transport != TransportClassic {
		return fmt.Errorf("%w: invalid transport", ErrInvalidOptions)
	}
	return validateScanFilters(opts)
}

func validateScanFilters(opts ScanOptions) error {
	for _, f := range opts.ManufacturerData {
		if len(f.Mask) != 0 && len(f.Mask) != len(f.Data) {
			return fmt.Errorf("%w: Mask and Data must have the same length", ErrInvalidOptions)
		}
	}
	return nil
}

func matchesScan(opts ScanOptions, res ScanResult) bool {
	return matchesDeviceFilter(opts, res.Name, res.Kind, res.ServiceUUIDs, res.ManufacturerData)
}

func matchesDeviceFilter(filter ScanOptions, name string, kind DeviceKind, serviceUUIDs []UUID, manufacturerData []ManufacturerData) bool {
	if len(filter.Kinds) > 0 && !slices.Contains(filter.Kinds, kind) {
		return false
	}
	if len(filter.Services) > 0 && !slices.ContainsFunc(filter.Services, func(want UUID) bool {
		return slices.Contains(serviceUUIDs, want)
	}) {
		return false
	}
	if len(filter.ManufacturerData) > 0 && !slices.ContainsFunc(filter.ManufacturerData, func(f ManufacturerFilter) bool {
		return manufacturerDataMatches(manufacturerData, f)
	}) {
		return false
	}
	return filter.Name == nil || filter.Name(name)
}

func manufacturerDataMatches(manufacturerData []ManufacturerData, filter ManufacturerFilter) bool {
	for _, manufacturer := range manufacturerData {
		if manufacturer.CompanyID != filter.CompanyID || len(manufacturer.Data) < len(filter.Data) {
			continue
		}
		if bytesMatch(manufacturer.Data, filter.Data, filter.Mask) {
			return true
		}
	}
	return false
}

func bytesMatch(data, want, mask []byte) bool {
	for i := range want {
		m := byte(0xff)
		if len(mask) != 0 {
			m = mask[i]
		}
		if data[i]&m != want[i]&m {
			return false
		}
	}
	return true
}

func deviceListsEqual(a, b []Device) bool {
	return slices.EqualFunc(a, b, devicesEqual)
}

func devicesEqual(a, b Device) bool {
	if a.DeviceID != b.DeviceID || a.Name != b.Name || a.Transport != b.Transport ||
		a.Connected != b.Connected || a.Paired != b.Paired || a.Bonded != b.Bonded ||
		a.Trusted != b.Trusted || a.RSSI != b.RSSI || a.Kind != b.Kind ||
		a.KindIcon != b.KindIcon ||
		!slices.Equal(a.ServiceUUIDs, b.ServiceUUIDs) ||
		len(a.ManufacturerData) != len(b.ManufacturerData) {
		return false
	}
	for i := range a.ManufacturerData {
		if a.ManufacturerData[i].CompanyID != b.ManufacturerData[i].CompanyID ||
			!bytes.Equal(a.ManufacturerData[i].Data, b.ManufacturerData[i].Data) {
			return false
		}
	}
	return true
}

func cloneScanResult(r ScanResult) ScanResult {
	out := r
	out.ServiceUUIDs = slices.Clone(r.ServiceUUIDs)
	out.ManufacturerData = make([]ManufacturerData, len(r.ManufacturerData))
	for i, m := range r.ManufacturerData {
		out.ManufacturerData[i] = ManufacturerData{CompanyID: m.CompanyID, Data: bytes.Clone(m.Data)}
	}
	return out
}

// StartScan starts a scan for opts.Transport, replacing any active scan.
func StartScan(cx *core.Scope, opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (*Scan, error) {
	return startScan(cx, opts, onResult, onEnded, false)
}

// StartScanAll starts BLE and Classic scans together, replacing any active
// scan. ScanOptions.Transport is ignored; each ScanResult carries the
// Transport that found it.
func StartScanAll(cx *core.Scope, opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (*Scan, error) {
	return startScan(cx, opts, onResult, onEnded, true)
}

func startScan(cx *core.Scope, opts ScanOptions, onResult func(ScanResult), onEnded func(error), all bool) (*Scan, error) {
	var err error
	if all {
		err = validateScanFilters(opts)
	} else {
		err = validateScanOptions(opts)
	}
	if err != nil {
		return nil, err
	}
	if cx == nil || cx.Disposed() {
		return nil, ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return nil, err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return nil, ErrClosed
	}
	if !rt.backend.supported() {
		return nil, ErrUnsupported
	}
	if len(rt.scans) > 0 {
		old := make([]*Scan, 0, len(rt.scans))
		for _, s := range rt.scans {
			old = append(old, s)
		}
		for _, s := range old {
			s.stopInternal(nil, false)
		}
	}
	s := &Scan{
		rt:       rt,
		cx:       cx,
		ctx:      scopeContext(cx),
		id:       rt.takeID(),
		opts:     opts,
		onResult: onResult,
		onEnded:  onEnded,
	}
	rt.scans[s.id] = s
	s.cleanup = attachCleanup(cx, s.stopSilent)
	requestBluetooth(cx, func() {
		if s.stopped || rt.closed {
			return
		}
		onRes := func(res ScanResult) {
			copied := cloneScanResult(res)
			rt.post(func() { s.result(copied) })
		}
		onEnd := func(err error) {
			rt.post(func() { s.finish(err) })
		}
		var stopFn func()
		if all {
			stopFn, err = rt.backend.startScanAll(opts, onRes, onEnd)
		} else {
			stopFn, err = rt.backend.startScan(opts, onRes, onEnd)
		}
		if err != nil {
			s.finish(err)
			return
		}
		s.stopFn = stopFn
	}, func(err error) {
		s.finish(err)
	})
	return s, nil
}

// Scan is a running scan.
type Scan struct {
	rt       *runtimeState
	cx       *core.Scope
	ctx      context.Context
	id       uint64
	opts     ScanOptions
	onResult func(ScanResult)
	onEnded  func(error)
	stopFn   func()
	cleanup  func()
	stopped  bool
	err      error
}

func (s *Scan) result(res ScanResult) {
	if s.stopped || s.cx.Disposed() || !matchesScan(s.opts, res) {
		return
	}
	if s.onResult != nil {
		s.onResult(cloneScanResult(res))
	}
}

// Stop stops the scan and calls onEnded with nil.
func (s *Scan) Stop() {
	if s == nil {
		return
	}
	s.stopInternal(nil, false)
}

func (s *Scan) stopSilent() {
	if s == nil {
		return
	}
	s.stopInternal(ErrClosed, true)
}

func (s *Scan) stopInternal(err error, silent bool) {
	if s == nil || s.stopped {
		return
	}
	s.stopped = true
	s.err = err
	delete(s.rt.scans, s.id)
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
	stopFn := s.stopFn
	s.stopFn = nil
	cb := s.onEnded
	if silent {
		s.onResult = nil
		s.onEnded = nil
	}
	if stopFn != nil {
		stopFn()
	}
	if !silent && cb != nil {
		cb(err)
	}
}

func (s *Scan) finish(err error) {
	if s == nil || s.stopped {
		return
	}
	s.stopped = true
	s.err = err
	delete(s.rt.scans, s.id)
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
	s.stopFn = nil
	cb := s.onEnded
	s.onEnded = nil
	if cb != nil {
		cb(err)
	}
}

// Err reports the error that ended the scan, or nil.
func (s *Scan) Err() error {
	if s == nil {
		return ErrClosed
	}
	return s.err
}

// Connection is an open connection to a peripheral.
type Connection struct {
	rt      *runtimeState
	cx      *core.Scope
	ctx     context.Context
	id      uint64
	device  DeviceID
	native  uint64
	state   *core.Signal[ConnectionState]
	st      ConnectionState
	err     error
	onState func(ConnectionState, error)
	pending []pendingOp
	subs    map[uint64]*Subscription
	stopFn  func() error
	cleanup func()
	closed  bool
}

type pendingOp struct {
	start func()
	fail  func(error)
}

// Connect connects to device and saves it once the connection succeeds. On
// Linux, unpaired Classic devices are paired and successful connections are
// marked trusted so BlueZ keeps them in the system list and reconnects them
// when they power on. It returns immediately with a handle in
// ConnectionConnecting state; results arrive through opts.OnState.
func Connect(cx *core.Scope, device DeviceID, opts ConnectionOptions) (*Connection, error) {
	return connect(cx, device, opts)
}

// Disconnect disconnects device in the operating system, including a
// connection the app does not own. done runs on the engine goroutine.
func Disconnect(cx *core.Scope, device DeviceID, done func(error)) error {
	return deviceAction(cx, device, done, func(rt *runtimeState, device DeviceID) error {
		return rt.backend.disconnectDevice(device)
	})
}

// Forget disconnects device and removes it from the devices the operating
// system remembers. done runs on the engine goroutine.
func Forget(cx *core.Scope, device DeviceID, done func(error)) error {
	return deviceAction(cx, device, done, func(rt *runtimeState, device DeviceID) error {
		return rt.backend.forgetDevice(device)
	})
}

func deviceAction(cx *core.Scope, device DeviceID, done func(error), action func(*runtimeState, DeviceID) error) error {
	if device == "" {
		return ErrUnknownDevice
	}
	if cx == nil || cx.Disposed() {
		return ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return ErrClosed
	}
	if !rt.backend.supported() {
		return ErrUnsupported
	}
	requestBluetooth(cx, func() {
		if rt.closed {
			return
		}
		go func() {
			err := action(rt, device)
			rt.post(func() {
				if err == nil {
					closeDeviceConnections(rt, device)
				}
				if done != nil {
					done(err)
				}
			})
		}()
	}, func(err error) {
		rt.post(func() {
			if done != nil {
				done(err)
			}
		})
	})
	return nil
}

func closeDeviceConnections(rt *runtimeState, device DeviceID) {
	if rt == nil || rt.closed {
		return
	}
	for _, c := range rt.conns {
		if c.device == device && !c.closed {
			c.closeInternal(ErrDisconnected, false)
		}
	}
}

func connect(cx *core.Scope, device DeviceID, opts ConnectionOptions) (*Connection, error) {
	if device == "" {
		return nil, fmt.Errorf("%w: empty device ID", ErrInvalidOptions)
	}
	if opts.Transport != TransportLE && opts.Transport != TransportClassic {
		return nil, fmt.Errorf("%w: invalid transport", ErrInvalidOptions)
	}
	if opts.Timeout < 0 {
		return nil, fmt.Errorf("%w: negative timeout", ErrInvalidOptions)
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	if cx == nil || cx.Disposed() {
		return nil, ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return nil, err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return nil, ErrClosed
	}
	if !rt.backend.supported() {
		return nil, ErrUnsupported
	}
	c := &Connection{
		rt:      rt,
		cx:      cx,
		ctx:     scopeContext(cx),
		id:      rt.takeID(),
		device:  device,
		st:      ConnectionConnecting,
		onState: opts.OnState,
		subs:    map[uint64]*Subscription{},
	}
	c.state = core.NewSignal(rt.root, ConnectionConnecting)
	rt.conns[c.id] = c
	c.cleanup = attachCleanup(cx, func() { c.closeInternal(ErrClosed, true) })
	requestBluetooth(cx, func() {
		if c.closed || rt.closed {
			return
		}
		native, stop, err := rt.backend.connect(device, opts.Transport, timeout, func(st ConnectionState, err error) {
			rt.post(func() { c.backendState(st, err) })
		})
		if err != nil {
			rt.post(func() { c.disconnected(err) })
			return
		}
		c.native = native
		c.stopFn = stop
	}, func(err error) {
		rt.post(func() { c.disconnected(err) })
	})
	return c, nil
}

// State reports the connection state as a tracked reactive read.
func (c *Connection) State() ConnectionState {
	if c == nil || c.state == nil {
		return ConnectionDisconnected
	}
	return c.state.Get()
}

// Err reports the connection's terminal error, or nil.
func (c *Connection) Err() error {
	if c == nil {
		return ErrClosed
	}
	return c.err
}

// MaxWriteLength returns the maximum number of bytes one Write may carry.
func (c *Connection) MaxWriteLength() int {
	if c == nil || c.closed || c.rt == nil || c.native == 0 {
		return 0
	}
	return c.rt.backend.maxWriteLength(c.native)
}

func (c *Connection) backendState(st ConnectionState, err error) {
	if c.closed {
		return
	}
	switch st {
	case ConnectionConnected:
		c.st = ConnectionConnected
		c.err = nil
		if c.state != nil {
			c.state.Set(ConnectionConnected)
		}
		if c.onState != nil {
			c.onState(ConnectionConnected, nil)
		}
		pending := c.pending
		c.pending = nil
		for _, op := range pending {
			if c.closed {
				if op.fail != nil {
					op.fail(ErrClosed)
				}
				continue
			}
			if op.start != nil {
				op.start()
			}
		}
	case ConnectionDisconnected:
		c.disconnected(err)
	case ConnectionConnecting:
		c.st = ConnectionConnecting
		if c.state != nil {
			c.state.Set(ConnectionConnecting)
		}
	}
}

func (c *Connection) disconnected(err error) {
	if c.closed {
		return
	}
	if err == nil {
		err = ErrDisconnected
	}
	c.closed = true
	c.st = ConnectionDisconnected
	c.err = err
	delete(c.rt.conns, c.id)
	if c.cleanup != nil {
		c.cleanup()
		c.cleanup = nil
	}
	c.stopFn = nil
	if c.state != nil {
		c.state.Set(ConnectionDisconnected)
	}
	pending := c.pending
	c.pending = nil
	for _, op := range pending {
		if op.fail != nil {
			op.fail(err)
		}
	}
	for id, sub := range c.subs {
		delete(c.subs, id)
		sub.endInternal(err, false)
	}
	if c.onState != nil {
		c.onState(ConnectionDisconnected, err)
	}
}

// Close disconnects and invalidates the connection. Pending and subscribed
// callbacks end with ErrClosed.
func (c *Connection) Close() {
	if c == nil {
		return
	}
	c.closeInternal(ErrClosed, false)
}

// Cancel cancels a connection attempt that is still connecting. It does
// nothing once the connection is connected or closed.
func (c *Connection) Cancel() {
	if c == nil || c.closed || c.st != ConnectionConnecting {
		return
	}
	c.closeInternal(ErrClosed, false)
}

func (c *Connection) closeInternal(err error, silent bool) {
	if c == nil || c.closed {
		return
	}
	c.closed = true
	c.st = ConnectionDisconnected
	c.err = err
	delete(c.rt.conns, c.id)
	if c.cleanup != nil {
		c.cleanup()
		c.cleanup = nil
	}
	stop := c.stopFn
	c.stopFn = nil
	if stop != nil {
		_ = stop()
	}
	if c.state != nil {
		c.state.Set(ConnectionDisconnected)
	}
	pending := c.pending
	c.pending = nil
	if !silent {
		for _, op := range pending {
			if op.fail != nil {
				op.fail(err)
			}
		}
	}
	for id, sub := range c.subs {
		delete(c.subs, id)
		sub.endInternal(err, silent)
	}
	if !silent && c.onState != nil {
		c.onState(ConnectionDisconnected, nil)
	}
	if silent {
		c.onState = nil
	}
}

func (c *Connection) ready(start func(), fail func(error)) error {
	if c == nil || c.rt == nil || c.rt.closed || c.cx == nil || c.cx.Disposed() {
		return ErrClosed
	}
	if c.closed {
		if c.err != nil {
			return c.err
		}
		return ErrClosed
	}
	switch c.st {
	case ConnectionConnected:
		start()
		return nil
	case ConnectionConnecting:
		c.pending = append(c.pending, pendingOp{start: start, fail: fail})
		return nil
	default:
		return ErrDisconnected
	}
}

// DiscoverServices discovers the connection's GATT services.
func (c *Connection) DiscoverServices(done func([]Service, error)) error {
	if c == nil || c.rt == nil {
		return ErrClosed
	}
	return c.ready(func() {
		c.rt.backend.discoverServices(c.native, func(list []serviceInfo, err error) {
			c.rt.post(func() {
				if c.closed {
					if done != nil {
						done(nil, closedErr(c.err))
					}
					return
				}
				if err != nil {
					if done != nil {
						done(nil, err)
					}
					return
				}
				out := make([]Service, len(list))
				for i, info := range list {
					out[i] = Service{UUID: info.UUID, Primary: info.Primary, conn: c, handle: info.handle}
				}
				if done != nil {
					done(out, nil)
				}
			})
		})
	}, func(err error) {
		if done != nil {
			done(nil, err)
		}
	})
}

func closedErr(err error) error {
	if err != nil && errors.Is(err, ErrDisconnected) {
		return err
	}
	return ErrClosed
}

// Service is a GATT service on a connection.
type Service struct {
	UUID    UUID
	Primary bool
	conn    *Connection
	handle  uint64
}

// Characteristic is a GATT characteristic on a connection.
type Characteristic struct {
	UUID        UUID
	ServiceUUID UUID
	Properties  Properties
	conn        *Connection
	handle      uint64
}

// Subscription receives notifications from a characteristic.
type Subscription struct {
	rt      *runtimeState
	conn    *Connection
	id      uint64
	handle  uint64
	onValue func([]byte)
	onEnded func(error)
	stopFn  func() error
	closed  bool
}

// DiscoverCharacteristics discovers the service's GATT characteristics.
func (s Service) DiscoverCharacteristics(done func([]Characteristic, error)) error {
	c := s.conn
	if c == nil || s.handle == 0 {
		return ErrNotFound
	}
	if err := c.rt.backend.discoverCharacteristics(c.native, s.handle, func(list []characteristicInfo, err error) {
		c.rt.post(func() {
			if c.closed {
				if done != nil {
					done(nil, closedErr(c.err))
				}
				return
			}
			if err != nil {
				if done != nil {
					done(nil, err)
				}
				return
			}
			out := make([]Characteristic, len(list))
			for i, info := range list {
				out[i] = Characteristic{
					UUID:        info.UUID,
					ServiceUUID: info.ServiceUUID,
					Properties:  info.Properties,
					conn:        c,
					handle:      info.handle,
				}
			}
			if done != nil {
				done(out, nil)
			}
		})
	}); err != nil {
		return err
	}
	return nil
}

// Read reads the characteristic's value.
func (ch Characteristic) Read(done func([]byte, error)) error {
	if ch.conn == nil || ch.handle == 0 {
		return ErrNotFound
	}
	if ch.Properties&PropertyRead == 0 {
		return ErrNotAllowed
	}
	c := ch.conn
	return c.ready(func() {
		c.rt.backend.read(c.native, ch.handle, func(data []byte, err error) {
			copied := bytes.Clone(data)
			c.rt.post(func() {
				if done == nil {
					return
				}
				if c.closed {
					done(nil, closedErr(c.err))
					return
				}
				if err != nil {
					done(nil, err)
					return
				}
				done(copied, nil)
			})
		})
	}, func(err error) {
		if done != nil {
			done(nil, err)
		}
	})
}

// Write writes data to the characteristic. It copies data immediately and
// returns ErrPayloadTooLarge if data exceeds Connection.MaxWriteLength.
func (ch Characteristic) Write(data []byte, opts WriteOptions, done func(error)) error {
	if ch.conn == nil || ch.handle == 0 {
		return ErrNotFound
	}
	if opts.Type > WriteWithoutResponse {
		return fmt.Errorf("%w: invalid write type", ErrInvalidOptions)
	}
	if opts.Type == WriteWithoutResponse {
		if ch.Properties&PropertyWriteWithoutResponse == 0 {
			return ErrNotAllowed
		}
	} else if ch.Properties&PropertyWrite == 0 {
		return ErrNotAllowed
	}
	c := ch.conn
	if max := c.MaxWriteLength(); max > 0 && len(data) > max {
		return ErrPayloadTooLarge
	}
	copied := bytes.Clone(data)
	withoutResponse := opts.Type == WriteWithoutResponse
	return c.ready(func() {
		c.rt.backend.write(c.native, ch.handle, copied, withoutResponse, func(err error) {
			c.rt.post(func() {
				if done == nil {
					return
				}
				if err == nil && c.closed {
					err = closedErr(c.err)
				}
				done(err)
			})
		})
	}, func(err error) {
		if done != nil {
			done(err)
		}
	})
}

// Subscribe enables notifications on the characteristic.
func (ch Characteristic) Subscribe(onValue func([]byte), onEnded func(error)) (*Subscription, error) {
	if ch.conn == nil || ch.handle == 0 {
		return nil, ErrNotFound
	}
	if ch.Properties&(PropertyNotify|PropertyIndicate) == 0 {
		return nil, ErrNotAllowed
	}
	c := ch.conn
	if c.rt == nil || c.rt.closed || c.cx.Disposed() {
		return nil, ErrClosed
	}
	if c.closed {
		return nil, closedErr(c.err)
	}
	if c.st != ConnectionConnected {
		return nil, ErrDisconnected
	}
	sub := &Subscription{
		rt:      c.rt,
		conn:    c,
		id:      c.rt.takeID(),
		handle:  ch.handle,
		onValue: onValue,
		onEnded: onEnded,
	}
	c.subs[sub.id] = sub
	var stop func() error
	var err error
	// Subscribing is asynchronous on some platforms; the Linux backend starts
	// it in a goroutine and reports enabling failures through onEnded.
	stop, err = c.rt.backend.subscribe(c.native, ch.handle, func(data []byte) {
		copied := bytes.Clone(data)
		c.rt.post(func() {
			if sub.closed || c.closed {
				return
			}
			if sub.onValue != nil {
				sub.onValue(bytes.Clone(copied))
			}
		})
	}, func(err error) {
		c.rt.post(func() {
			if sub.closed || c.closed {
				return
			}
			sub.endInternal(err, false)
		})
	})
	if err != nil {
		delete(c.subs, sub.id)
		return nil, err
	}
	sub.stopFn = stop
	return sub, nil
}

// Close stops notifications. It is idempotent.
func (s *Subscription) Close() {
	if s == nil {
		return
	}
	s.endInternal(ErrClosed, true)
}

func (s *Subscription) endInternal(err error, silent bool) {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.conn != nil {
		delete(s.conn.subs, s.id)
	}
	stop := s.stopFn
	s.stopFn = nil
	if stop != nil {
		_ = stop()
	}
	cb := s.onEnded
	s.onValue = nil
	if silent {
		s.onEnded = nil
		return
	}
	s.onEnded = nil
	if cb != nil {
		cb(err)
	}
}

// Advertising is a running BLE advertisement.
type Advertising struct {
	rt      *runtimeState
	cx      *core.Scope
	ctx     context.Context
	id      uint64
	onEnded func(error)
	stopFn  func() error
	cleanup func()
	stopped bool
	err     error
}

// StartAdvertising starts a BLE advertisement.
func StartAdvertising(cx *core.Scope, opts AdvertiseOptions, onEnded func(error)) (*Advertising, error) {
	if opts.Timeout < 0 {
		return nil, fmt.Errorf("%w: negative timeout", ErrInvalidOptions)
	}
	if cx == nil || cx.Disposed() {
		return nil, ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return nil, err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return nil, ErrClosed
	}
	if !rt.backend.supported() {
		return nil, ErrUnsupported
	}
	a := &Advertising{
		rt:      rt,
		cx:      cx,
		ctx:     scopeContext(cx),
		id:      rt.takeID(),
		onEnded: onEnded,
	}
	rt.ads[a.id] = a
	a.cleanup = attachCleanup(cx, func() { a.stopInternal(ErrClosed, true) })
	requestBluetooth(cx, func() {
		if a.stopped || rt.closed {
			return
		}
		stopFn, err := rt.backend.startAdvertising(opts, func(err error) {
			rt.post(func() {
				if a.stopped {
					return
				}
				a.stopped = true
				a.err = err
				delete(rt.ads, a.id)
				if a.cleanup != nil {
					a.cleanup()
					a.cleanup = nil
				}
				a.stopFn = nil
				cb := a.onEnded
				a.onEnded = nil
				if cb != nil {
					cb(err)
				}
			})
		})
		if err != nil {
			a.stopInternal(err, false)
			return
		}
		a.stopFn = stopFn
	}, func(err error) {
		a.stopInternal(err, false)
	})
	return a, nil
}

// Stop stops advertising and calls onEnded with nil.
func (a *Advertising) Stop() {
	if a == nil {
		return
	}
	a.stopInternal(nil, false)
}

// Err reports the error that ended advertising, or nil.
func (a *Advertising) Err() error {
	if a == nil {
		return ErrClosed
	}
	return a.err
}

func (a *Advertising) stopInternal(err error, silent bool) {
	if a == nil || a.stopped {
		return
	}
	a.stopped = true
	a.err = err
	delete(a.rt.ads, a.id)
	if a.cleanup != nil {
		a.cleanup()
		a.cleanup = nil
	}
	stop := a.stopFn
	a.stopFn = nil
	if stop != nil {
		_ = stop()
	}
	cb := a.onEnded
	if silent {
		a.onEnded = nil
	}
	if !silent && cb != nil {
		cb(err)
	}
}

// LocalCharacteristic is a local GATT characteristic on a Server.
type LocalCharacteristic struct {
	UUID       UUID
	Properties Properties
	spec       CharacteristicSpec
	handle     uint64
	server     *Server
}

// NewLocalCharacteristic returns a local characteristic for a Server.
func NewLocalCharacteristic(spec CharacteristicSpec) *LocalCharacteristic {
	return &LocalCharacteristic{UUID: spec.UUID, Properties: spec.Properties, spec: spec}
}

// Notify pushes data to subscribed clients. It copies data before returning.
// It is called on the engine's goroutine.
func (c *LocalCharacteristic) Notify(data []byte) error {
	if c == nil || c.server == nil || c.server.closed || c.server.rt == nil || c.server.rt.closed {
		return ErrClosed
	}
	if c.Properties&(PropertyNotify|PropertyIndicate) == 0 {
		return ErrNotAllowed
	}
	if c.handle == 0 {
		return ErrClosed
	}
	return c.server.rt.backend.notify(c.server.native, c.handle, bytes.Clone(data))
}

// Server is a registered local GATT server.
type Server struct {
	rt      *runtimeState
	cx      *core.Scope
	ctx     context.Context
	id      uint64
	native  uint64
	stopFn  func() error
	cleanup func()
	closed  bool
}

func validateServerOptions(opts ServerOptions) error {
	if len(opts.Services) == 0 {
		return fmt.Errorf("%w: no services", ErrInvalidOptions)
	}
	for _, svc := range opts.Services {
		if svc.UUID == (UUID{}) {
			return fmt.Errorf("%w: empty service UUID", ErrInvalidOptions)
		}
		if len(svc.Characteristics) == 0 {
			return fmt.Errorf("%w: service %s has no characteristics", ErrInvalidOptions, svc.UUID)
		}
		for _, ch := range svc.Characteristics {
			if ch == nil {
				return fmt.Errorf("%w: nil characteristic", ErrInvalidOptions)
			}
			if ch.UUID == (UUID{}) {
				return fmt.Errorf("%w: empty characteristic UUID", ErrInvalidOptions)
			}
		}
	}
	return nil
}

// StartServer registers a local GATT server. onReady runs once on the engine
// goroutine with the registration result.
func StartServer(cx *core.Scope, opts ServerOptions, onReady func(error)) (*Server, error) {
	if err := validateServerOptions(opts); err != nil {
		return nil, err
	}
	if cx == nil || cx.Disposed() {
		return nil, ErrClosed
	}
	if err := cx.CheckAccess(core.AccessRequest{Permission: core.AccessBluetooth}); err != nil {
		return nil, err
	}
	rt := runtimeFor(cx)
	if rt == nil {
		return nil, ErrClosed
	}
	if !rt.backend.supported() {
		return nil, ErrUnsupported
	}
	srv := &Server{
		rt:  rt,
		cx:  cx,
		ctx: scopeContext(cx),
		id:  rt.takeID(),
	}
	ctx := srv.ctx
	for _, svc := range opts.Services {
		for _, ch := range svc.Characteristics {
			if ch.server != nil && !ch.server.closed {
				return nil, fmt.Errorf("%w: characteristic %s already belongs to an open server", ErrBusy, ch.UUID)
			}
		}
	}
	services := make([]localServiceInfo, len(opts.Services))
	var handle uint64
	assigned := make([]*LocalCharacteristic, 0)
	for i, svc := range opts.Services {
		services[i].UUID = svc.UUID
		services[i].Primary = svc.Primary
		services[i].Characteristics = make([]localCharacteristicInfo, len(svc.Characteristics))
		for j, ch := range svc.Characteristics {
			handle++
			spec := ch.spec
			ch.handle = handle
			ch.server = nil
			assigned = append(assigned, ch)
			info := localCharacteristicInfo{
				Handle:     handle,
				UUID:       ch.UUID,
				Properties: ch.Properties,
			}
			if spec.OnRead != nil {
				fn := spec.OnRead
				info.OnRead = func(offset, mtu int) ([]byte, error) {
					var out []byte
					var err error
					if !invokeOnEngine(cx, ctx, func() {
						out, err = fn(offset, mtu)
					}) {
						return nil, ErrClosed
					}
					return bytes.Clone(out), err
				}
			}
			if spec.OnWrite != nil {
				fn := spec.OnWrite
				info.OnWrite = func(data []byte, offset int, response bool) error {
					var err error
					if !invokeOnEngine(cx, ctx, func() {
						err = fn(bytes.Clone(data), offset, response)
					}) {
						return ErrClosed
					}
					return err
				}
			}
			services[i].Characteristics[j] = info
		}
	}
	rt.servers[srv.id] = srv
	srv.cleanup = attachCleanup(cx, func() { srv.closeInternal() })
	requestBluetooth(cx, func() {
		if srv.closed || rt.closed {
			return
		}
		native, stopFn, err := rt.backend.startServer(services, func(err error) {
			rt.post(func() {
				if srv.closed {
					return
				}
				if err != nil {
					srv.closeInternal()
					if onReady != nil {
						onReady(err)
					}
					return
				}
				for _, ch := range assigned {
					ch.server = srv
				}
				if onReady != nil {
					onReady(nil)
				}
			})
		})
		if err != nil {
			srv.closeInternal()
			if onReady != nil {
				onReady(err)
			}
			return
		}
		srv.native = native
		srv.stopFn = stopFn
	}, func(err error) {
		srv.closeInternal()
		if onReady != nil {
			onReady(err)
		}
	})
	return srv, nil
}

func invokeOnEngine(cx *core.Scope, ctx context.Context, fn func()) bool {
	if cx == nil || cx.Disposed() || ctx == nil || ctx.Err() != nil {
		return false
	}
	done := make(chan struct{})
	cx.Post(func() {
		defer close(done)
		fn()
	})
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}

// Close unregisters the GATT server and invalidates its characteristics.
func (s *Server) Close() {
	if s == nil {
		return
	}
	s.closeInternal()
}

func (s *Server) closeInternal() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.rt != nil {
		delete(s.rt.servers, s.id)
	}
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
	stop := s.stopFn
	s.stopFn = nil
	if stop != nil {
		_ = stop()
	}
}

func requestBluetooth(cx *core.Scope, ready func(), fail func(error)) {
	if cx == nil || cx.Disposed() {
		return
	}
	cx.RequestPermission(core.PermissionBluetooth, func(st core.PermissionStatus) {
		if cx.Disposed() {
			return
		}
		if st.Allowed() {
			ready()
			return
		}
		if st == core.PermissionUnavailable {
			fail(ErrUnsupported)
			return
		}
		fail(ErrDenied)
	})
}

type localCharacteristicInfo struct {
	Handle     uint64
	UUID       UUID
	Properties Properties
	OnRead     func(offset, mtu int) ([]byte, error)
	OnWrite    func(data []byte, offset int, response bool) error
}

type localServiceInfo struct {
	UUID            UUID
	Primary         bool
	Characteristics []localCharacteristicInfo
}

type serviceInfo struct {
	UUID    UUID
	Primary bool
	handle  uint64
}

type characteristicInfo struct {
	UUID        UUID
	ServiceUUID UUID
	Properties  Properties
	handle      uint64
}

type platformBackend interface {
	supported() bool
	setPowered(on bool) error
	watchState(fn func(AdapterState)) (stop func())
	startScan(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (stop func(), err error)
	startScanAll(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (stop func(), err error)
	listDevices() ([]Device, error)
	watchDevices(fn func()) (stop func())
	connect(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error)
	disconnectDevice(device DeviceID) error
	forgetDevice(device DeviceID) error
	discoverServices(conn uint64, done func([]serviceInfo, error)) error
	discoverCharacteristics(conn, service uint64, done func([]characteristicInfo, error)) error
	read(conn, characteristic uint64, done func([]byte, error)) error
	write(conn, characteristic uint64, data []byte, withoutResponse bool, done func(error)) error
	maxWriteLength(conn uint64) int
	subscribe(conn, characteristic uint64, onValue func([]byte), onEnded func(error)) (stop func() error, err error)
	startAdvertising(opts AdvertiseOptions, onEnded func(error)) (stop func() error, err error)
	startServer(services []localServiceInfo, onReady func(error)) (uint64, func() error, error)
	notify(server, characteristic uint64, data []byte) error
	close()
}

type runtimeState struct {
	root        *core.Scope
	backend     platformBackend
	state       *core.Signal[AdapterState]
	watchStop   func()
	devices     *core.Signal[[]Device]
	devicesStop func()
	devicesSeq  int
	nextID      uint64
	scans       map[uint64]*Scan
	conns       map[uint64]*Connection
	ads         map[uint64]*Advertising
	servers     map[uint64]*Server
	closed      bool
}

var (
	stateKey       = core.NewKey[*runtimeState]("ble.state", nil)
	backendFactory = newPlatformBackend
	backendMu      sync.Mutex
)

func newBackend() platformBackend {
	backendMu.Lock()
	defer backendMu.Unlock()
	return backendFactory()
}

func runtimeFor(cx *core.Scope) *runtimeState {
	if cx == nil || cx.Disposed() {
		return nil
	}
	root, _, _ := core.FrameState(cx)
	if root == nil {
		return nil
	}
	var rt *runtimeState
	root.Run(func() {
		rt = stateKey.Use(root)
		if rt != nil && !rt.closed {
			return
		}
		rt = &runtimeState{
			root:    root,
			backend: newBackend(),
			scans:   map[uint64]*Scan{},
			conns:   map[uint64]*Connection{},
			ads:     map[uint64]*Advertising{},
			servers: map[uint64]*Server{},
		}
		initial := AdapterUnknown
		if !rt.backend.supported() {
			initial = AdapterUnsupported
		}
		rt.state = core.NewSignal(root, initial)
		rt.devices = core.NewSignalFunc(root, []Device(nil), deviceListsEqual)
		root.Cleanup(rt.close)
		if initial != AdapterUnsupported {
			rt.watchStop = rt.backend.watchState(func(s AdapterState) {
				root.Post(func() {
					if !rt.closed {
						rt.handleAdapterState(s)
					}
				})
			})
		}
		stateKey.Provide(root, rt)
	})
	return rt
}

func (rt *runtimeState) handleAdapterState(s AdapterState) {
	switch s {
	case AdapterPoweredOff, AdapterUnsupported, AdapterUnauthorized:
		var err error
		switch s {
		case AdapterPoweredOff:
			err = ErrPoweredOff
		case AdapterUnauthorized:
			err = ErrDenied
		default:
			err = ErrUnsupported
		}
		scans := make([]*Scan, 0, len(rt.scans))
		for _, scan := range rt.scans {
			scans = append(scans, scan)
		}
		for _, scan := range scans {
			scan.stopInternal(err, false)
		}
		conns := make([]*Connection, 0, len(rt.conns))
		for _, conn := range rt.conns {
			conns = append(conns, conn)
		}
		for _, conn := range conns {
			conn.closeInternal(err, false)
		}
		ads := make([]*Advertising, 0, len(rt.ads))
		for _, adv := range rt.ads {
			ads = append(ads, adv)
		}
		for _, adv := range ads {
			adv.stopInternal(err, false)
		}
		servers := make([]*Server, 0, len(rt.servers))
		for _, srv := range rt.servers {
			servers = append(servers, srv)
		}
		for _, srv := range servers {
			srv.closeInternal()
		}
	}
	rt.state.Set(s)
}

func (rt *runtimeState) post(fn func()) {
	if rt == nil || rt.closed || rt.root == nil || rt.root.Disposed() || fn == nil {
		return
	}
	rt.root.Post(func() {
		if !rt.closed {
			fn()
		}
	})
}

func (rt *runtimeState) close() {
	if rt == nil || rt.closed {
		return
	}
	rt.closed = true
	for _, s := range rt.scans {
		s.stopSilent()
	}
	for _, c := range rt.conns {
		c.closeInternal(ErrClosed, true)
	}
	for _, a := range rt.ads {
		a.stopInternal(nil, true)
	}
	for _, s := range rt.servers {
		s.closeInternal()
	}
	if rt.watchStop != nil {
		rt.watchStop()
		rt.watchStop = nil
	}
	if rt.devicesStop != nil {
		rt.devicesStop()
		rt.devicesStop = nil
	}
	if rt.backend != nil {
		rt.backend.close()
	}
}

func (rt *runtimeState) takeID() uint64 {
	rt.nextID++
	return rt.nextID
}

func attachCleanup(cx *core.Scope, fn func()) func() {
	if cx == nil || fn == nil {
		return nil
	}
	// Bind the cleanup to cx itself, not the computation or event handler
	// running when the handle was created: a connection started from a UI row
	// must survive the row being rebuilt or moved.
	var remove func()
	cx.Run(func() {
		if driver.ScopeCleanup != nil {
			remove = driver.ScopeCleanup(cx, fn)
			return
		}
		cx.Cleanup(fn)
	})
	return remove
}

func scopeContext(cx *core.Scope) context.Context {
	var ctx context.Context
	cx.Run(func() { ctx = cx.Context() })
	return ctx
}
