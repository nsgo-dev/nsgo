//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

type linuxBackend struct {
	mu         sync.Mutex
	bus        *dbus.Conn
	adapter    *bluetooth.Adapter
	adapterID  string
	closed     bool
	conns      map[uint64]*linuxConn
	nextID     atomic.Uint64
	nextHandle atomic.Uint64
	ads        map[uint64]*linuxAdv
	servers    map[uint64]*linuxServer
	scanSlot   scanSlot
	agentOnce  sync.Once
	agentErr   error
}

func newPlatformBackend() platformBackend {
	return &linuxBackend{
		conns:    map[uint64]*linuxConn{},
		ads:      map[uint64]*linuxAdv{},
		servers:  map[uint64]*linuxServer{},
		scanSlot: newScanSlot(),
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
			case <-ch:
				report(queryAdapterState(bus))
			case <-ticker.C:
				report(queryAdapterState(bus))
			}
		}
	}()
	return stop
}

func (b *linuxBackend) setPowered(on bool) error {
	info, err := b.bluezAdapter()
	if err != nil {
		return err
	}
	bus, err := b.systemBus()
	if err != nil {
		return err
	}
	if err := bus.Object("org.bluez", info.path).Call(
		"org.freedesktop.DBus.Properties.Set", 0,
		"org.bluez.Adapter1", "Powered", dbus.MakeVariant(on),
	).Err; err != nil {
		return mapBlueZErr(err)
	}
	return nil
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

func waitDiscoveryStopped(bus *dbus.Conn, path dbus.ObjectPath) {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		var discovering bool
		if err := bus.Object("org.bluez", path).Call(
			"org.freedesktop.DBus.Properties.Get", 0,
			"org.bluez.Adapter1", "Discovering").Store(&discovering); err != nil || !discovering {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func stopDiscovery(bus *dbus.Conn, path dbus.ObjectPath) {
	var discovering bool
	if err := bus.Object("org.bluez", path).Call(
		"org.freedesktop.DBus.Properties.Get", 0,
		"org.bluez.Adapter1", "Discovering").Store(&discovering); err == nil && !discovering {
		return
	}
	_ = bus.Object("org.bluez", path).Call("org.bluez.Adapter1.StopDiscovery", 0).Err
	waitDiscoveryStopped(bus, path)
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

func convertUUID(u bluetooth.UUID) UUID {
	return UUID(u.BytesBigEndian())
}

func convertScanResult(res bluetooth.ScanResult) ScanResult {
	out := ScanResult{
		DeviceID:         encodeDeviceID(res.Address.String()),
		Name:             res.LocalName(),
		RSSI:             int(res.RSSI),
		Connectable:      false,
		ConnectableKnown: false,
	}
	for _, u := range res.ServiceUUIDs() {
		out.ServiceUUIDs = append(out.ServiceUUIDs, convertUUID(u))
	}
	for _, m := range res.ManufacturerData() {
		out.ManufacturerData = append(out.ManufacturerData, ManufacturerData{
			CompanyID: m.CompanyID,
			Data:      bytes.Clone(m.Data),
		})
	}
	return out
}

func (b *linuxBackend) startScan(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	if opts.Transport == TransportClassic {
		return b.startClassicScan(onResult, onEnded)
	}
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(stopCh) }) }
	go func() {
		if !b.scanSlot.acquire(stopCh) {
			onEnded(nil)
			return
		}
		defer b.scanSlot.release()
		ad, err := b.tinyAdapter()
		if err != nil {
			onEnded(err)
			return
		}
		select {
		case <-stopCh:
			onEnded(nil)
			return
		default:
		}
		scanDone := make(chan struct{})
		go func() {
			select {
			case <-stopCh:
				for {
					err := ad.StopScan()
					if err == nil {
						return
					}
					if strings.Contains(err.Error(), "there is no scan in progress") {
						select {
						case <-scanDone:
							return
						case <-time.After(5 * time.Millisecond):
							continue
						}
					}
					return
				}
			case <-scanDone:
			}
		}()
		err = ad.Scan(func(_ *bluetooth.Adapter, res bluetooth.ScanResult) {
			onResult(convertScanResult(res))
		})
		close(scanDone)
		if bus, berr := b.systemBus(); berr == nil {
			waitDiscoveryStopped(bus, dbus.ObjectPath("/org/bluez/"+b.adapterIDValue()))
		}
		onEnded(mapBackendErr(err))
	}()
	return stop, nil
}

func boolProp(props map[string]dbus.Variant, key string) bool {
	v, ok := props[key]
	if !ok {
		return false
	}
	b, _ := v.Value().(bool)
	return b
}

func stringProp(props map[string]dbus.Variant, key string) string {
	v, ok := props[key]
	if !ok {
		return ""
	}
	s, _ := v.Value().(string)
	return s
}

func uint32Prop(props map[string]dbus.Variant, key string) uint32 {
	v, ok := props[key]
	if !ok {
		return 0
	}
	switch x := v.Value().(type) {
	case uint32:
		return x
	case int32:
		return uint32(x)
	case int16:
		return uint32(x)
	case uint16:
		return uint32(x)
	default:
		return 0
	}
}

func uint16Prop(props map[string]dbus.Variant, key string) uint16 {
	v, ok := props[key]
	if !ok {
		return 0
	}
	switch x := v.Value().(type) {
	case uint16:
		return x
	case int16:
		return uint16(x)
	case uint32:
		return uint16(x)
	case int32:
		return uint16(x)
	default:
		return 0
	}
}

func intProp(props map[string]dbus.Variant, key string) int {
	v, ok := props[key]
	if !ok {
		return 0
	}
	switch x := v.Value().(type) {
	case int16:
		return int(x)
	case int32:
		return int(x)
	case int64:
		return int(x)
	default:
		return 0
	}
}

func linuxKnownDevice(props map[string]dbus.Variant) (Device, bool) {
	mac := stringProp(props, "Address")
	if mac == "" {
		return Device{}, false
	}
	connected := boolProp(props, "Connected")
	paired := boolProp(props, "Paired")
	bonded := boolProp(props, "Bonded")
	trusted := boolProp(props, "Trusted")
	if !connected && !paired && !bonded && !trusted {
		return Device{}, false
	}
	name := stringProp(props, "Name")
	if name == "" {
		name = stringProp(props, "Alias")
	}
	transport := TransportLE
	if _, ok := props["Class"]; ok {
		transport = TransportClassic
	}
	serviceUUIDs := deviceServiceUUIDs(props)
	manufacturerData := deviceManufacturerData(props)
	class := uint32Prop(props, "Class")
	appearance := uint16Prop(props, "Appearance")
	kind := classifyDevice(transport, class, appearance, serviceUUIDs)
	return Device{
		DeviceID:         encodeDeviceID(mac),
		Name:             name,
		Transport:        transport,
		Connected:        connected,
		Paired:           paired,
		Bonded:           bonded,
		Trusted:          trusted,
		RSSI:             intProp(props, "RSSI"),
		ServiceUUIDs:     serviceUUIDs,
		ManufacturerData: manufacturerData,
		Kind:             kind,
		KindIcon:         kind.Icon(),
	}, true
}

func deviceServiceUUIDs(props map[string]dbus.Variant) []UUID {
	var serviceUUIDs []UUID
	if raw, ok := props["UUIDs"]; ok {
		if list, ok := raw.Value().([]string); ok {
			for _, value := range list {
				if uuid, err := ParseUUID(value); err == nil {
					serviceUUIDs = append(serviceUUIDs, uuid)
				}
			}
		}
	}
	return serviceUUIDs
}

func deviceManufacturerData(props map[string]dbus.Variant) []ManufacturerData {
	var manufacturerData []ManufacturerData
	if raw, ok := props["ManufacturerData"]; ok {
		if values, ok := raw.Value().(map[uint16]dbus.Variant); ok {
			for companyID, variant := range values {
				data, _ := variant.Value().([]byte)
				manufacturerData = append(manufacturerData, ManufacturerData{
					CompanyID: companyID,
					Data:      bytes.Clone(data),
				})
			}
		}
	}
	return manufacturerData
}

func devicePropsChanged(changes map[string]dbus.Variant) bool {
	for _, key := range []string{"Connected", "Paired", "Bonded", "Trusted", "Name", "Alias", "Class", "Appearance", "Address", "UUIDs", "ManufacturerData"} {
		if _, ok := changes[key]; ok {
			return true
		}
	}
	return false
}

func (b *linuxBackend) watchDevices(fn func()) func() {
	done := make(chan struct{})
	var once sync.Once
	stop := func() { once.Do(func() { close(done) }) }
	go func() {
		bus, err := b.systemBus()
		if err != nil {
			return
		}
		ch := make(chan *dbus.Signal, 64)
		bus.Signal(ch)
		defer bus.RemoveSignal(ch)
		matches := [][]dbus.MatchOption{
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.ObjectManager"),
				dbus.WithMatchMember("InterfacesAdded"),
				dbus.WithMatchPathNamespace("/org/bluez"),
			},
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.ObjectManager"),
				dbus.WithMatchMember("InterfacesRemoved"),
				dbus.WithMatchPathNamespace("/org/bluez"),
			},
			{
				dbus.WithMatchSender("org.bluez"),
				dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
				dbus.WithMatchMember("PropertiesChanged"),
				dbus.WithMatchArg(0, "org.bluez.Device1"),
				dbus.WithMatchPathNamespace("/org/bluez"),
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
		for {
			select {
			case <-done:
				return
			case sig := <-ch:
				if sig == nil {
					continue
				}
				if sig.Name == "org.freedesktop.DBus.Properties.PropertiesChanged" && len(sig.Body) >= 2 {
					changes, ok := sig.Body[1].(map[string]dbus.Variant)
					if ok && !devicePropsChanged(changes) {
						continue
					}
				}
				select {
				case <-done:
					return
				default:
					fn()
				}
			}
		}
	}()
	return stop
}

func (b *linuxBackend) listDevices() ([]Device, error) {
	info, err := b.bluezAdapter()
	if err != nil {
		return nil, err
	}
	bus, err := b.systemBus()
	if err != nil {
		return nil, err
	}
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := bus.Object("org.bluez", "/").Call(
		"org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return nil, mapBlueZErr(err)
	}
	prefix := string(info.path) + "/dev_"
	var out []Device
	for path, ifaces := range objects {
		if !strings.HasPrefix(string(path), prefix) {
			continue
		}
		props, ok := ifaces["org.bluez.Device1"]
		if !ok {
			continue
		}
		if dev, ok := linuxKnownDevice(props); ok {
			out = append(out, dev)
		}
	}
	sortDevices(out)
	return out, nil
}
