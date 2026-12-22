//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

type bluezObject interface {
	CallWithContext(ctx context.Context, method string, flags dbus.Flags, args ...any) *dbus.Call
}

type linuxDevice interface {
	Connected() (bool, error)
	Disconnect() error
	DiscoverServices(filter []bluetooth.UUID) ([]bluetooth.DeviceService, error)
}

type linuxBackend struct {
	scanMu        sync.Mutex
	mu            sync.Mutex
	bus           *dbus.Conn
	adapter       *bluetooth.Adapter
	adapterID     string
	closed        bool
	conns         map[uint64]*linuxConn
	nextID        atomic.Uint64
	nextHandle    atomic.Uint64
	ads           map[uint64]*linuxAdv
	servers       map[uint64]*linuxServer
	bluezObjectFn func(dbus.ObjectPath) (bluezObject, error)
	connectDevFn  func(bluetooth.Address) (linuxDevice, error)
	connectDoneFn func()
}

func newPlatformBackend() platformBackend {
	return &linuxBackend{
		conns:   map[uint64]*linuxConn{},
		ads:     map[uint64]*linuxAdv{},
		servers: map[uint64]*linuxServer{},
	}
}

func (b *linuxBackend) supported() bool {
	entries, err := os.ReadDir("/sys/class/bluetooth")
	if err != nil {
		return false
	}
	hasAdapter := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "hci") {
			hasAdapter = true
			break
		}
	}
	if !hasAdapter {
		return false
	}
	if os.Getenv("DBUS_SYSTEM_BUS_ADDRESS") != "" {
		return true
	}
	for _, p := range []string{"/run/dbus/system_bus_socket", "/var/run/dbus/system_bus_socket"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func (b *linuxBackend) close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	bus := b.bus
	conns := make([]*linuxConn, 0, len(b.conns))
	for _, c := range b.conns {
		conns = append(conns, c)
	}
	ads := make([]*linuxAdv, 0, len(b.ads))
	for _, a := range b.ads {
		ads = append(ads, a)
	}
	servers := make([]*linuxServer, 0, len(b.servers))
	for _, s := range b.servers {
		servers = append(servers, s)
	}
	b.mu.Unlock()
	for _, c := range conns {
		c.stop()
	}
	for _, a := range ads {
		a.stop()
	}
	for _, s := range servers {
		go s.stop()
	}
	if bus != nil {
		go bus.Close()
	}
}

func (b *linuxBackend) systemBus() (*dbus.Conn, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}
	if b.bus != nil {
		return b.bus, nil
	}
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	b.bus = bus
	return bus, nil
}

func adapterStateFromErr(err error) AdapterState {
	if err == nil {
		return AdapterUnknown
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.freedesktop.DBus.Error.AccessDenied", "org.freedesktop.DBus.Error.AuthFailed":
			return AdapterUnauthorized
		case "org.freedesktop.DBus.Error.ServiceUnknown", "org.freedesktop.DBus.Error.NameHasNoOwner":
			return AdapterUnsupported
		}
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "access denied"), strings.Contains(s, "not permitted"), strings.Contains(s, "permission"):
		return AdapterUnauthorized
	case strings.Contains(s, "service unknown"), strings.Contains(s, "name has no owner"), strings.Contains(s, "no such file"), strings.Contains(s, "connect"):
		return AdapterUnsupported
	}
	return AdapterUnknown
}

func queryAdapterState(bus *dbus.Conn) AdapterState {
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := bus.Object("org.bluez", "/").Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return adapterStateFromErr(err)
	}
	for _, ifaces := range objects {
		props, ok := ifaces["org.bluez.Adapter1"]
		if !ok {
			continue
		}
		powered, ok := props["Powered"].Value().(bool)
		if !ok {
			return AdapterUnknown
		}
		if powered {
			return AdapterPoweredOn
		}
		return AdapterPoweredOff
	}
	return AdapterUnsupported
}

func (b *linuxBackend) watchState(fn func(AdapterState)) func() {
	done := make(chan struct{})
	var once sync.Once
	stop := func() { once.Do(func() { close(done) }) }
	go func() {
		bus, err := b.systemBus()
		if err != nil {
			fn(AdapterUnsupported)
			return
		}
		ch := make(chan *dbus.Signal, 32)
		bus.Signal(ch)
		defer bus.RemoveSignal(ch)
		matches := [][]dbus.MatchOption{
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
				dbus.WithMatchMember("PropertiesChanged"),
				dbus.WithMatchArg(0, "org.bluez.Adapter1"),
				dbus.WithMatchPathNamespace("/org/bluez"),
			},
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.ObjectManager"),
				dbus.WithMatchMember("InterfacesAdded"),
				dbus.WithMatchPathNamespace("/"),
			},
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.ObjectManager"),
				dbus.WithMatchMember("InterfacesRemoved"),
				dbus.WithMatchPathNamespace("/"),
			},
			{
				dbus.WithMatchSender("org.freedesktop.DBus"),
				dbus.WithMatchInterface("org.freedesktop.DBus"),
				dbus.WithMatchMember("NameOwnerChanged"),
				dbus.WithMatchArg(0, "org.bluez"),
			},
		}
		for _, m := range matches {
			_ = bus.AddMatchSignal(m...)
		}
		defer func() {
			for _, m := range matches {
				_ = bus.RemoveMatchSignal(m...)
			}
		}()
		last := AdapterState(255)
		report := func(s AdapterState) {
			if s != last {
				last = s
				fn(s)
			}
		}
		report(queryAdapterState(bus))
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case _, ok := <-ch:
				if !ok {
					return
				}
				report(queryAdapterState(bus))
			case <-ticker.C:
				report(queryAdapterState(bus))
			}
		}
	}()
	return stop
}

func findAdapterID() string {
	entries, err := os.ReadDir("/sys/class/bluetooth")
	if err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "hci") {
				return e.Name()
			}
		}
	}
	return "hci0"
}

func (b *linuxBackend) tinyAdapter() (*bluetooth.Adapter, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}
	if b.adapter != nil {
		return b.adapter, nil
	}
	id := findAdapterID()
	ad := bluetooth.NewAdapter(id)
	if err := ad.Enable(); err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "does not exist") || strings.Contains(msg, "service unknown") || strings.Contains(msg, "no such") {
			return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
		}
		return nil, mapBackendErr(err)
	}
	b.adapter = ad
	b.adapterID = id
	return ad, nil
}

func (b *linuxBackend) adapterIDValue() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.adapterID == "" {
		return findAdapterID()
	}
	return b.adapterID
}

func mapBackendErr(err error) error {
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
	if errors.Is(err, io.ErrShortBuffer) {
		return err
	}
	if errors.Is(err, bluetooth.ErrServiceNotFound) || errors.Is(err, bluetooth.ErrCharacteristicNotFound) {
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.freedesktop.DBus.Error.AccessDenied", "org.freedesktop.DBus.Error.AuthFailed":
			return fmt.Errorf("%w: %v", ErrDenied, err)
		case "org.bluez.Error.NotReady":
			return fmt.Errorf("%w: %v", ErrPoweredOff, err)
		case "org.bluez.Error.AlreadyExists", "org.bluez.Error.InProgress":
			return fmt.Errorf("%w: %v", ErrBusy, err)
		case "org.bluez.Error.NotPermitted", "org.bluez.Error.NotAuthorized":
			return fmt.Errorf("%w: %v", ErrDenied, err)
		case "org.bluez.Error.DoesNotExist", "org.bluez.Error.InvalidArguments", "org.freedesktop.DBus.Error.UnknownObject", "org.freedesktop.DBus.Error.UnknownMethod":
			return fmt.Errorf("%w: %v", ErrNotFound, err)
		}
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "not powered"), strings.Contains(s, "powered off"), strings.Contains(s, "adaptor is not powered"), strings.Contains(s, "not ready"):
		return fmt.Errorf("%w: %v", ErrPoweredOff, err)
	case strings.Contains(s, "already in progress"), strings.Contains(s, "already exists"), strings.Contains(s, "already started"):
		return fmt.Errorf("%w: %v", ErrBusy, err)
	case strings.Contains(s, "access denied"), strings.Contains(s, "not permitted"), strings.Contains(s, "permission"):
		return fmt.Errorf("%w: %v", ErrDenied, err)
	case strings.Contains(s, "does not exist"), strings.Contains(s, "not found"), strings.Contains(s, "unknown object"):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case strings.Contains(s, "not supported"), strings.Contains(s, "not implemented"):
		return fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	return err
}

var deviceKey = []byte("nsgo-ble-device-v1")

func encodeDeviceID(mac string) DeviceID {
	raw := []byte(strings.ToUpper(mac))
	out := make([]byte, len(raw))
	for i := range raw {
		out[i] = raw[i] ^ deviceKey[i%len(deviceKey)]
	}
	return DeviceID("ble1:" + base64.RawURLEncoding.EncodeToString(out))
}

func decodeDeviceID(id DeviceID) (string, error) {
	enc, ok := strings.CutPrefix(string(id), "ble1:")
	if !ok {
		return "", ErrUnknownDevice
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return "", ErrUnknownDevice
	}
	for i := range raw {
		raw[i] ^= deviceKey[i%len(deviceKey)]
	}
	mac := strings.ToUpper(string(raw))
	if _, err := bluetooth.ParseMAC(mac); err != nil {
		return "", ErrUnknownDevice
	}
	return mac, nil
}

func convertUUID(u bluetooth.UUID) UUID {
	return UUID(u.BytesBigEndian())
}

type linuxConn struct {
	b            *linuxBackend
	id           uint64
	mac          string
	devPath      dbus.ObjectPath
	mu           sync.Mutex
	device       linuxDevice
	connected    bool
	closed       bool
	stopCh       chan struct{}
	stopOnce     sync.Once
	maxWrite     int
	services     map[uint64]bluetooth.DeviceService
	servicePaths map[uint64]dbus.ObjectPath
	chars        map[uint64]*linuxChar
}

type linuxChar struct {
	device      *bluetooth.DeviceCharacteristic
	uuid        UUID
	serviceUUID UUID
	properties  Properties
	path        dbus.ObjectPath
}

func (c *linuxConn) stop() {
	c.stopOnce.Do(func() {
		c.mu.Lock()
		wasConnected := c.connected && !c.closed
		c.closed = true
		dev := c.device
		c.mu.Unlock()
		close(c.stopCh)
		c.b.mu.Lock()
		delete(c.b.conns, c.id)
		c.b.mu.Unlock()
		if wasConnected && dev != nil {
			go func() { _ = dev.Disconnect() }()
		}
	})
}

func (c *linuxConn) lookupService(handle uint64) (bluetooth.DeviceService, dbus.ObjectPath, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	svc, ok := c.services[handle]
	if !ok {
		return bluetooth.DeviceService{}, "", false
	}
	return svc, c.servicePaths[handle], true
}

func (c *linuxConn) lookupChar(handle uint64) (*linuxChar, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch, ok := c.chars[handle]
	return ch, ok
}

func (c *linuxConn) managedObjects() (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error) {
	bus, err := c.b.systemBus()
	if err != nil {
		return nil, err
	}
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := bus.Object("org.bluez", "/").Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return nil, mapBackendErr(err)
	}
	return objects, nil
}

func collectObjectPaths(objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant, prefix, iface string) []dbus.ObjectPath {
	var out []dbus.ObjectPath
	for path, ifaces := range objects {
		if _, ok := ifaces[iface]; !ok {
			continue
		}
		if strings.HasPrefix(string(path), prefix) {
			out = append(out, path)
		}
	}
	slices.Sort(out)
	return out
}

func objectUUID(objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant, path dbus.ObjectPath, iface string) (UUID, bool) {
	props, ok := objects[path][iface]
	if !ok {
		return UUID{}, false
	}
	v, ok := props["UUID"].Value().(string)
	if !ok {
		return UUID{}, false
	}
	u, err := ParseUUID(v)
	if err != nil {
		return UUID{}, false
	}
	return u, true
}

func parsePropertiesFlags(props map[string]dbus.Variant) (Properties, bool) {
	if props == nil {
		return 0, false
	}
	flags, ok := props["Flags"].Value().([]string)
	if !ok {
		return 0, false
	}
	var out Properties
	for _, f := range flags {
		switch f {
		case "broadcast":
			out |= PropertyBroadcast
		case "read":
			out |= PropertyRead
		case "write-without-response":
			out |= PropertyWriteWithoutResponse
		case "write":
			out |= PropertyWrite
		case "notify":
			out |= PropertyNotify
		case "indicate":
			out |= PropertyIndicate
		case "authenticated-signed-writes":
			out |= PropertyAuthenticatedSignedWrites
		case "extended-properties", "reliable-write", "writable-auxiliaries":
			out |= PropertyExtendedProperties
		}
	}
	return out, true
}

var errBearerUnsupported = errors.New("ble: bearer interface unsupported")

// Select the bearer explicitly so dual-mode devices do not try Classic first for LE-only services.
func bearerInterface(transport Transport) string {
	if transport == TransportClassic {
		return "org.bluez.Bearer.BREDR1"
	}
	return "org.bluez.Bearer.LE1"
}

func (b *linuxBackend) bluezDeviceObject(path dbus.ObjectPath) (bluezObject, error) {
	if b.bluezObjectFn != nil {
		return b.bluezObjectFn(path)
	}
	bus, err := b.systemBus()
	if err != nil {
		return nil, err
	}
	return bus.Object("org.bluez", path), nil
}

func (b *linuxBackend) deviceConnector() (func(bluetooth.Address) (linuxDevice, error), error) {
	if b.connectDevFn != nil {
		return b.connectDevFn, nil
	}
	ad, err := b.tinyAdapter()
	if err != nil {
		return nil, err
	}
	return func(addr bluetooth.Address) (linuxDevice, error) {
		return ad.Connect(addr, bluetooth.ConnectionParams{})
	}, nil
}

func connectBearer(parent context.Context, obj bluezObject, transport Transport, timeout time.Duration) error {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	err := obj.CallWithContext(ctx, bearerInterface(transport)+".Connect", 0).Err
	if err == nil {
		return nil
	}
	if errors.Is(parent.Err(), context.Canceled) {
		return ErrClosed
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrTimeout
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ErrClosed
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.freedesktop.DBus.Error.UnknownInterface",
			"org.freedesktop.DBus.Error.UnknownMethod",
			"org.freedesktop.DBus.Error.UnknownObject":
			return errBearerUnsupported
		}
	}
	return mapBackendErr(err)
}

func disconnectBlueZDevice(obj bluezObject, transport Transport, useBearer bool) {
	if obj == nil {
		return
	}
	if useBearer {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := obj.CallWithContext(ctx, bearerInterface(transport)+".Disconnect", 0).Err
		cancel()
		if err == nil {
			return
		}
		if de, ok := errors.AsType[dbus.Error](err); ok && de.Name == "org.bluez.Error.NotConnected" {
			return
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = obj.CallWithContext(ctx, "org.bluez.Device1.Disconnect", 0).Err
}

func (b *linuxBackend) connect(device DeviceID, transport Transport, timeout time.Duration, onState func(ConnectionState, error)) (uint64, func() error, error) {
	mac, err := decodeDeviceID(device)
	if err != nil {
		return 0, nil, err
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	adapterID := b.adapterIDValue()
	id := b.nextID.Add(1)
	c := &linuxConn{
		b:            b,
		id:           id,
		mac:          mac,
		devPath:      dbus.ObjectPath("/org/bluez/" + adapterID + "/dev_" + strings.ReplaceAll(mac, ":", "_")),
		stopCh:       make(chan struct{}),
		maxWrite:     20,
		services:     map[uint64]bluetooth.DeviceService{},
		servicePaths: map[uint64]dbus.ObjectPath{},
		chars:        map[uint64]*linuxChar{},
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, nil, ErrClosed
	}
	b.conns[id] = c
	b.mu.Unlock()
	go func() {
		if b.connectDoneFn != nil {
			defer b.connectDoneFn()
		}
		deadline := time.Now().Add(timeout)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			select {
			case <-c.stopCh:
				cancel()
			case <-ctx.Done():
			}
		}()
		macAddr, err := bluetooth.ParseMAC(mac)
		if err != nil {
			c.failConnect(onState, ErrUnknownDevice)
			return
		}
		connectDev, err := b.deviceConnector()
		if err != nil {
			c.failConnect(onState, err)
			return
		}
		if ctx.Err() != nil {
			return
		}
		var disconnectObj bluezObject
		useBearer := true
		// Until TinyGo takes ownership, cancellation, timeout or a later failure
		// must release any BlueZ connection we started or established.
		defer func() {
			if disconnectObj != nil {
				disconnectBlueZDevice(disconnectObj, transport, useBearer)
			}
		}()
		var bluezObj bluezObject
		if obj, err := b.bluezDeviceObject(c.devPath); err == nil {
			bluezObj = obj
			if ctx.Err() != nil {
				return
			}
			remaining := time.Until(deadline)
			if remaining <= 0 {
				c.failConnect(onState, ErrTimeout)
				return
			}
			err := connectBearer(ctx, obj, transport, remaining)
			if err == nil || errors.Is(err, ErrTimeout) || errors.Is(err, ErrClosed) {
				disconnectObj = obj
			}
			if errors.Is(err, errBearerUnsupported) {
				useBearer = false
				// BlueZ 5.80-5.84 exposes PreferredBearer instead.
				preferred := "le"
				if transport == TransportClassic {
					preferred = "bredr"
				}
				setCtx, setCancel := context.WithDeadline(ctx, deadline)
				_ = obj.CallWithContext(setCtx,
					"org.freedesktop.DBus.Properties.Set", 0,
					"org.bluez.Device1", "PreferredBearer", dbus.MakeVariant(preferred)).Err
				setCancel()
			} else if err != nil {
				c.failConnect(onState, err)
				return
			}
		}
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
		addr := bluetooth.Address{MACAddress: bluetooth.NewMACAddress(macAddr, false)}
		type connectResult struct {
			dev linuxDevice
			err error
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			c.failConnect(onState, ErrTimeout)
			return
		}
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		connectedCh := make(chan connectResult, 1)
		go func() {
			dev, err := connectDev(addr)
			connectedCh <- connectResult{dev: dev, err: err}
		}()
		var dev linuxDevice
		select {
		case res := <-connectedCh:
			if res.err != nil {
				c.failConnect(onState, mapBackendErr(res.err))
				return
			}
			dev = res.dev
			disconnectObj = nil
		case <-timer.C:
			if bluezObj != nil {
				disconnectObj = bluezObj
			}
			c.failConnect(onState, ErrTimeout)
			go func() {
				if res := <-connectedCh; res.err == nil && res.dev != nil {
					_ = res.dev.Disconnect()
				}
			}()
			return
		case <-ctx.Done():
			if bluezObj != nil {
				disconnectObj = bluezObj
			}
			go func() {
				if res := <-connectedCh; res.err == nil && res.dev != nil {
					_ = res.dev.Disconnect()
				}
			}()
			return
		}
		cancel()
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			if dev != nil {
				go func() { _ = dev.Disconnect() }()
			}
			return
		}
		c.device = dev
		c.connected = true
		c.mu.Unlock()
		onState(ConnectionConnected, nil)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-c.stopCh:
				return
			case <-ticker.C:
				ok, err := dev.Connected()
				if err != nil || !ok {
					c.mu.Lock()
					wasOpen := !c.closed
					c.closed = true
					c.mu.Unlock()
					if wasOpen {
						b.mu.Lock()
						delete(b.conns, id)
						b.mu.Unlock()
						onState(ConnectionDisconnected, ErrDisconnected)
					}
					return
				}
			}
		}
	}()
	stop := func() error {
		c.stop()
		return nil
	}
	return id, stop, nil
}

func (c *linuxConn) failConnect(onState func(ConnectionState, error), err error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()
	c.b.mu.Lock()
	delete(c.b.conns, c.id)
	c.b.mu.Unlock()
	onState(ConnectionDisconnected, err)
}

func (b *linuxBackend) discoverServices(conn uint64, done func([]serviceInfo, error)) error {
	b.mu.Lock()
	c := b.conns[conn]
	b.mu.Unlock()
	if c == nil {
		done(nil, ErrClosed)
		return nil
	}
	c.mu.Lock()
	dev := c.device
	connected := c.connected && !c.closed
	c.mu.Unlock()
	if !connected || dev == nil {
		done(nil, ErrClosed)
		return nil
	}
	go func() {
		svcs, err := dev.DiscoverServices(nil)
		if err != nil {
			done(nil, mapBackendErr(err))
			return
		}
		objects, _ := c.managedObjects()
		paths := collectObjectPaths(objects, string(c.devPath)+"/service", "org.bluez.GattService1")
		c.mu.Lock()
		out := make([]serviceInfo, 0, len(svcs))
		for i, svc := range svcs {
			uuid := convertUUID(svc.UUID())
			var path dbus.ObjectPath
			if i < len(paths) {
				if pu, ok := objectUUID(objects, paths[i], "org.bluez.GattService1"); ok && pu == uuid {
					path = paths[i]
				}
			}
			if path == "" {
				for _, p := range paths {
					if pu, ok := objectUUID(objects, p, "org.bluez.GattService1"); ok && pu == uuid {
						path = p
						break
					}
				}
			}
			primary := true
			if props, ok := objects[path]["org.bluez.GattService1"]; ok {
				if p, ok := props["Primary"].Value().(bool); ok {
					primary = p
				}
			}
			handle := b.nextHandle.Add(1)
			c.services[handle] = svc
			c.servicePaths[handle] = path
			out = append(out, serviceInfo{UUID: uuid, Primary: primary, handle: handle})
		}
		c.mu.Unlock()
		done(out, nil)
	}()
	return nil
}

func (b *linuxBackend) discoverCharacteristics(conn, service uint64, done func([]characteristicInfo, error)) error {
	b.mu.Lock()
	c := b.conns[conn]
	b.mu.Unlock()
	if c == nil {
		done(nil, ErrClosed)
		return nil
	}
	svc, servicePath, ok := c.lookupService(service)
	if !ok {
		done(nil, ErrNotFound)
		return nil
	}
	c.mu.Lock()
	svcUUID := convertUUID(svc.UUID())
	connected := c.connected && !c.closed
	c.mu.Unlock()
	if !connected {
		done(nil, ErrClosed)
		return nil
	}
	go func() {
		chars, err := svc.DiscoverCharacteristics(nil)
		if err != nil {
			done(nil, mapBackendErr(err))
			return
		}
		objects, _ := c.managedObjects()
		paths := collectObjectPaths(objects, string(servicePath)+"/char", "org.bluez.GattCharacteristic1")
		out := make([]characteristicInfo, 0, len(chars))
		for i, ch := range chars {
			uuid := convertUUID(ch.UUID())
			var path dbus.ObjectPath
			if i < len(paths) {
				if pu, ok := objectUUID(objects, paths[i], "org.bluez.GattCharacteristic1"); ok && pu == uuid {
					path = paths[i]
				}
			}
			if path == "" {
				for _, p := range paths {
					if pu, ok := objectUUID(objects, p, "org.bluez.GattCharacteristic1"); ok && pu == uuid {
						path = p
						break
					}
				}
			}
			props, _ := parsePropertiesFlags(objects[path]["org.bluez.GattCharacteristic1"])
			ptr := ch
			handle := b.nextHandle.Add(1)
			c.mu.Lock()
			c.chars[handle] = &linuxChar{
				device:      &ptr,
				uuid:        uuid,
				serviceUUID: svcUUID,
				properties:  props,
				path:        path,
			}
			c.mu.Unlock()
			if mtu, err := ptr.GetMTU(); err == nil && int(mtu) > 3 {
				c.mu.Lock()
				if int(mtu)-3 > c.maxWrite {
					c.maxWrite = int(mtu) - 3
				}
				c.mu.Unlock()
			}
			out = append(out, characteristicInfo{
				UUID:        uuid,
				ServiceUUID: svcUUID,
				Properties:  props,
				handle:      handle,
			})
		}
		done(out, nil)
	}()
	return nil
}

func (b *linuxBackend) read(conn, characteristic uint64, done func([]byte, error)) error {
	c := b.connLookup(conn)
	if c == nil {
		done(nil, ErrClosed)
		return nil
	}
	ch, ok := c.lookupChar(characteristic)
	if !ok || ch.device == nil {
		done(nil, ErrNotFound)
		return nil
	}
	go func() {
		size := 512
		for {
			buf := make([]byte, size)
			n, err := ch.device.Read(buf)
			if errors.Is(err, io.ErrShortBuffer) && size < 1<<20 {
				size *= 2
				continue
			}
			if err != nil {
				done(nil, mapBackendErr(err))
				return
			}
			done(bytes.Clone(buf[:n]), nil)
			return
		}
	}()
	return nil
}

func (b *linuxBackend) write(conn, characteristic uint64, data []byte, withoutResponse bool, done func(error)) error {
	c := b.connLookup(conn)
	if c == nil {
		done(ErrClosed)
		return nil
	}
	ch, ok := c.lookupChar(characteristic)
	if !ok || ch.device == nil {
		done(ErrNotFound)
		return nil
	}
	payload := bytes.Clone(data)
	go func() {
		var err error
		if withoutResponse {
			_, err = ch.device.WriteWithoutResponse(payload)
		} else {
			_, err = ch.device.Write(payload)
		}
		done(mapBackendErr(err))
	}()
	return nil
}

func (b *linuxBackend) maxWriteLength(conn uint64) int {
	c := b.connLookup(conn)
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.maxWrite <= 0 {
		return 20
	}
	return c.maxWrite
}

func (b *linuxBackend) connLookup(id uint64) *linuxConn {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conns[id]
}

type linuxSub struct {
	mu        sync.Mutex
	ch        *bluetooth.DeviceCharacteristic
	stopping  bool
	enabled   bool
	setupDone chan struct{}
	stopped   atomic.Bool
}

func (s *linuxSub) stop() {
	s.stopped.Store(true)
	s.mu.Lock()
	if s.stopping {
		s.mu.Unlock()
		return
	}
	s.stopping = true
	s.mu.Unlock()
	<-s.setupDone
	s.mu.Lock()
	enabled := s.enabled
	s.mu.Unlock()
	if enabled {
		_ = s.ch.EnableNotifications(nil)
	}
}

func (b *linuxBackend) subscribe(conn, characteristic uint64, onValue func([]byte), onEnded func(error)) (func() error, error) {
	c := b.connLookup(conn)
	if c == nil {
		return nil, ErrClosed
	}
	ch, ok := c.lookupChar(characteristic)
	if !ok || ch.device == nil {
		return nil, ErrNotFound
	}
	sub := &linuxSub{
		ch:        ch.device,
		setupDone: make(chan struct{}),
	}
	go func() {
		err := sub.ch.EnableNotifications(func(buf []byte) {
			if !sub.stopped.Load() {
				onValue(bytes.Clone(buf))
			}
		})
		sub.mu.Lock()
		enabled := err == nil
		sub.enabled = enabled
		stopping := sub.stopping
		sub.mu.Unlock()
		close(sub.setupDone)
		if err != nil && !stopping {
			onEnded(mapBackendErr(err))
		}
	}()
	var once sync.Once
	stop := func() error {
		once.Do(func() { go sub.stop() })
		return nil
	}
	return stop, nil
}

// Variant helper for peripheral D-Bus method options.
func variantUint16(v dbus.Variant, fallback uint16) uint16 {
	switch n := v.Value().(type) {
	case uint16:
		return n
	case int16:
		if n >= 0 {
			return uint16(n)
		}
	case uint32:
		return uint16(n)
	case int32:
		if n >= 0 {
			return uint16(n)
		}
	case uint64:
		return uint16(n)
	case int64:
		if n >= 0 {
			return uint16(n)
		}
	}
	return fallback
}
