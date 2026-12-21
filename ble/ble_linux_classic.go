//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"maps"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

type linuxScan struct {
	b       *linuxBackend
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	stopped bool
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

func isClassicDevice(props map[string]dbus.Variant) bool {
	if _, ok := props["Class"]; ok {
		return true
	}
	return false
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
	return ScanResult{
		Transport:        transport,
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
	s := &linuxScan{b: b, done: make(chan struct{})}
	go s.run(opts.Transport, onResult, onEnded)
	return s.stop, nil
}

func (s *linuxScan) run(transport Transport, onResult func(ScanResult), onEnded func(error)) {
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
	emit := func(props map[string]dbus.Variant) {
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
			connected, _ := props["Connected"].Value().(bool)
			if transport == TransportClassic && isClassicDevice(props) || transport == TransportLE && connected && !isClassicDevice(props) {
				emit(props)
			}
		}
	}
	if s.isStopped() {
		return
	}
	bearer := "le"
	if transport == TransportClassic {
		bearer = "bredr"
	}
	adapter := bus.Object("org.bluez", info.path)
	if err := adapter.Call("org.bluez.Adapter1.SetDiscoveryFilter", 0,
		map[string]dbus.Variant{"Transport": dbus.MakeVariant(bearer)}).Err; err != nil {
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
				if transport == TransportLE || isClassicDevice(props) {
					emit(props)
				}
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
				if transport == TransportLE || isClassicDevice(props) {
					emit(props)
				}
			}
		}
	}
}
