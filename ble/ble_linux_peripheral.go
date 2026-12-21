//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type bluezAdapterInfo struct {
	path          dbus.ObjectPath
	powered       bool
	leAdvertising bool
	gattManager   bool
}

func mapBlueZErr(err error) error {
	if err == nil {
		return nil
	}
	if de, ok := errors.AsType[dbus.Error](err); ok {
		switch de.Name {
		case "org.freedesktop.DBus.Error.ServiceUnknown", "org.freedesktop.DBus.Error.NameHasNoOwner":
			return fmt.Errorf("%w: %v", ErrUnsupported, err)
		case "org.freedesktop.DBus.Error.AccessDenied", "org.freedesktop.DBus.Error.AuthFailed":
			return fmt.Errorf("%w: %v", ErrDenied, err)
		}
	}
	return mapBackendErr(err)
}

func (b *linuxBackend) bluezAdapter() (bluezAdapterInfo, error) {
	bus, err := b.systemBus()
	if err != nil {
		return bluezAdapterInfo{}, err
	}
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := bus.Object("org.bluez", "/").Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return bluezAdapterInfo{}, mapBlueZErr(err)
	}
	paths := make([]dbus.ObjectPath, 0, len(objects))
	for path, ifaces := range objects {
		if _, ok := ifaces["org.bluez.Adapter1"]; ok {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	if len(paths) == 0 {
		return bluezAdapterInfo{}, ErrUnsupported
	}
	path := paths[0]
	if preferred := dbus.ObjectPath("/org/bluez/" + b.adapterIDValue()); slices.Contains(paths, preferred) {
		path = preferred
	}
	ifaces := objects[path]
	info := bluezAdapterInfo{path: path}
	if props, ok := ifaces["org.bluez.Adapter1"]; ok {
		if powered, ok := props["Powered"].Value().(bool); ok {
			info.powered = powered
		}
	}
	_, info.leAdvertising = ifaces["org.bluez.LEAdvertisingManager1"]
	_, info.gattManager = ifaces["org.bluez.GattManager1"]
	if !info.leAdvertising || !info.gattManager {
		// Some BlueZ builds expose the manager interfaces only when queried
		// directly through Properties.Get.
		obj := bus.Object("org.bluez", path)
		if !info.leAdvertising {
			if err := obj.Call("org.freedesktop.DBus.Properties.Get",
				0, "org.bluez.LEAdvertisingManager1", "SupportedInstances").Err; err == nil {
				info.leAdvertising = true
			}
		}
		if !info.gattManager {
			if err := obj.Call("org.freedesktop.DBus.Properties.Get",
				0, "org.bluez.GattManager1", "SupportedOptions").Err; err == nil {
				info.gattManager = true
			}
		}
	}
	return info, nil
}

// Advertising over BlueZ D-Bus is implemented directly rather than through
// tinygo.org/x/bluetooth because the Linux tinygo backend hardcodes
// broadcast advertisements and cannot create connectable ones.

type linuxAdv struct {
	b           *linuxBackend
	id          uint64
	path        dbus.ObjectPath
	bus         *dbus.Conn
	opts        AdvertiseOptions
	onEnded     func(error)
	adapterPath dbus.ObjectPath
	done        chan struct{}
	closeOnce   sync.Once
	setupDone   chan struct{}

	mu         sync.Mutex
	closed     bool
	cleaned    bool
	stopping   bool
	registered bool
}

func (a *linuxAdv) Release() *dbus.Error {
	a.mu.Lock()
	a.registered = false
	a.mu.Unlock()
	a.cleanup(true, nil)
	return nil
}

func (a *linuxAdv) closeDone() {
	a.closeOnce.Do(func() { close(a.done) })
}

func (a *linuxAdv) unexport() {
	if a.bus == nil {
		return
	}
	_ = a.bus.Export(nil, a.path, "org.bluez.LEAdvertisement1")
	_ = a.bus.Export(nil, a.path, "org.freedesktop.DBus.Properties")
}

func (a *linuxAdv) cleanup(notify bool, err error) {
	a.mu.Lock()
	if a.cleaned {
		a.mu.Unlock()
		return
	}
	a.cleaned = true
	a.closed = true
	reg := a.registered
	a.registered = false
	bus := a.bus
	stopping := a.stopping
	cb := a.onEnded
	a.mu.Unlock()
	a.closeDone()
	if reg && bus != nil {
		_ = bus.Object("org.bluez", a.adapterPath).Call(
			"org.bluez.LEAdvertisingManager1.UnregisterAdvertisement", 0, a.path).Err
	}
	a.unexport()
	a.b.mu.Lock()
	delete(a.b.ads, a.id)
	a.b.mu.Unlock()
	if notify && !stopping && cb != nil {
		cb(err)
	}
}

func (a *linuxAdv) stop() {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return
	}
	a.closed = true
	a.stopping = true
	a.mu.Unlock()
	a.closeDone()
	go func() {
		<-a.setupDone
		a.cleanup(false, nil)
	}()
}

func (b *linuxBackend) startAdvertising(opts AdvertiseOptions, onEnded func(error)) (func() error, error) {
	id := b.nextID.Add(1)
	path := dbus.ObjectPath(fmt.Sprintf("/org/nsgo/ble/advertisement%d", id))
	a := &linuxAdv{
		b:         b,
		id:        id,
		path:      path,
		opts:      opts,
		onEnded:   onEnded,
		done:      make(chan struct{}),
		setupDone: make(chan struct{}),
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	b.ads[id] = a
	b.mu.Unlock()
	go func() {
		defer close(a.setupDone)
		info, err := b.bluezAdapter()
		if err != nil {
			a.failSetup(err)
			return
		}
		if !info.powered {
			a.failSetup(ErrPoweredOff)
			return
		}
		if !info.leAdvertising {
			a.failSetup(ErrUnsupported)
			return
		}
		bus, err := b.systemBus()
		if err != nil {
			a.failSetup(err)
			return
		}
		a.mu.Lock()
		if a.closed {
			a.mu.Unlock()
			a.cleanup(false, nil)
			return
		}
		a.bus = bus
		a.adapterPath = info.path
		a.mu.Unlock()
		if err := a.export(); err != nil {
			a.failSetup(err)
			return
		}
		a.mu.Lock()
		if a.closed {
			a.mu.Unlock()
			a.unexport()
			a.finishMap()
			return
		}
		a.mu.Unlock()
		call := bus.Object("org.bluez", info.path).Call(
			"org.bluez.LEAdvertisingManager1.RegisterAdvertisement", 0, a.path, map[string]dbus.Variant{})
		if call.Err != nil {
			a.mu.Lock()
			stopping := a.stopping
			a.mu.Unlock()
			if stopping {
				a.cleanup(false, nil)
			} else {
				a.cleanup(true, mapBlueZErr(call.Err))
			}
			return
		}
		a.mu.Lock()
		if a.closed {
			a.mu.Unlock()
			_ = bus.Object("org.bluez", info.path).Call(
				"org.bluez.LEAdvertisingManager1.UnregisterAdvertisement", 0, a.path).Err
			a.cleanup(false, nil)
			return
		}
		a.registered = true
		a.mu.Unlock()
		if opts.Timeout > 0 {
			timer := time.NewTimer(opts.Timeout)
			defer timer.Stop()
			select {
			case <-a.done:
			case <-timer.C:
				a.cleanup(true, nil)
			}
		} else {
			<-a.done
		}
	}()
	return func() error { a.stop(); return nil }, nil
}

func (a *linuxAdv) finishMap() {
	a.b.mu.Lock()
	delete(a.b.ads, a.id)
	a.b.mu.Unlock()
}

func (a *linuxAdv) failSetup(err error) {
	a.cleanup(true, err)
}

func (a *linuxAdv) export() error {
	serviceUUIDs := make([]string, 0, len(a.opts.ServiceUUIDs))
	for _, u := range a.opts.ServiceUUIDs {
		serviceUUIDs = append(serviceUUIDs, u.String())
	}
	mfr := map[uint16]any{}
	for _, m := range a.opts.ManufacturerData {
		mfr[m.CompanyID] = bytes.Clone(m.Data)
	}
	adType := "broadcast"
	if a.opts.Connectable {
		adType = "peripheral"
	}
	props := map[string]*prop.Prop{
		"Type":             {Value: adType},
		"ServiceUUIDs":     {Value: serviceUUIDs},
		"ManufacturerData": {Value: mfr},
		"LocalName":        {Value: a.opts.Name},
		"Timeout":          {Value: uint16(0)},
	}
	if a.opts.Connectable {
		// Make connectable advertisements discoverable (LE General
		// Discoverable Mode) even when the adapter itself is not
		// discoverable, so phones list the peripheral.
		props["Discoverable"] = &prop.Prop{Value: true}
	}
	spec := prop.Map{"org.bluez.LEAdvertisement1": props}
	if _, err := prop.Export(a.bus, a.path, spec); err != nil {
		return mapBlueZErr(err)
	}
	if err := a.bus.Export(a, a.path, "org.bluez.LEAdvertisement1"); err != nil {
		return mapBlueZErr(err)
	}
	return nil
}

// GATT server over BlueZ D-Bus, using dynamic ReadValue/WriteValue callbacks.
type linuxServer struct {
	b       *linuxBackend
	id      uint64
	path    dbus.ObjectPath
	bus     *dbus.Conn
	info    bluezAdapterInfo
	onReady func(error)

	mu           sync.Mutex
	closed       bool
	registered   bool
	cleaned      bool
	ready        chan struct{}
	chars        map[uint64]*linuxServerChar
	servicePaths []dbus.ObjectPath
	charPaths    []dbus.ObjectPath

	cleanupOnce sync.Once
}

type linuxServerChar struct {
	srv       *linuxServer
	info      localCharacteristicInfo
	path      dbus.ObjectPath
	props     *prop.Properties
	mu        sync.Mutex
	value     []byte
	notifying bool
}

func (c *linuxServerChar) ReadValue(options map[string]dbus.Variant) ([]byte, *dbus.Error) {
	offset := 0
	if v, ok := options["offset"]; ok {
		offset = int(variantUint16(v, 0))
	}
	mtu := 0
	if v, ok := options["mtu"]; ok {
		mtu = int(variantUint16(v, 0))
	}
	if c.info.OnRead != nil {
		data, err := c.info.OnRead(offset, mtu)
		if err != nil {
			return nil, dbus.MakeFailedError(err)
		}
		return bytes.Clone(data), nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Clone(c.value), nil
}

func (c *linuxServerChar) WriteValue(value []byte, options map[string]dbus.Variant) *dbus.Error {
	offset := 0
	if v, ok := options["offset"]; ok {
		offset = int(variantUint16(v, 0))
	}
	response := true
	if v, ok := options["type"].Value().(string); ok && v == "command" {
		response = false
	}
	if c.info.OnWrite != nil {
		if err := c.info.OnWrite(bytes.Clone(value), offset, response); err != nil {
			return dbus.MakeFailedError(err)
		}
	}
	c.mu.Lock()
	c.value = bytes.Clone(value)
	c.mu.Unlock()
	return nil
}

func (c *linuxServerChar) StartNotify() *dbus.Error {
	if c.info.Properties&(PropertyNotify|PropertyIndicate) == 0 {
		return dbus.MakeFailedError(ErrNotAllowed)
	}
	c.mu.Lock()
	c.notifying = true
	c.mu.Unlock()
	return nil
}

func (c *linuxServerChar) StopNotify() *dbus.Error {
	c.mu.Lock()
	c.notifying = false
	c.mu.Unlock()
	return nil
}

type linuxObjectManager struct {
	objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
}

func (om *linuxObjectManager) GetManagedObjects() (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, *dbus.Error) {
	out := make(map[dbus.ObjectPath]map[string]map[string]dbus.Variant, len(om.objects))
	for path, ifaces := range om.objects {
		obj := make(map[string]map[string]dbus.Variant, len(ifaces))
		for iface, props := range ifaces {
			copied := make(map[string]dbus.Variant, len(props))
			maps.Copy(copied, props)
			obj[iface] = copied
		}
		out[path] = obj
	}
	return out, nil
}

func propertiesFlags(p Properties) []string {
	var flags []string
	if p&PropertyBroadcast != 0 {
		flags = append(flags, "broadcast")
	}
	if p&PropertyRead != 0 {
		flags = append(flags, "read")
	}
	if p&PropertyWriteWithoutResponse != 0 {
		flags = append(flags, "write-without-response")
	}
	if p&PropertyWrite != 0 {
		flags = append(flags, "write")
	}
	if p&PropertyNotify != 0 {
		flags = append(flags, "notify")
	}
	if p&PropertyIndicate != 0 {
		flags = append(flags, "indicate")
	}
	if p&PropertyAuthenticatedSignedWrites != 0 {
		flags = append(flags, "authenticated-signed-writes")
	}
	if p&PropertyExtendedProperties != 0 {
		flags = append(flags, "extended-properties")
	}
	return flags
}

func (s *linuxServer) unexport() {
	s.cleanupOnce.Do(func() {
		if s.bus == nil {
			return
		}
		for _, p := range s.charPaths {
			_ = s.bus.Export(nil, p, "org.bluez.GattCharacteristic1")
			_ = s.bus.Export(nil, p, "org.freedesktop.DBus.Properties")
		}
		for _, p := range s.servicePaths {
			_ = s.bus.Export(nil, p, "org.freedesktop.DBus.Properties")
		}
		_ = s.bus.Export(nil, s.path, "org.freedesktop.DBus.ObjectManager")
	})
}

func (b *linuxBackend) startServer(services []localServiceInfo, onReady func(error)) (uint64, func() error, error) {
	id := b.nextID.Add(1)
	s := &linuxServer{
		b:       b,
		id:      id,
		path:    dbus.ObjectPath(fmt.Sprintf("/org/nsgo/ble/app%d", id)),
		onReady: onReady,
		ready:   make(chan struct{}),
		chars:   map[uint64]*linuxServerChar{},
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, nil, ErrClosed
	}
	b.servers[id] = s
	b.mu.Unlock()
	go s.setup(services)
	return id, func() error { go s.stop(); return nil }, nil
}

func (s *linuxServer) failSetup(err error) {
	if err := err; err != nil {
		s.mu.Lock()
		s.closed = true
		s.mu.Unlock()
	}
	s.unexport()
	s.b.mu.Lock()
	delete(s.b.servers, s.id)
	s.b.mu.Unlock()
	if s.onReady != nil {
		s.onReady(err)
	}
}

func (s *linuxServer) setup(services []localServiceInfo) {
	defer close(s.ready)
	info, err := s.b.bluezAdapter()
	if err != nil {
		s.failSetup(err)
		return
	}
	if !info.powered {
		s.failSetup(ErrPoweredOff)
		return
	}
	if !info.gattManager {
		s.failSetup(ErrUnsupported)
		return
	}
	bus, err := s.b.systemBus()
	if err != nil {
		s.failSetup(err)
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		s.b.mu.Lock()
		delete(s.b.servers, s.id)
		s.b.mu.Unlock()
		return
	}
	s.bus = bus
	s.info = info
	s.mu.Unlock()
	om := &linuxObjectManager{objects: map[dbus.ObjectPath]map[string]map[string]dbus.Variant{}}
	for si, svc := range services {
		svcPath := dbus.ObjectPath(fmt.Sprintf("%s/service%d", s.path, si))
		s.servicePaths = append(s.servicePaths, svcPath)
		svcProps := map[string]map[string]*prop.Prop{
			"org.bluez.GattService1": {
				"UUID":    {Value: svc.UUID.String()},
				"Primary": {Value: svc.Primary},
			},
		}
		if _, err := prop.Export(bus, svcPath, svcProps); err != nil {
			s.failSetup(mapBlueZErr(err))
			return
		}
		om.objects[svcPath] = map[string]map[string]dbus.Variant{
			"org.bluez.GattService1": {
				"UUID":    dbus.MakeVariant(svc.UUID.String()),
				"Primary": dbus.MakeVariant(svc.Primary),
			},
		}
		for ci, chInfo := range svc.Characteristics {
			charPath := dbus.ObjectPath(fmt.Sprintf("%s/char%d", svcPath, ci))
			s.charPaths = append(s.charPaths, charPath)
			ch := &linuxServerChar{srv: s, info: chInfo, path: charPath}
			s.chars[chInfo.Handle] = ch
			flags := propertiesFlags(chInfo.Properties)
			charProps := map[string]map[string]*prop.Prop{
				"org.bluez.GattCharacteristic1": {
					"UUID":    {Value: chInfo.UUID.String()},
					"Service": {Value: svcPath},
					"Flags":   {Value: flags},
					"Value":   {Value: []byte{}, Writable: true, Emit: prop.EmitTrue},
				},
			}
			props, err := prop.Export(bus, charPath, charProps)
			if err != nil {
				s.failSetup(mapBlueZErr(err))
				return
			}
			ch.props = props
			if err := bus.Export(ch, charPath, "org.bluez.GattCharacteristic1"); err != nil {
				s.failSetup(mapBlueZErr(err))
				return
			}
			om.objects[charPath] = map[string]map[string]dbus.Variant{
				"org.bluez.GattCharacteristic1": {
					"UUID":    dbus.MakeVariant(chInfo.UUID.String()),
					"Service": dbus.MakeVariant(svcPath),
					"Flags":   dbus.MakeVariant(flags),
					"Value":   dbus.MakeVariant([]byte{}),
				},
			}
		}
	}
	if err := bus.Export(om, s.path, "org.freedesktop.DBus.ObjectManager"); err != nil {
		s.failSetup(mapBlueZErr(err))
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		s.unexport()
		s.b.mu.Lock()
		delete(s.b.servers, s.id)
		s.b.mu.Unlock()
		return
	}
	s.mu.Unlock()
	call := bus.Object("org.bluez", info.path).Call(
		"org.bluez.GattManager1.RegisterApplication", 0, s.path, map[string]dbus.Variant{})
	if call.Err != nil {
		s.mu.Lock()
		s.closed = true
		s.mu.Unlock()
		s.unexport()
		s.b.mu.Lock()
		delete(s.b.servers, s.id)
		s.b.mu.Unlock()
		if s.onReady != nil {
			s.onReady(mapBlueZErr(call.Err))
		}
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		_ = bus.Object("org.bluez", info.path).Call(
			"org.bluez.GattManager1.UnregisterApplication", 0, s.path).Err
		s.unexport()
		s.b.mu.Lock()
		delete(s.b.servers, s.id)
		s.b.mu.Unlock()
		return
	}
	s.registered = true
	s.mu.Unlock()
	if s.onReady != nil {
		s.onReady(nil)
	}
}

func (s *linuxServer) stop() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	<-s.ready
	s.mu.Lock()
	if s.cleaned {
		s.mu.Unlock()
		return
	}
	registered := s.registered
	s.registered = false
	bus := s.bus
	info := s.info
	path := s.path
	s.cleaned = true
	s.mu.Unlock()
	if registered && bus != nil {
		_ = bus.Object("org.bluez", info.path).Call(
			"org.bluez.GattManager1.UnregisterApplication", 0, path).Err
	}
	s.unexport()
	s.b.mu.Lock()
	delete(s.b.servers, s.id)
	s.b.mu.Unlock()
}

func (b *linuxBackend) notify(server, characteristic uint64, data []byte) error {
	b.mu.Lock()
	s := b.servers[server]
	b.mu.Unlock()
	if s == nil {
		return ErrClosed
	}
	s.mu.Lock()
	closed := s.closed
	registered := s.registered
	ch := s.chars[characteristic]
	s.mu.Unlock()
	if closed || !registered {
		return ErrClosed
	}
	if ch == nil {
		return ErrNotFound
	}
	if ch.info.Properties&(PropertyNotify|PropertyIndicate) == 0 {
		return ErrNotAllowed
	}
	payload := bytes.Clone(data)
	go func() {
		ch.mu.Lock()
		ch.value = bytes.Clone(payload)
		ch.mu.Unlock()
		if ch.props != nil {
			_ = ch.props.Set("org.bluez.GattCharacteristic1", "Value", dbus.MakeVariant(payload))
		}
	}()
	return nil
}
