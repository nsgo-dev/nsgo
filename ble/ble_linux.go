//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

type linuxBackend struct {
	scanMu     sync.Mutex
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

func isClassicDevice(props map[string]dbus.Variant) bool {
	if _, ok := props["Class"]; ok {
		return true
	}
	return false
}

func scanDiscoveryFilter(transport Transport) string {
	switch transport {
	case TransportClassic:
		return "bredr"
	case TransportAll:
		return "auto"
	default:
		return "le"
	}
}

func scanResultTransport(transport Transport, props map[string]dbus.Variant, connected, initial bool) (Transport, bool) {
	classic := isClassicDevice(props)
	switch transport {
	case TransportLE:
		if initial && (!connected || classic) {
			return 0, false
		}
		return TransportLE, true
	case TransportClassic:
		if !classic {
			return 0, false
		}
		return TransportClassic, true
	case TransportAll:
		// Classic wins for devices BlueZ reports with a Class; otherwise LE
		// handles the result.
		if classic {
			return TransportClassic, true
		}
		if initial && !connected {
			return 0, false
		}
		return TransportLE, true
	default:
		return 0, false
	}
}

type linuxScan struct {
	b         *linuxBackend
	transport Transport
	done      chan struct{}
	once      sync.Once
	mu        sync.Mutex
	stopped   bool
}

func (s *linuxScan) stop() {
	s.once.Do(func() {
		s.mu.Lock()
		s.stopped = true
		s.mu.Unlock()
		close(s.done)
	})
}

func (s *linuxScan) isStopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopped
}

func bluezScanResult(transport Transport, props map[string]dbus.Variant) (ScanResult, bool) {
	mac, ok := props["Address"].Value().(string)
	if !ok || mac == "" {
		return ScanResult{}, false
	}
	name := ""
	if s, ok := props["Name"].Value().(string); ok {
		name = s
	}
	if name == "" {
		if s, ok := props["Alias"].Value().(string); ok {
			name = s
		}
	}
	rssi := 0
	switch v := props["RSSI"].Value().(type) {
	case int16:
		rssi = int(v)
	case int32:
		rssi = int(v)
	case int64:
		rssi = int(v)
	}
	var serviceUUIDs []UUID
	if list, ok := props["UUIDs"].Value().([]string); ok {
		for _, s := range list {
			if u, err := ParseUUID(s); err == nil {
				serviceUUIDs = append(serviceUUIDs, u)
			}
		}
	}
	var manufacturerData []ManufacturerData
	if md, ok := props["ManufacturerData"].Value().(map[uint16]dbus.Variant); ok {
		for id, v := range md {
			if data, ok := v.Value().([]byte); ok {
				manufacturerData = append(manufacturerData, ManufacturerData{
					CompanyID: id,
					Data:      append([]byte(nil), data...),
				})
			}
		}
	}
	connectable := true
	connectableKnown := false
	if v, ok := props["Connectable"].Value().(bool); ok {
		connectable = v
		connectableKnown = true
	}
	class := uint32(0)
	if v, ok := props["Class"]; ok {
		class = variantUint32(v, 0)
	}
	appearance := uint16(0)
	if v, ok := props["Appearance"]; ok {
		appearance = variantUint16(v, 0)
	}
	return ScanResult{
		Transport:        transport,
		Kind:             classifyDevice(class, appearance, serviceUUIDs),
		DeviceID:         encodeDeviceID(mac),
		Name:             name,
		RSSI:             rssi,
		ServiceUUIDs:     serviceUUIDs,
		ManufacturerData: manufacturerData,
		Connectable:      connectable,
		ConnectableKnown: connectableKnown,
	}, true
}

func cloneDeviceProps(props map[string]dbus.Variant) map[string]dbus.Variant {
	out := make(map[string]dbus.Variant, len(props))
	maps.Copy(out, props)
	return out
}

func (b *linuxBackend) startScan(opts ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	s := &linuxScan{b: b, transport: opts.Transport, done: make(chan struct{})}
	go s.run(onResult, onEnded)
	return s.stop, nil
}

func (s *linuxScan) run(onResult func(ScanResult), onEnded func(error)) {
	// BlueZ associates one discovery filter with a bus client. Wait for the previous scan's StopDiscovery before replacing it.
	s.b.scanMu.Lock()
	defer s.b.scanMu.Unlock()
	if s.isStopped() {
		return
	}
	info, err := s.b.bluezAdapter()
	if err != nil {
		onEnded(err)
		return
	}
	if !info.powered {
		onEnded(ErrPoweredOff)
		return
	}
	bus, err := s.b.systemBus()
	if err != nil {
		onEnded(err)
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
			dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
			dbus.WithMatchMember("PropertiesChanged"),
			dbus.WithMatchArg(0, "org.bluez.Device1"),
			dbus.WithMatchPathNamespace("/org/bluez"),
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
	emit := func(props map[string]dbus.Variant, initial bool) {
		connected, _ := props["Connected"].Value().(bool)
		transport, ok := scanResultTransport(s.transport, props, connected, initial)
		if !ok {
			return
		}
		if res, ok := bluezScanResult(transport, props); ok {
			onResult(res)
		}
	}
	devices := map[dbus.ObjectPath]map[string]dbus.Variant{}
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	if err := bus.Object("org.bluez", "/").Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err == nil {
		prefix := string(info.path) + "/dev_"
		for path, ifaces := range objects {
			if !strings.HasPrefix(string(path), prefix) {
				continue
			}
			props, ok := ifaces["org.bluez.Device1"]
			if !ok {
				continue
			}
			devices[path] = cloneDeviceProps(props)
			emit(props, true)
		}
	}
	if s.isStopped() {
		return
	}
	adapter := bus.Object("org.bluez", info.path)
	if err := adapter.Call("org.bluez.Adapter1.SetDiscoveryFilter", 0,
		map[string]dbus.Variant{"Transport": dbus.MakeVariant(scanDiscoveryFilter(s.transport))}).Err; err != nil {
		onEnded(mapBlueZErr(err))
		return
	}
	if err := adapter.Call("org.bluez.Adapter1.StartDiscovery", 0).Err; err != nil {
		onEnded(mapBlueZErr(err))
		return
	}
	defer func() {
		_ = adapter.Call("org.bluez.Adapter1.StopDiscovery", 0).Err
	}()
	for {
		select {
		case <-s.done:
			onEnded(nil)
			return
		case sig, ok := <-ch:
			if !ok {
				onEnded(ErrDisconnected)
				return
			}
			switch sig.Name {
			case "org.freedesktop.DBus.ObjectManager.InterfacesAdded":
				if len(sig.Body) < 2 {
					continue
				}
				path, _ := sig.Body[0].(dbus.ObjectPath)
				ifaces, _ := sig.Body[1].(map[string]map[string]dbus.Variant)
				props, ok := ifaces["org.bluez.Device1"]
				if !ok || !strings.HasPrefix(string(path), string(info.path)+"/dev_") {
					continue
				}
				devices[path] = cloneDeviceProps(props)
				emit(props, false)
			case "org.freedesktop.DBus.Properties.PropertiesChanged":
				if len(sig.Body) < 2 {
					continue
				}
				iface, _ := sig.Body[0].(string)
				if iface != "org.bluez.Device1" {
					continue
				}
				props, ok := devices[sig.Path]
				if !ok {
					continue
				}
				changes, ok := sig.Body[1].(map[string]dbus.Variant)
				if !ok {
					continue
				}
				maps.Copy(props, changes)
				emit(props, false)
			}
		}
	}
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

// Select the bearer explicitly so dual-mode devices do not try Classic first for LE-only services.
func bearerInterface(transport Transport) string {
	if transport == TransportClassic {
		return "org.bluez.Bearer.BREDR1"
	}
	return "org.bluez.Bearer.LE1"
}

func connectBearer(bus *dbus.Conn, path dbus.ObjectPath, transport Transport, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err := bus.Object("org.bluez", path).CallWithContext(ctx, bearerInterface(transport)+".Connect", 0).Err
	if err == nil {
		return nil
	}
	if ctx.Err() == context.DeadlineExceeded {
		return ErrTimeout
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
		// Until TinyGo takes ownership, an early close or timeout must release the BlueZ bearer directly.
		defer func() {
			if bearer != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = bearer.Object("org.bluez", c.devPath).CallWithContext(ctx, bearerInterface(transport)+".Disconnect", 0).Err
			}
		}()
		if bus, err := b.systemBus(); err == nil {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				c.failConnect(onState, ErrTimeout)
				return
			}
			err := connectBearer(bus, c.devPath, transport, remaining)
			if err == nil || errors.Is(err, ErrTimeout) {
				bearer = bus
			}
			if errors.Is(err, errBearerUnsupported) {
				// BlueZ 5.80-5.84 exposes PreferredBearer instead.
				bearer := "le"
				if transport == TransportClassic {
					bearer = "bredr"
				}
				ctx, cancel := context.WithDeadline(context.Background(), deadline)
				_ = bus.Object("org.bluez", c.devPath).CallWithContext(ctx,
					"org.freedesktop.DBus.Properties.Set", 0,
					"org.bluez.Device1", "PreferredBearer", dbus.MakeVariant(bearer)).Err
				cancel()
			} else if err != nil {
				c.failConnect(onState, err)
				return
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
		remaining := time.Until(deadline)
		if remaining <= 0 {
			c.failConnect(onState, ErrTimeout)
			return
		}
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		connectedCh := make(chan connectResult, 1)
		go func() {
			dev, err := ad.Connect(addr, bluetooth.ConnectionParams{})
			connectedCh <- connectResult{dev: dev, err: err}
		}()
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

// Variant helper for BlueZ integer properties.
func variantUint32(v dbus.Variant, fallback uint32) uint32 {
	switch n := v.Value().(type) {
	case uint32:
		return n
	case int32:
		if n >= 0 {
			return uint32(n)
		}
	case uint16:
		return uint32(n)
	case int16:
		if n >= 0 {
			return uint32(n)
		}
	case uint64:
		return uint32(n)
	case int64:
		if n >= 0 {
			return uint32(n)
		}
	}
	return fallback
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
