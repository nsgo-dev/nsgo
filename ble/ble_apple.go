//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost && !nsgotui

package ble

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const uiUserInterfaceIdiomTV = 2

var (
	selRetain  = objc.RegisterName("retain")
	selRelease = objc.RegisterName("release")
)

func sel(name string) objc.SEL { return objc.RegisterName(name) }

var appleBLE struct {
	once      sync.Once
	supported bool

	autoreleasePush func() uintptr
	autoreleasePop  func(uintptr)
	newQueue        func(string, uintptr) uintptr
	releaseQueue    func(uintptr)

	keyShowPowerAlert   objc.ID
	keyAllowDuplicates  objc.ID
	keyAdvLocalName     objc.ID
	keyAdvServiceUUIDs  objc.ID
	keyAdvManufacturer  objc.ID
	keyAdvIsConnectable objc.ID
	delegateClass       objc.Class
}

func isAppleTV() bool {
	if runtime.GOOS != "ios" {
		return false
	}
	cls := objc.GetClass("UIDevice")
	if cls == 0 {
		return false
	}
	dev := objc.ID(cls).Send(sel("currentDevice"))
	if dev == 0 {
		return false
	}
	return objc.Send[int](dev, sel("userInterfaceIdiom")) == uiUserInterfaceIdiomTV
}

func globalObjCID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func loadAppleBLE() bool {
	appleBLE.once.Do(func() {
		if isAppleTV() {
			return
		}
		if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		cb, err := purego.Dlopen("/System/Library/Frameworks/CoreBluetooth.framework/CoreBluetooth", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		if objc.GetClass("CBCentralManager") == 0 || objc.GetClass("CBPeripheral") == 0 || objc.GetClass("CBUUID") == 0 {
			return
		}

		purego.RegisterLibFunc(&appleBLE.autoreleasePush, purego.RTLD_DEFAULT, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&appleBLE.autoreleasePop, purego.RTLD_DEFAULT, "objc_autoreleasePoolPop")
		purego.RegisterLibFunc(&appleBLE.newQueue, purego.RTLD_DEFAULT, "dispatch_queue_create")
		purego.RegisterLibFunc(&appleBLE.releaseQueue, purego.RTLD_DEFAULT, "dispatch_release")

		appleBLE.keyShowPowerAlert = globalObjCID(cb, "CBCentralManagerOptionShowPowerAlertKey")
		appleBLE.keyAllowDuplicates = globalObjCID(cb, "CBCentralManagerScanOptionAllowDuplicatesKey")
		appleBLE.keyAdvLocalName = globalObjCID(cb, "CBAdvertisementDataLocalNameKey")
		appleBLE.keyAdvServiceUUIDs = globalObjCID(cb, "CBAdvertisementDataServiceUUIDsKey")
		appleBLE.keyAdvManufacturer = globalObjCID(cb, "CBAdvertisementDataManufacturerDataKey")
		appleBLE.keyAdvIsConnectable = globalObjCID(cb, "CBAdvertisementDataIsConnectable")

		appleBLE.delegateClass = registerAppleBLEDelegate()
		appleBLE.supported = appleBLE.delegateClass != 0
	})
	return appleBLE.supported
}

func withAutoreleasePool(fn func()) {
	if appleBLE.autoreleasePush == nil {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := appleBLE.autoreleasePush()
	defer appleBLE.autoreleasePop(pool)
	fn()
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
}

func goString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	ptr := objc.Send[*byte](id, sel("UTF8String"))
	if ptr == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

func goBytes(data objc.ID) []byte {
	if data == 0 {
		return nil
	}
	length := objc.Send[uint](data, sel("length"))
	if length == 0 {
		return []byte{}
	}
	ptr := objc.Send[unsafe.Pointer](data, sel("bytes"))
	if ptr == nil {
		return []byte{}
	}
	out := make([]byte, length)
	copy(out, unsafe.Slice((*byte)(ptr), length))
	return out
}

func nsData(b []byte) objc.ID {
	if len(b) == 0 {
		return objc.ID(objc.GetClass("NSData")).Send(sel("data"))
	}
	return objc.ID(objc.GetClass("NSData")).Send(sel("dataWithBytes:length:"), unsafe.Pointer(&b[0]), uint(len(b)))
}

func nsErrorToGo(nsErr objc.ID) error {
	if nsErr == 0 {
		return nil
	}
	domain := goString(nsErr.Send(sel("domain")))
	code := objc.Send[int](nsErr, sel("code"))
	desc := goString(nsErr.Send(sel("localizedDescription")))
	return cbError{Domain: domain, Code: code, Message: desc}
}

func responds(o objc.ID, name string) bool {
	return o != 0 && objc.Send[bool](o, sel("respondsToSelector:"), sel(name))
}

var appleBLEManagers struct {
	mu   sync.RWMutex
	byID map[objc.ID]*darwinCBManager
}

func lookupManager(delegateID objc.ID) *darwinCBManager {
	appleBLEManagers.mu.RLock()
	m := appleBLEManagers.byID[delegateID]
	appleBLEManagers.mu.RUnlock()
	return m
}

func registerAppleBLEDelegate() objc.Class {
	if existing := objc.GetClass("NsgoBLEDelegate"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("CBCentralManagerDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	if p := objc.GetProtocol("CBPeripheralDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objc.RegisterClass("NsgoBLEDelegate", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{
			Cmd: sel("centralManagerDidUpdateState:"),
			Fn: func(self objc.ID, _ objc.SEL, central objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onUpdateState(central)
				}
			},
		},
		{
			Cmd: sel("centralManager:didDiscoverPeripheral:advertisementData:RSSI:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral, advData, rssi objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onDiscoverPeripheral(peripheral, advData, rssi)
				}
			},
		},
		{
			Cmd: sel("centralManager:didConnectPeripheral:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onConnectPeripheral(peripheral)
				}
			},
		},
		{
			Cmd: sel("centralManager:didFailToConnectPeripheral:error:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onFailToConnectPeripheral(peripheral, nsErr)
				}
			},
		},
		{
			Cmd: sel("centralManager:didDisconnectPeripheral:error:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onDisconnectPeripheral(peripheral, nsErr)
				}
			},
		},
		{
			Cmd: sel("peripheral:didDiscoverServices:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onDiscoverServices(peripheral, nsErr)
				}
			},
		},
		{
			Cmd: sel("peripheral:didDiscoverCharacteristicsForService:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, service, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onDiscoverCharacteristics(peripheral, service, nsErr)
				}
			},
		},
		{
			Cmd: sel("peripheral:didUpdateValueForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, characteristic, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onUpdateValue(peripheral, characteristic, nsErr)
				}
			},
		},
		{
			Cmd: sel("peripheral:didWriteValueForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, characteristic, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onWriteValue(peripheral, characteristic, nsErr)
				}
			},
		},
		{
			Cmd: sel("peripheral:didUpdateNotificationStateForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, characteristic, nsErr objc.ID) {
				if m := lookupManager(self); m != nil {
					m.onUpdateNotificationState(peripheral, characteristic, nsErr)
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("NsgoBLEDelegate")
	}
	return cls
}

type darwinCBEnv struct{}

func newPlatformBackend() platformBackend {
	return newAppleBackend(darwinCBEnv{})
}

func (darwinCBEnv) supported() bool {
	return loadAppleBLE()
}

func (darwinCBEnv) declaresBluetoothUsage() bool {
	return privacy.DeclaresUsage(appleBluetoothUsageKey)
}

func (darwinCBEnv) authorization() int {
	if !loadAppleBLE() {
		return cbAuthNotDetermined
	}
	var auth int
	withAutoreleasePool(func() {
		cb := objc.ID(objc.GetClass("CBManager"))
		if responds(cb, "authorization") {
			auth = objc.Send[int](cb, sel("authorization"))
		}
	})
	return auth
}

func (darwinCBEnv) newManager(delegate appleDelegate) (cbManager, error) {
	if !loadAppleBLE() {
		return nil, ErrUnsupported
	}
	var m *darwinCBManager
	withAutoreleasePool(func() {
		delObj := objc.ID(appleBLE.delegateClass).Send(sel("alloc")).Send(sel("init"))
		queue := appleBLE.newQueue("dev.oneo.nsgo.ble", 0)
		m = &darwinCBManager{
			delegate:    delegate,
			delegateObj: delObj,
			queue:       queue,
			peripherals: map[objc.ID]*darwinCBPeripheral{},
		}
		appleBLEManagers.mu.Lock()
		if appleBLEManagers.byID == nil {
			appleBLEManagers.byID = map[objc.ID]*darwinCBManager{}
		}
		appleBLEManagers.byID[delObj] = m
		appleBLEManagers.mu.Unlock()

		opts := objc.ID(objc.GetClass("NSMutableDictionary")).Send(sel("alloc")).Send(sel("init"))
		if appleBLE.keyShowPowerAlert != 0 {
			no := objc.ID(objc.GetClass("NSNumber")).Send(sel("alloc")).Send(sel("initWithBool:"), false)
			opts.Send(sel("setObject:forKey:"), no, appleBLE.keyShowPowerAlert)
			no.Send(selRelease)
		}
		central := objc.ID(objc.GetClass("CBCentralManager")).Send(sel("alloc")).Send(
			sel("initWithDelegate:queue:options:"), delObj, queue, opts,
		)
		opts.Send(selRelease)

		m.mu.Lock()
		m.central = central
		m.mu.Unlock()
	})
	if m == nil || m.central == 0 {
		if m != nil {
			m.close()
		}
		return nil, ErrUnsupported
	}
	return m, nil
}

type darwinCBManager struct {
	delegate    appleDelegate
	delegateObj objc.ID
	queue       uintptr

	mu          sync.Mutex
	central     objc.ID
	closed      bool
	peripherals map[objc.ID]*darwinCBPeripheral
	retained    map[objc.ID]struct{}
}

func (m *darwinCBManager) retainObj(id objc.ID) {
	if id == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	if m.retained == nil {
		m.retained = map[objc.ID]struct{}{}
	}
	if _, ok := m.retained[id]; ok {
		return
	}
	id.Send(selRetain)
	m.retained[id] = struct{}{}
}

func (m *darwinCBManager) wrapPeripheral(id objc.ID) *darwinCBPeripheral {
	if id == 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	if existing, ok := m.peripherals[id]; ok {
		return existing
	}
	id.Send(selRetain)
	p := &darwinCBPeripheral{
		mgr: m,
		id:  id,
	}
	if uuidObj := id.Send(sel("identifier")); uuidObj != 0 {
		p.peerID = goString(uuidObj.Send(sel("UUIDString")))
	}
	m.peripherals[id] = p
	return p
}

func (m *darwinCBManager) state() int {
	m.mu.Lock()
	central := m.central
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 {
		return cbStateUnknown
	}
	var st int
	withAutoreleasePool(func() {
		st = objc.Send[int](central, sel("state"))
	})
	return st
}

func (m *darwinCBManager) scanForPeripherals(serviceUUIDs []string) {
	m.mu.Lock()
	central := m.central
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 {
		return
	}
	withAutoreleasePool(func() {
		var services objc.ID
		if len(serviceUUIDs) > 0 {
			arr := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(serviceUUIDs)))
			cbuuidCls := objc.ID(objc.GetClass("CBUUID"))
			for _, u := range serviceUUIDs {
				if cbu := cbuuidCls.Send(sel("UUIDWithString:"), nsString(u)); cbu != 0 {
					arr.Send(sel("addObject:"), cbu)
				}
			}
			services = arr
		}
		var opts objc.ID
		if appleBLE.keyAllowDuplicates != 0 {
			dict := objc.ID(objc.GetClass("NSMutableDictionary")).Send(sel("dictionaryWithCapacity:"), uint(1))
			yes := objc.ID(objc.GetClass("NSNumber")).Send(sel("numberWithBool:"), true)
			dict.Send(sel("setObject:forKey:"), yes, appleBLE.keyAllowDuplicates)
			opts = dict
		}
		central.Send(sel("scanForPeripheralsWithServices:options:"), services, opts)
	})
}

func (m *darwinCBManager) stopScan() {
	m.mu.Lock()
	central := m.central
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 {
		return
	}
	withAutoreleasePool(func() {
		central.Send(sel("stopScan"))
	})
}

func (m *darwinCBManager) retrievePeripherals(identifiers []string) []cbPeripheral {
	m.mu.Lock()
	central := m.central
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 || len(identifiers) == 0 {
		return nil
	}
	var out []cbPeripheral
	withAutoreleasePool(func() {
		arr := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(identifiers)))
		nsuuidCls := objc.ID(objc.GetClass("NSUUID"))
		for _, idStr := range identifiers {
			u := nsuuidCls.Send(sel("alloc")).Send(sel("initWithUUIDString:"), nsString(idStr))
			if u != 0 {
				arr.Send(sel("addObject:"), u)
				u.Send(selRelease)
			}
		}
		if objc.Send[uint](arr, sel("count")) == 0 {
			return
		}
		found := central.Send(sel("retrievePeripheralsWithIdentifiers:"), arr)
		if found == 0 {
			return
		}
		n := objc.Send[uint](found, sel("count"))
		for i := range n {
			if p := m.wrapPeripheral(found.Send(sel("objectAtIndex:"), i)); p != nil {
				out = append(out, p)
			}
		}
	})
	return out
}

func (m *darwinCBManager) connect(p cbPeripheral) {
	dp, ok := p.(*darwinCBPeripheral)
	if !ok || dp == nil {
		return
	}
	m.mu.Lock()
	central := m.central
	delObj := m.delegateObj
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 || dp.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		dp.id.Send(sel("setDelegate:"), delObj)
		central.Send(sel("connectPeripheral:options:"), dp.id, objc.ID(0))
	})
}

func (m *darwinCBManager) cancelPeripheralConnection(p cbPeripheral) {
	dp, ok := p.(*darwinCBPeripheral)
	if !ok || dp == nil {
		return
	}
	m.mu.Lock()
	central := m.central
	closed := m.closed
	m.mu.Unlock()
	if closed || central == 0 || dp.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		central.Send(sel("cancelPeripheralConnection:"), dp.id)
	})
}

func (m *darwinCBManager) close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	central := m.central
	delObj := m.delegateObj
	queue := m.queue
	peripherals := m.peripherals
	retained := m.retained
	m.central = 0
	m.delegateObj = 0
	m.queue = 0
	m.peripherals = nil
	m.retained = nil
	m.mu.Unlock()

	if delObj != 0 {
		appleBLEManagers.mu.Lock()
		delete(appleBLEManagers.byID, delObj)
		appleBLEManagers.mu.Unlock()
	}

	withAutoreleasePool(func() {
		for id := range retained {
			id.Send(selRelease)
		}
		for _, p := range peripherals {
			if p.id != 0 {
				p.id.Send(sel("setDelegate:"), objc.ID(0))
				p.id.Send(selRelease)
			}
		}
		if central != 0 {
			central.Send(sel("setDelegate:"), objc.ID(0))
			central.Send(selRelease)
		}
		if delObj != 0 {
			delObj.Send(selRelease)
		}
		if queue != 0 && appleBLE.releaseQueue != nil {
			appleBLE.releaseQueue(queue)
		}
	})
}

// --- Delegate trampolines ---

func (m *darwinCBManager) onUpdateState(central objc.ID) {
	withAutoreleasePool(func() {
		st := objc.Send[int](central, sel("state"))
		m.delegate.didUpdateState(st)
	})
}

func (m *darwinCBManager) onDiscoverPeripheral(peripheral, advData, rssiObj objc.ID) {
	withAutoreleasePool(func() {
		p := m.wrapPeripheral(peripheral)
		if p == nil {
			return
		}
		var adv cbAdvertisement
		if advData != 0 {
			if appleBLE.keyAdvLocalName != 0 {
				if v := advData.Send(sel("objectForKey:"), appleBLE.keyAdvLocalName); v != 0 {
					adv.LocalName = goString(v)
				}
			}
			if appleBLE.keyAdvServiceUUIDs != 0 {
				if arr := advData.Send(sel("objectForKey:"), appleBLE.keyAdvServiceUUIDs); arr != 0 {
					n := objc.Send[uint](arr, sel("count"))
					for i := range n {
						cbu := arr.Send(sel("objectAtIndex:"), i)
						if cbu != 0 {
							if s := goString(cbu.Send(sel("UUIDString"))); s != "" {
								adv.ServiceUUIDs = append(adv.ServiceUUIDs, s)
							}
						}
					}
				}
			}
			if appleBLE.keyAdvManufacturer != 0 {
				if data := advData.Send(sel("objectForKey:"), appleBLE.keyAdvManufacturer); data != 0 {
					adv.ManufacturerRaw = goBytes(data)
				}
			}
			if appleBLE.keyAdvIsConnectable != 0 {
				if num := advData.Send(sel("objectForKey:"), appleBLE.keyAdvIsConnectable); num != 0 {
					adv.ConnectableKnown = true
					adv.Connectable = objc.Send[bool](num, sel("boolValue"))
				}
			}
		}
		var rssi int
		if rssiObj != 0 {
			rssi = objc.Send[int](rssiObj, sel("integerValue"))
		}
		m.delegate.didDiscoverPeripheral(p, adv, rssi)
	})
}

func (m *darwinCBManager) onConnectPeripheral(peripheral objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil {
			m.delegate.didConnectPeripheral(p)
		}
	})
}

func (m *darwinCBManager) onFailToConnectPeripheral(peripheral, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil {
			m.delegate.didFailToConnectPeripheral(p, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onDisconnectPeripheral(peripheral, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil {
			m.delegate.didDisconnectPeripheral(p, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onDiscoverServices(peripheral, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil {
			m.delegate.didDiscoverServices(p, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onDiscoverCharacteristics(peripheral, service, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil && service != 0 {
			m.retainObj(service)
			m.delegate.didDiscoverCharacteristics(p, darwinCBService{mgr: m, id: service}, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onUpdateValue(peripheral, characteristic, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil && characteristic != 0 {
			var val []byte
			if nsErr == 0 {
				val = goBytes(characteristic.Send(sel("value")))
			}
			m.delegate.didUpdateValueForCharacteristic(p, darwinCBCharacteristic{id: characteristic}, val, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onWriteValue(peripheral, characteristic, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil && characteristic != 0 {
			m.delegate.didWriteValueForCharacteristic(p, darwinCBCharacteristic{id: characteristic}, nsErrorToGo(nsErr))
		}
	})
}

func (m *darwinCBManager) onUpdateNotificationState(peripheral, characteristic, nsErr objc.ID) {
	withAutoreleasePool(func() {
		if p := m.wrapPeripheral(peripheral); p != nil && characteristic != 0 {
			m.delegate.didUpdateNotificationState(p, darwinCBCharacteristic{id: characteristic}, nsErrorToGo(nsErr))
		}
	})
}

// --- Peripheral, Service, Characteristic wrappers ---

type darwinCBPeripheral struct {
	mgr    *darwinCBManager
	id     objc.ID
	peerID string
}

func (p *darwinCBPeripheral) identifier() string { return p.peerID }

func (p *darwinCBPeripheral) name() string {
	var out string
	withAutoreleasePool(func() {
		if p.id != 0 {
			out = goString(p.id.Send(sel("name")))
		}
	})
	return out
}

func (p *darwinCBPeripheral) services() []cbService {
	var out []cbService
	withAutoreleasePool(func() {
		if p.id == 0 {
			return
		}
		arr := p.id.Send(sel("services"))
		if arr == 0 {
			return
		}
		n := objc.Send[uint](arr, sel("count"))
		for i := range n {
			if s := arr.Send(sel("objectAtIndex:"), i); s != 0 {
				if p.mgr != nil {
					p.mgr.retainObj(s)
				}
				out = append(out, darwinCBService{mgr: p.mgr, id: s})
			}
		}
	})
	return out
}

func (p *darwinCBPeripheral) discoverServices(serviceUUIDs []string) {
	withAutoreleasePool(func() {
		if p.id == 0 {
			return
		}
		var arr objc.ID
		if len(serviceUUIDs) > 0 {
			arr = objc.ID(objc.GetClass("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(serviceUUIDs)))
			cbuuidCls := objc.ID(objc.GetClass("CBUUID"))
			for _, u := range serviceUUIDs {
				if cbu := cbuuidCls.Send(sel("UUIDWithString:"), nsString(u)); cbu != 0 {
					arr.Send(sel("addObject:"), cbu)
				}
			}
		}
		p.id.Send(sel("discoverServices:"), arr)
	})
}

func (p *darwinCBPeripheral) discoverCharacteristics(charUUIDs []string, svc cbService) {
	ds, ok := svc.(darwinCBService)
	if !ok || ds.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		if p.id == 0 {
			return
		}
		var arr objc.ID
		if len(charUUIDs) > 0 {
			arr = objc.ID(objc.GetClass("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(charUUIDs)))
			cbuuidCls := objc.ID(objc.GetClass("CBUUID"))
			for _, u := range charUUIDs {
				if cbu := cbuuidCls.Send(sel("UUIDWithString:"), nsString(u)); cbu != 0 {
					arr.Send(sel("addObject:"), cbu)
				}
			}
		}
		p.id.Send(sel("discoverCharacteristics:forService:"), arr, ds.id)
	})
}

func (p *darwinCBPeripheral) readValue(ch cbCharacteristic) {
	dc, ok := ch.(darwinCBCharacteristic)
	if !ok || dc.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		if p.id != 0 {
			p.id.Send(sel("readValueForCharacteristic:"), dc.id)
		}
	})
}

func (p *darwinCBPeripheral) writeValue(data []byte, ch cbCharacteristic, writeType int) {
	dc, ok := ch.(darwinCBCharacteristic)
	if !ok || dc.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		if p.id != 0 {
			p.id.Send(sel("writeValue:forCharacteristic:type:"), nsData(data), dc.id, writeType)
		}
	})
}

func (p *darwinCBPeripheral) maximumWriteValueLength(writeType int) int {
	var n int
	withAutoreleasePool(func() {
		if p.id != 0 && responds(p.id, "maximumWriteValueLengthForType:") {
			n = int(objc.Send[uint](p.id, sel("maximumWriteValueLengthForType:"), writeType))
		}
	})
	return n
}

func (p *darwinCBPeripheral) setNotifyValue(enabled bool, ch cbCharacteristic) {
	dc, ok := ch.(darwinCBCharacteristic)
	if !ok || dc.id == 0 {
		return
	}
	withAutoreleasePool(func() {
		if p.id != 0 {
			p.id.Send(sel("setNotifyValue:forCharacteristic:"), enabled, dc.id)
		}
	})
}

type darwinCBService struct {
	mgr *darwinCBManager
	id  objc.ID
}

func (s darwinCBService) key() uintptr { return uintptr(s.id) }

func (s darwinCBService) uuid() string {
	var out string
	withAutoreleasePool(func() {
		if s.id != 0 {
			if u := s.id.Send(sel("UUID")); u != 0 {
				out = goString(u.Send(sel("UUIDString")))
			}
		}
	})
	return out
}

func (s darwinCBService) isPrimary() bool {
	var primary bool
	withAutoreleasePool(func() {
		if s.id != 0 {
			primary = objc.Send[bool](s.id, sel("isPrimary"))
		}
	})
	return primary
}

func (s darwinCBService) characteristics() []cbCharacteristic {
	var out []cbCharacteristic
	withAutoreleasePool(func() {
		if s.id == 0 {
			return
		}
		arr := s.id.Send(sel("characteristics"))
		if arr == 0 {
			return
		}
		n := objc.Send[uint](arr, sel("count"))
		for i := range n {
			if c := arr.Send(sel("objectAtIndex:"), i); c != 0 {
				if s.mgr != nil {
					s.mgr.retainObj(c)
				}
				out = append(out, darwinCBCharacteristic{id: c})
			}
		}
	})
	return out
}

type darwinCBCharacteristic struct {
	id objc.ID
}

func (c darwinCBCharacteristic) key() uintptr { return uintptr(c.id) }

func (c darwinCBCharacteristic) uuid() string {
	var out string
	withAutoreleasePool(func() {
		if c.id != 0 {
			if u := c.id.Send(sel("UUID")); u != 0 {
				out = goString(u.Send(sel("UUIDString")))
			}
		}
	})
	return out
}

func (c darwinCBCharacteristic) serviceUUID() string {
	var out string
	withAutoreleasePool(func() {
		if c.id != 0 {
			if svc := c.id.Send(sel("service")); svc != 0 {
				if u := svc.Send(sel("UUID")); u != 0 {
					out = goString(u.Send(sel("UUIDString")))
				}
			}
		}
	})
	return out
}

func (c darwinCBCharacteristic) properties() uint32 {
	var props uint32
	withAutoreleasePool(func() {
		if c.id != 0 {
			props = uint32(objc.Send[uint](c.id, sel("properties")))
		}
	})
	return props
}

func (c darwinCBCharacteristic) isNotifying() bool {
	var notifying bool
	withAutoreleasePool(func() {
		if c.id != 0 {
			notifying = objc.Send[bool](c.id, sel("isNotifying"))
		}
	})
	return notifying
}
