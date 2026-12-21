//go:build linux && !android && !nsgoandroidhost && !nsgotui

package ble

import (
	"maps"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

type linuxClassicScan struct {
	b       *linuxBackend
	all     bool
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	stopped bool
}

func (s *linuxClassicScan) stop() {
	s.once.Do(func() {
		s.mu.Lock()
		s.stopped = true
		s.mu.Unlock()
		close(s.done)
	})
}

func (s *linuxClassicScan) isStopped() bool {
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

func classicScanResult(props map[string]dbus.Variant) (ScanResult, bool) {
	return linuxScanResult(props, TransportClassic)
}

func linuxScanResult(props map[string]dbus.Variant, transport Transport) (ScanResult, bool) {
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
	connectable := transport == TransportClassic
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

func hasLEAdvertisingData(props map[string]dbus.Variant) bool {
	for _, key := range []string{"ManufacturerData", "ServiceData", "AdvertisingFlags"} {
		v, ok := props[key]
		if !ok || v.Value() == nil {
			continue
		}
		switch x := v.Value().(type) {
		case []byte:
			if len(x) > 0 {
				return true
			}
		case map[uint16]dbus.Variant:
			if len(x) > 0 {
				return true
			}
		case map[string]dbus.Variant:
			if len(x) > 0 {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func cloneDeviceProps(props map[string]dbus.Variant) map[string]dbus.Variant {
	out := make(map[string]dbus.Variant, len(props))
	maps.Copy(out, props)
	return out
}

func (b *linuxBackend) startClassicScan(onResult func(ScanResult), onEnded func(error)) (func(), error) {
	s := &linuxClassicScan{b: b, done: make(chan struct{})}
	go s.run(onResult, onEnded)
	return s.stop, nil
}

func (b *linuxBackend) startScanAll(_ ScanOptions, onResult func(ScanResult), onEnded func(error)) (func(), error) {
	s := &linuxClassicScan{b: b, all: true, done: make(chan struct{})}
	go s.run(onResult, onEnded)
	return s.stop, nil
}

func (s *linuxClassicScan) run(onResult func(ScanResult), onEnded func(error)) {
	if !s.b.scanSlot.acquire(s.done) {
		onEnded(nil)
		return
	}
	defer s.b.scanSlot.release()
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
		if isClassicDevice(props) {
			if res, ok := linuxScanResult(props, TransportClassic); ok {
				onResult(res)
			}
			if s.all && hasLEAdvertisingData(props) {
				if res, ok := linuxScanResult(props, TransportLE); ok {
					onResult(res)
				}
			}
			return
		}
		if s.all {
			if res, ok := linuxScanResult(props, TransportLE); ok {
				onResult(res)
			}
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
			if s.all || isClassicDevice(props) {
				emit(props)
			}
		}
	}
	adapter := bus.Object("org.bluez", info.path)
	filter := map[string]dbus.Variant{"Transport": dbus.MakeVariant("bredr")}
	if s.all {
		filter = map[string]dbus.Variant{"Transport": dbus.MakeVariant("auto")}
	}
	if err := adapter.Call("org.bluez.Adapter1.SetDiscoveryFilter", 0, filter).Err; err != nil {
		onEnded(mapBlueZErr(err))
		return
	}
	if err := adapter.Call("org.bluez.Adapter1.StartDiscovery", 0).Err; err != nil {
		onEnded(mapBlueZErr(err))
		return
	}
	defer stopDiscovery(bus, info.path)
	for {
		select {
		case <-s.done:
			onEnded(nil)
			return
		case sig := <-ch:
			if sig == nil {
				continue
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
				if s.all || isClassicDevice(props) {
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
				if s.all || isClassicDevice(props) {
					emit(props)
				}
			}
		}
	}
}
