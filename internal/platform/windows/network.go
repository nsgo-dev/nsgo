//go:build windows

package windows

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

var windowsNetworkAPI struct {
	once     sync.Once
	callback uintptr
}

var (
	networkObservers    sync.Map
	nextNetworkObserver atomic.Uintptr
)

func networkInterfaceChanged(id, _, _ uintptr) uintptr {
	if value, ok := networkObservers.Load(id); ok {
		select {
		case value.(chan struct{}) <- struct{}{}:
		default:
		}
	}
	return 0
}

type networkWatcher struct{}

func (networkWatcher) WatchNetwork(changed func(driver.Network)) (driver.Network, func()) {
	first := make(chan driver.Network, 1)
	done := make(chan struct{})
	go runNetworkMonitor(first, done, changed)
	initial := driver.Network{Online: true}
	select {
	case initial = <-first:
	case <-time.After(250 * time.Millisecond):
	}
	return initial, func() { close(done) }
}

func runNetworkMonitor(first chan<- driver.Network, done <-chan struct{}, changed func(driver.Network)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	windowsNetworkAPI.once.Do(func() {
		windowsNetworkAPI.callback = ffi.NetworkInterfaceChanged(networkInterfaceChanged)
	})
	const multithreaded = 0
	hr := ffi.CoInitializeEx(0, multithreaded)
	if failed(hr) {
		first <- driver.Network{Online: true}
		return
	}
	defer ffi.CoUninitialize()
	clsid := parseGUID("dcb00c01-570f-4a9b-8d69-199fdba5723b")           // CLSID_NetworkListManager
	connectivityIID := parseGUID("dcb00000-570f-4a9b-8d69-199fdba5723b") // IID_INetworkListManager
	costIID := parseGUID("dcb00008-570f-4a9b-8d69-199fdba5723b")         // IID_INetworkCostManager
	const localServer = 4                                                // CLSCTX_LOCAL_SERVER
	var manager *comObject
	hr = ffi.CoCreateInstance(unsafe.Pointer(&clsid), 0, clsctxInprocServer|localServer, unsafe.Pointer(&connectivityIID), unsafe.Pointer(&manager))
	if failed(hr) || manager == nil {
		first <- driver.Network{Online: true}
		return
	}
	defer manager.release()
	cost := manager.query(&costIID)
	defer cost.release()

	updates := make(chan struct{}, 1)
	id := nextNetworkObserver.Add(1)
	networkObservers.Store(id, updates)
	defer networkObservers.Delete(id)
	var notification uintptr
	status := ffi.NotifyIpInterfaceChange(0, windowsNetworkAPI.callback, id, 0, unsafe.Pointer(&notification))
	if status == 0 {
		defer ffi.CancelMibChangeNotify2(notification)
	}
	// Interface notifications arrive immediately. Recheck cost and NLM's
	// Internet validation, which can change on the same interface.
	tick := time.NewTicker(750 * time.Millisecond)
	defer tick.Stop()
	last := windowsNetworkState(manager, cost, driver.Network{Online: true})
	first <- last
	changed(last) // the initial query may have finished after the caller's timeout
	for {
		select {
		case <-done:
			return
		case <-updates:
		case <-tick.C:
		}
		if value := windowsNetworkState(manager, cost, last); value != last {
			last = value
			changed(value)
		}
	}
}

func windowsNetworkState(manager, cost *comObject, previous driver.Network) driver.Network {
	const internet = 0x40 | 0x400 // NLM_CONNECTIVITY_IPV4_INTERNET, NLM_CONNECTIVITY_IPV6_INTERNET
	var flags uint32
	if failed(ffi.GetConnectivity(manager.ptr(), &flags)) {
		return previous
	}
	online := flags&internet != 0
	if !online || cost == nil {
		return driver.Network{Online: online}
	}
	const expensive = 0x2 | 0x4 | 0x10000 | 0x40000 | 0x80000
	var amount uint32
	if failed(ffi.GetCost(cost.ptr(), &amount, 0)) {
		return driver.Network{Online: true}
	}
	return driver.Network{Online: true, Expensive: amount&expensive != 0}
}
