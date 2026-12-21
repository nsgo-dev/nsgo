//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var linuxNetwork struct {
	once      sync.Once
	bound     bool
	notify    uintptr
	next      atomic.Uintptr
	observers sync.Map
}

func bindLinuxNetwork() bool {
	linuxNetwork.once.Do(func() {
		linuxNetwork.bound = loadLinuxNetwork()
	})
	return linuxNetwork.bound
}

func loadLinuxNetwork() bool {
	for name, into := range map[string]*uintptr{
		"g_network_monitor_get_default":           &ffi.Sym.GNetworkMonitorGetDefault,
		"g_network_monitor_get_network_available": &ffi.Sym.GNetworkMonitorGetNetworkAvailable,
		"g_network_monitor_get_network_metered":   &ffi.Sym.GNetworkMonitorGetNetworkMetered,
	} {
		symbol, err := purego.Dlsym(gioLib, name)
		if err != nil {
			return false
		}
		*into = symbol
	}
	linuxNetwork.notify = ffi.LinuxNetworkChanged(linuxNetworkChanged)
	return true
}

func linuxNetworkChanged(monitor, _, id uintptr) {
	if callback, ok := linuxNetwork.observers.Load(id); ok {
		callback.(func(driver.Network))(linuxNetworkState(monitor))
	}
}

func linuxNetworkState(monitor uintptr) driver.Network {
	online := ffi.GNetworkMonitorGetNetworkAvailable(monitor) != 0
	return driver.Network{Online: online, Expensive: online && ffi.GNetworkMonitorGetNetworkMetered(monitor) != 0}
}

type networkWatcher struct{}

func (networkWatcher) WatchNetwork(changed func(driver.Network)) (driver.Network, func()) {
	if !bindLinuxNetwork() {
		return driver.Network{Online: true}, nil
	}
	monitor := ffi.GNetworkMonitorGetDefault()
	if monitor == 0 {
		return driver.Network{Online: true}, nil
	}
	id := linuxNetwork.next.Add(1)
	linuxNetwork.observers.Store(id, changed)
	available := gSignalConnect(monitor, "notify::network-available", linuxNetwork.notify, id)
	metered := gSignalConnect(monitor, "notify::network-metered", linuxNetwork.notify, id)
	return linuxNetworkState(monitor), func() {
		linuxNetwork.observers.Delete(id)
		gSignalHandlerDisconnect(monitor, available)
		gSignalHandlerDisconnect(monitor, metered)
	}
}
