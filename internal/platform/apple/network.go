//go:build darwin || ios

package apple

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var networkAPI struct {
	once      sync.Once
	available bool
}

func bindNetwork() bool {
	networkAPI.once.Do(func() {
		networkAPI.available = loadNetworkAPI()
	})
	return networkAPI.available
}

func loadNetworkAPI() bool {
	return ffi.LoadSystem() && ffi.LoadNetwork() && ffi.HasNwPathMonitorCreate() && ffi.HasNwPathMonitorSetQueue() &&
		ffi.HasNwPathMonitorSetUpdateHandler() && ffi.HasNwPathMonitorStart() && ffi.HasNwPathMonitorCancel() &&
		ffi.HasNwRelease() && ffi.HasNwPathGetStatus() && ffi.HasNwPathIsExpensive()
}

// NetworkWatcher supplies the system's default Network.framework path.
type NetworkWatcher struct{}

// WatchNetwork reads and follows the current default path.
func (NetworkWatcher) WatchNetwork(changed func(driver.Network)) (driver.Network, func()) {
	initial := driver.Network{Online: true}
	if !bindNetwork() {
		return initial, nil
	}
	monitor := ffi.NwPathMonitorCreate()
	if monitor == 0 {
		return initial, nil
	}
	queue := ffi.DispatchQueueCreate("org.nsgo.network", 0)
	if queue == 0 {
		ffi.NwRelease(monitor)
		return initial, nil
	}
	first := make(chan driver.Network, 1)
	handler := objcblock.New(func(_ objc.Block, path uintptr) {
		const satisfied = 1 // nw_path_status_satisfied
		online := ffi.NwPathGetStatus(path) == satisfied
		value := driver.Network{Online: online, Expensive: online && ffi.NwPathIsExpensive(path)}
		select {
		case first <- value:
		default:
		}
		changed(value)
	})
	ffi.NwPathMonitorSetQueue(monitor, queue)
	ffi.NwPathMonitorSetUpdateHandler(monitor, handler)
	ffi.BlockRelease(handler)
	ffi.NwPathMonitorStart(monitor)
	// Network.framework sends its first path asynchronously. The graph
	// can read it before building the first view under normal conditions.
	select {
	case initial = <-first:
	case <-time.After(250 * time.Millisecond):
	}
	return initial, func() {
		ffi.NwPathMonitorCancel(monitor)
		ffi.NwRelease(monitor)
		ffi.DispatchRelease(queue)
	}
}
