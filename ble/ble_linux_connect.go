//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

type linuxConn struct {
	b            *linuxBackend
	id           uint64
	mac          string
	devPath      dbus.ObjectPath
	mu           sync.Mutex
	device       bluetooth.Device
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
		if wasConnected {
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

// connectBearer connects over the selected bearer when BlueZ exposes the
// org.bluez.Bearer.LE1 or org.bluez.Bearer.BREDR1 interface. Dual-mode
// devices can otherwise have Device1.Connect pick BR/EDR first, which hangs
// for LE-only configuration services such as G6V2_APP.
func connectBearer(parent context.Context, bus *dbus.Conn, path dbus.ObjectPath, transport Transport, timeout time.Duration) error {
	if parent == nil {
		parent = context.Background()
	}
	iface := "org.bluez.Bearer.LE1"
	if transport == TransportClassic {
		iface = "org.bluez.Bearer.BREDR1"
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	err := bus.Object("org.bluez", path).CallWithContext(ctx, iface+".Connect", 0).Err
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ErrClosed
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ErrTimeout
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.freedesktop.DBus.Error.UnknownInterface",
			"org.freedesktop.DBus.Error.UnknownMethod",
			"org.freedesktop.DBus.Error.UnknownObject":
			return errBearerUnsupported
		case "org.bluez.Error.AlreadyConnected", "org.bluez.Error.InProgress":
			return nil
		}
	}
	return mapBackendErr(err)
}

func deviceConnected(bus *dbus.Conn, path dbus.ObjectPath) (bool, error) {
	var connected bool
	err := bus.Object("org.bluez", path).Call(
		"org.freedesktop.DBus.Properties.Get", 0,
		"org.bluez.Device1", "Connected").Store(&connected)
	return connected, err
}

// waitDeviceConnected waits until BlueZ marks the device connected. Calling
// TinyGo's Adapter.Connect while the bearer is still coming up makes it call
// Device1.Connect, which on dual-mode devices such as G6V2_APP can pick
// BR/EDR and hang even though the LE bearer is already connected.
func waitDeviceConnected(ctx context.Context, bus *dbus.Conn, path dbus.ObjectPath, timeout time.Duration) error {
	if timeout <= 0 {
		return ErrTimeout
	}
	if ctx == nil {
		ctx = context.Background()
	}
	deadline := time.Now().Add(timeout)
	for {
		if errors.Is(ctx.Err(), context.Canceled) {
			return ErrClosed
		}
		connected, err := deviceConnected(bus, path)
		if err == nil && connected {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrTimeout
		}
		select {
		case <-ctx.Done():
			return ErrClosed
		case <-time.After(50 * time.Millisecond):
		}
	}
}

const (
	bluezAgentPath       = dbus.ObjectPath("/org/nsgo/ble/agent")
	bluezAgentCapability = "KeyboardDisplay"
)

// linuxPairingAgent accepts pairing requests while the app owns a connection
// so an unpaired Classic device can be paired, bonded and remembered.
type linuxPairingAgent struct{}

func (linuxPairingAgent) Release() *dbus.Error { return nil }

func (linuxPairingAgent) RequestPinCode(dbus.ObjectPath) (string, *dbus.Error) { return "0000", nil }

func (linuxPairingAgent) DisplayPinCode(dbus.ObjectPath, string) *dbus.Error { return nil }

func (linuxPairingAgent) RequestPasskey(dbus.ObjectPath) (uint32, *dbus.Error) { return 0, nil }

func (linuxPairingAgent) DisplayPasskey(dbus.ObjectPath, uint32, uint16) *dbus.Error {
	return nil
}

func (linuxPairingAgent) RequestConfirmation(dbus.ObjectPath, uint32) *dbus.Error { return nil }

func (linuxPairingAgent) RequestAuthorization(dbus.ObjectPath) *dbus.Error { return nil }

func (linuxPairingAgent) AuthorizeService(dbus.ObjectPath, string) *dbus.Error { return nil }

func (linuxPairingAgent) Cancel() *dbus.Error { return nil }

func (b *linuxBackend) ensurePairingAgent(bus *dbus.Conn) error {
	b.agentOnce.Do(func() {
		if err := bus.Export(linuxPairingAgent{}, bluezAgentPath, "org.bluez.Agent1"); err != nil {
			b.agentErr = fmt.Errorf("ble: export pairing agent: %w", err)
			return
		}
		if err := bus.Object("org.bluez", "/org/bluez").Call(
			"org.bluez.AgentManager1.RegisterAgent", 0,
			bluezAgentPath, bluezAgentCapability).Err; err != nil {
			_ = bus.Export(nil, bluezAgentPath, "org.bluez.Agent1")
			b.agentErr = fmt.Errorf("%w: register pairing agent: %v", ErrUnsupported, err)
		}
	})
	return b.agentErr
}

func deviceBonded(bus *dbus.Conn, path dbus.ObjectPath) (bool, error) {
	var bonded bool
	err := bus.Object("org.bluez", path).Call(
		"org.freedesktop.DBus.Properties.Get", 0,
		"org.bluez.Device1", "Bonded").Store(&bonded)
	return bonded, err
}

func waitDeviceBonded(ctx context.Context, bus *dbus.Conn, path dbus.ObjectPath, timeout time.Duration) error {
	if timeout <= 0 {
		return ErrTimeout
	}
	if ctx == nil {
		ctx = context.Background()
	}
	deadline := time.Now().Add(timeout)
	for {
		if errors.Is(ctx.Err(), context.Canceled) {
			return ErrClosed
		}
		bonded, err := deviceBonded(bus, path)
		if err == nil && bonded {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrTimeout
		}
		select {
		case <-ctx.Done():
			return ErrClosed
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func pairDevice(parent context.Context, bus *dbus.Conn, path dbus.ObjectPath, timeout time.Duration) error {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	err := bus.Object("org.bluez", path).CallWithContext(ctx, "org.bluez.Device1.Pair", 0).Err
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		_ = bus.Object("org.bluez", path).Call("org.bluez.Device1.CancelPairing", 0).Err
		return ErrClosed
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		_ = bus.Object("org.bluez", path).Call("org.bluez.Device1.CancelPairing", 0).Err
		return fmt.Errorf("%w: pairing timed out; put the device in pairing mode", ErrTimeout)
	}
	if de, ok := errors.AsType[dbus.Error](err); ok && de.Name == "org.bluez.Error.AlreadyExists" {
		return nil
	}
	return mapBackendErr(err)
}

func setTrusted(bus *dbus.Conn, path dbus.ObjectPath) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = bus.Object("org.bluez", path).CallWithContext(ctx,
		"org.freedesktop.DBus.Properties.Set", 0,
		"org.bluez.Device1", "Trusted", dbus.MakeVariant(true)).Err
}

func setPreferredBearer(bus *dbus.Conn, path dbus.ObjectPath, bearer string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// PreferredBearer is experimental and absent on some BlueZ builds.
	_ = bus.Object("org.bluez", path).CallWithContext(ctx,
		"org.freedesktop.DBus.Properties.Set", 0,
		"org.bluez.Device1", "PreferredBearer", dbus.MakeVariant(bearer)).Err
}

func connectClassicProfiles(parent context.Context, bus *dbus.Conn, path dbus.ObjectPath, timeout time.Duration) error {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	err := bus.Object("org.bluez", path).CallWithContext(ctx, "org.bluez.Device1.Connect", 0).Err
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ErrClosed
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		_ = bus.Object("org.bluez", path).Call("org.bluez.Device1.Disconnect", 0).Err
		return ErrTimeout
	}
	if de, ok := errors.AsType[dbus.Error](err); ok && de.Name == "org.bluez.Error.AlreadyConnected" {
		return nil
	}
	return mapBackendErr(err)
}

func disconnectBlueZDevice(bus *dbus.Conn, path dbus.ObjectPath, transport Transport) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	iface := "org.bluez.Bearer.LE1"
	if transport == TransportClassic {
		iface = "org.bluez.Bearer.BREDR1"
	}
	if bus.Object("org.bluez", path).CallWithContext(ctx, iface+".Disconnect", 0).Err == nil {
		return
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = bus.Object("org.bluez", path).CallWithContext(ctx, "org.bluez.Device1.Disconnect", 0).Err
}

func (b *linuxBackend) disconnectDevice(device DeviceID) error {
	mac, err := decodeDeviceID(device)
	if err != nil {
		return err
	}
	bus, err := b.systemBus()
	if err != nil {
		return err
	}
	path := dbus.ObjectPath("/org/bluez/" + b.adapterIDValue() + "/dev_" + strings.ReplaceAll(mac, ":", "_"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = bus.Object("org.bluez", path).CallWithContext(ctx, "org.bluez.Device1.Disconnect", 0).Err
	if err == nil {
		return nil
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.bluez.Error.NotConnected":
			return nil
		case "org.bluez.Error.DoesNotExist", "org.freedesktop.DBus.Error.UnknownObject":
			return fmt.Errorf("%w: %v", ErrUnknownDevice, err)
		}
	}
	return mapBackendErr(err)
}

func (b *linuxBackend) forgetDevice(device DeviceID) error {
	mac, err := decodeDeviceID(device)
	if err != nil {
		return err
	}
	bus, err := b.systemBus()
	if err != nil {
		return err
	}
	adapterPath := dbus.ObjectPath("/org/bluez/" + b.adapterIDValue())
	path := dbus.ObjectPath(string(adapterPath) + "/dev_" + strings.ReplaceAll(mac, ":", "_"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = bus.Object("org.bluez", adapterPath).CallWithContext(ctx, "org.bluez.Adapter1.RemoveDevice", 0, path).Err
	if err == nil {
		return nil
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.bluez.Error.DoesNotExist", "org.freedesktop.DBus.Error.UnknownObject":
			return fmt.Errorf("%w: %v", ErrUnknownDevice, err)
		}
	}
	return mapBackendErr(err)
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
		ad, err := b.tinyAdapter()
		if err != nil {
			c.failConnect(onState, err)
			return
		}
		var bearer *dbus.Conn
		defer func() {
			if bearer != nil {
				disconnectBlueZDevice(bearer, c.devPath, transport)
			}
		}()
		if bus, err := b.systemBus(); err == nil {
			bearer = bus
			remaining := time.Until(deadline)
			if remaining <= 0 {
				c.failConnect(onState, ErrTimeout)
				return
			}
			if transport == TransportClassic {
				// Classic needs the profile connection, not only the ACL bearer:
				// BlueZ's Bearer.BREDR1.Connect replies as soon as the ACL link
				// comes up, before HIDP and other profiles connect.
				setPreferredBearer(bus, c.devPath, "bredr")
				if bonded, berr := deviceBonded(bus, c.devPath); berr == nil && !bonded {
					if err := b.ensurePairingAgent(bus); err != nil {
						c.failConnect(onState, err)
						return
					}
					if err := pairDevice(ctx, bus, c.devPath, remaining); err != nil {
						c.failConnect(onState, err)
						return
					}
					remaining = time.Until(deadline)
					if remaining <= 0 {
						c.failConnect(onState, ErrTimeout)
						return
					}
					if err := waitDeviceBonded(ctx, bus, c.devPath, remaining); err != nil {
						c.failConnect(onState, err)
						return
					}
					remaining = time.Until(deadline)
					if remaining <= 0 {
						c.failConnect(onState, ErrTimeout)
						return
					}
				}
				if err := connectClassicProfiles(ctx, bus, c.devPath, remaining); err != nil {
					c.failConnect(onState, err)
					return
				}
				if err := waitDeviceConnected(ctx, bus, c.devPath, time.Until(deadline)); err != nil {
					c.failConnect(onState, err)
					return
				}
			} else {
				alreadyConnected, _ := deviceConnected(bus, c.devPath)
				if !alreadyConnected {
					err := connectBearer(ctx, bus, c.devPath, transport, remaining)
					if errors.Is(err, errBearerUnsupported) {
						// BlueZ 5.80-5.84 exposes PreferredBearer instead.
						setPreferredBearer(bus, c.devPath, "le")
					} else if err != nil {
						c.failConnect(onState, err)
						return
					}
					if err == nil {
						if err := waitDeviceConnected(ctx, bus, c.devPath, time.Until(deadline)); err != nil {
							c.failConnect(onState, err)
							return
						}
					}
				}
			}
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
		addr := bluetooth.Address{MACAddress: bluetooth.NewMACAddress(macAddr, false)}
		type connectResult struct {
			dev bluetooth.Device
			err error
		}
		connectedCh := make(chan connectResult, 1)
		go func() {
			dev, err := ad.Connect(addr, bluetooth.ConnectionParams{})
			connectedCh <- connectResult{dev: dev, err: err}
		}()
		remaining := time.Until(deadline)
		if remaining <= 0 {
			c.failConnect(onState, ErrTimeout)
			return
		}
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		var dev bluetooth.Device
		select {
		case res := <-connectedCh:
			if res.err != nil {
				c.failConnect(onState, mapBackendErr(res.err))
				return
			}
			dev = res.dev
			bearer = nil
		case <-timer.C:
			c.failConnect(onState, ErrTimeout)
			go func() {
				if res := <-connectedCh; res.err == nil {
					_ = res.dev.Disconnect()
				}
			}()
			return
		case <-c.stopCh:
			go func() {
				if res := <-connectedCh; res.err == nil {
					_ = res.dev.Disconnect()
				}
			}()
			return
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			go func() { _ = dev.Disconnect() }()
			return
		}
		c.device = dev
		c.connected = true
		c.mu.Unlock()
		if bus, err := b.systemBus(); err == nil {
			setTrusted(bus, c.devPath)
		}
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
	if !connected {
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
