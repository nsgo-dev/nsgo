package driver

import (
	"fmt"
	"strings"
	"sync"
)

// BLE adapter state, transport, connection state, and error codes shared
// between package ble and nsgotest without nsgotest importing ble.
const (
	BLEAdapterUnknown uint8 = iota
	BLEAdapterUnsupported
	BLEAdapterUnauthorized
	BLEAdapterPoweredOff
	BLEAdapterPoweredOn
)

const (
	BLETransportLE uint8 = iota
	BLETransportClassic
)

const (
	BLEConnectionConnecting uint8 = iota
	BLEConnectionConnected
	BLEConnectionDisconnected
)

// BLEErrorCode identifies standard package ble sentinel errors across the
// driver boundary.
type BLEErrorCode uint8

const (
	BLEErrNone BLEErrorCode = iota
	BLEErrUnsupported
	BLEErrDenied
	BLEErrPoweredOff
	BLEErrBusy
	BLEErrUnknownDevice
	BLEErrClosed
	BLEErrDisconnected
	BLEErrInvalidOptions
	BLEErrNotFound
	BLEErrNotAllowed
	BLEErrPayloadTooLarge
	BLEErrTimeout
)

func (c BLEErrorCode) Error() string {
	return fmt.Sprintf("ble driver error %d", c)
}

var bleBaseUUID = [16]byte{
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00,
	0x80, 0x00, 0x00, 0x80, 0x5f, 0x9b, 0x34, 0xfb,
}

// ParseBLEUUID parses a 16-bit, 32-bit or 128-bit hexadecimal Bluetooth UUID.
func ParseBLEUUID(s string) ([16]byte, error) {
	raw := strings.TrimSpace(s)
	raw = strings.TrimPrefix(raw, "0x")
	raw = strings.TrimPrefix(raw, "0X")
	clean := strings.ReplaceAll(raw, "-", "")
	var b [16]byte
	switch len(clean) {
	case 4:
		b = bleBaseUUID
		v, ok := parseHexByte(clean[0], clean[1])
		if !ok {
			return [16]byte{}, fmt.Errorf("invalid UUID %q", s)
		}
		b[2] = v
		v, ok = parseHexByte(clean[2], clean[3])
		if !ok {
			return [16]byte{}, fmt.Errorf("invalid UUID %q", s)
		}
		b[3] = v
	case 8:
		b = bleBaseUUID
		for i := range 4 {
			v, ok := parseHexByte(clean[i*2], clean[i*2+1])
			if !ok {
				return [16]byte{}, fmt.Errorf("invalid UUID %q", s)
			}
			b[i] = v
		}
	case 32:
		for i := range 16 {
			v, ok := parseHexByte(clean[i*2], clean[i*2+1])
			if !ok {
				return [16]byte{}, fmt.Errorf("invalid UUID %q", s)
			}
			b[i] = v
		}
	default:
		return [16]byte{}, fmt.Errorf("invalid UUID %q", s)
	}
	return b, nil
}

func parseHexByte(hiChar, loChar byte) (byte, bool) {
	hi, ok1 := bleHexNibble(hiChar)
	lo, ok2 := bleHexNibble(loChar)
	if !ok1 || !ok2 {
		return 0, false
	}
	return hi<<4 | lo, true
}

func bleHexNibble(c byte) (byte, bool) {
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

// FormatBLEUUID returns the canonical lowercase 128-bit UUID string.
func FormatBLEUUID(u [16]byte) string {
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

// BLEManufacturerData carries manufacturer-specific advertisement bytes across
// the nsgotest bridge.
type BLEManufacturerData struct {
	CompanyID uint16
	Data      []byte
}

// BLEScanResult carries one advertisement across the nsgotest bridge.
type BLEScanResult struct {
	Transport        uint8
	DeviceID         string
	Name             string
	RSSI             int
	ServiceUUIDs     [][16]byte
	ManufacturerData []BLEManufacturerData
	Connectable      bool
	ConnectableKnown bool
}

// BLEServiceInfo carries a GATT service description across the nsgotest bridge.
type BLEServiceInfo struct {
	UUID    [16]byte
	Primary bool
	Handle  uint64
}

// BLECharacteristicInfo carries a GATT characteristic description across the
// nsgotest bridge.
type BLECharacteristicInfo struct {
	UUID        [16]byte
	ServiceUUID [16]byte
	Properties  uint32
	Handle      uint64
}

// BLELocalCharacteristicInfo carries a local GATT characteristic registration
// across the nsgotest bridge.
type BLELocalCharacteristicInfo struct {
	Handle     uint64
	UUID       [16]byte
	Properties uint32
	OnRead     func(offset, mtu int) ([]byte, error)
	OnWrite    func(data []byte, offset int, response bool) error
}

// BLELocalServiceInfo carries a local GATT service registration across the
// nsgotest bridge.
type BLELocalServiceInfo struct {
	UUID            [16]byte
	Primary         bool
	Characteristics []BLELocalCharacteristicInfo
}

// BLETest holds per-root hooks for package ble during headless nsgotest runs,
// keeping package ble's public API free of test-only types and keeping nsgotest
// free of package ble's platform dependencies.
type BLETest struct {
	Supported               func() bool
	WatchState              func(func(uint8)) (stop func())
	StartScan               func(transport uint8, onResult func(BLEScanResult), onEnded func(error)) (stop func(), err error)
	Connect                 func(device string, transport uint8, timeoutNS int64, onState func(uint8, error)) (uint64, func() error, error)
	DiscoverServices        func(conn uint64, done func([]BLEServiceInfo, error)) error
	DiscoverCharacteristics func(conn, service uint64, done func([]BLECharacteristicInfo, error)) error
	Read                    func(conn, characteristic uint64, done func([]byte, error)) error
	Write                   func(conn, characteristic uint64, data []byte, withoutResponse bool, done func(error)) error
	MaxWriteLength          func(conn uint64) int
	Subscribe               func(conn, characteristic uint64, onValue func([]byte), onEnded func(error)) (stop func() error, err error)
	StartAdvertising        func(onEnded func(error)) (stop func() error, err error)
	StartServer             func(services []BLELocalServiceInfo, onReady func(error)) (uint64, func() error, error)
	Notify                  func(server, characteristic uint64, data []byte) error
	Close                   func()
}

var boundBLE sync.Map // map[any]any

// BindBLE binds a per-root synthetic Bluetooth host for nsgotest to key
// (a root *core.Scope) and returns a function that removes the binding.
func BindBLE(key any, host *BLETest) func() {
	if key == nil {
		return func() {}
	}
	boundBLE.Store(key, host)
	return func() { boundBLE.Delete(key) }
}

// BLEFor returns the Bluetooth host bound to key, or nil when none is bound.
func BLEFor(key any) *BLETest {
	if key == nil {
		return nil
	}
	v, ok := boundBLE.Load(key)
	if !ok {
		return nil
	}
	b, _ := v.(*BLETest)
	return b
}
