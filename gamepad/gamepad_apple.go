//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost

package gamepad

import (
	"runtime"
	"slices"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	gameControllerFramework = "/System/Library/Frameworks/GameController.framework/GameController"
	coreHapticsFramework    = "/System/Library/Frameworks/CoreHaptics.framework/CoreHaptics"
)

var (
	gcOnce            sync.Once
	gcLib             uintptr
	gcClass           objc.Class
	gcClassXbox       objc.Class
	gcClassDualShock  objc.Class
	gcClassDualSense  objc.Class
	gcNoteConnect     objc.ID
	gcNoteDisconn     objc.ID
	gcLocalityDefault objc.ID
	gcLocalityLeft    objc.ID
	gcLocalityRight   objc.ID
	gcReady           bool
	gcAppleDefault    = &appleSource{ids: map[objc.ID]int{}, haptics: map[objc.ID]*appleHaptics{}}

	chOnce            sync.Once
	chClassParam      objc.Class
	chClassEvent      objc.Class
	chClassPattern    objc.Class
	nsClassArray      objc.Class
	nsClassPool       objc.Class
	chEventContinuous objc.ID
	chParamIntensity  objc.ID
	chParamSharpness  objc.ID
	chReady           bool

	selControllers              objc.SEL
	selCount                    objc.SEL
	selObjectAtIndex            objc.SEL
	selContainsObject           objc.SEL
	selVendorName               objc.SEL
	selProductCategory          objc.SEL
	selUTF8String               objc.SEL
	selExtendedGamepad          objc.SEL
	selMicroGamepad             objc.SEL
	selRespondsToSelector       objc.SEL
	selIsKindOfClass            objc.SEL
	selHaptics                  objc.SEL
	selSupportedLocalities      objc.SEL
	selCreateEngineWithLocality objc.SEL
	selButtonA                  objc.SEL
	selButtonB                  objc.SEL
	selButtonX                  objc.SEL
	selButtonY                  objc.SEL
	selLeftShoulder             objc.SEL
	selRightShoulder            objc.SEL
	selLeftTrigger              objc.SEL
	selRightTrigger             objc.SEL
	selButtonOptions            objc.SEL
	selButtonMenu               objc.SEL
	selButtonHome               objc.SEL
	selLeftThumbstickButton     objc.SEL
	selRightThumbstickButton    objc.SEL
	selDPad                     objc.SEL
	selUp                       objc.SEL
	selDown                     objc.SEL
	selLeft                     objc.SEL
	selRight                    objc.SEL
	selLeftThumbstick           objc.SEL
	selRightThumbstick          objc.SEL
	selXAxis                    objc.SEL
	selYAxis                    objc.SEL
	selValue                    objc.SEL
	selDefaultCenter            objc.SEL
	selAddObserver              objc.SEL
	selRemoveObserver           objc.SEL
	selAlloc                    objc.SEL
	selInit                     objc.SEL
	selDrain                    objc.SEL
	selRetain                   objc.SEL
	selRelease                  objc.SEL
	selArrayWithObjectsCount    objc.SEL
	selArray                    objc.SEL
	selInitParamIDValue         objc.SEL
	selInitEventTypeDur         objc.SEL
	selInitPatternEvents        objc.SEL
	selStartAndReturnError      objc.SEL
	selStopWithCompletion       objc.SEL
	selCreatePlayerWithPattern  objc.SEL
	selStartAtTimeError         objc.SEL
	selStopAtTimeError          objc.SEL
)

func loadGameController() bool {
	gcOnce.Do(func() {
		lib, err := purego.Dlopen(gameControllerFramework, purego.RTLD_NOW)
		if err != nil {
			return
		}
		cls := ffi.GetClass("GCController")
		if cls == 0 {
			return
		}
		gcLib = lib
		gcClass = cls
		gcClassXbox = ffi.GetClass("GCXboxGamepad")
		gcClassDualShock = ffi.GetClass("GCDualShockGamepad")
		gcClassDualSense = ffi.GetClass("GCDualSenseGamepad")
		gcNoteConnect = frameworkGlobalID(lib, "GCControllerDidConnectNotification")
		gcNoteDisconn = frameworkGlobalID(lib, "GCControllerDidDisconnectNotification")
		gcLocalityDefault = frameworkGlobalID(lib, "GCHapticsLocalityDefault")
		gcLocalityLeft = frameworkGlobalID(lib, "GCHapticsLocalityLeftHandle")
		gcLocalityRight = frameworkGlobalID(lib, "GCHapticsLocalityRightHandle")

		selControllers = ffi.RegisterName("controllers")
		selCount = ffi.RegisterName("count")
		selObjectAtIndex = ffi.RegisterName("objectAtIndex:")
		selContainsObject = ffi.RegisterName("containsObject:")
		selVendorName = ffi.RegisterName("vendorName")
		selProductCategory = ffi.RegisterName("productCategory")
		selUTF8String = ffi.RegisterName("UTF8String")
		selExtendedGamepad = ffi.RegisterName("extendedGamepad")
		selMicroGamepad = ffi.RegisterName("microGamepad")
		selRespondsToSelector = ffi.RegisterName("respondsToSelector:")
		selIsKindOfClass = ffi.RegisterName("isKindOfClass:")
		selHaptics = ffi.RegisterName("haptics")
		selSupportedLocalities = ffi.RegisterName("supportedLocalities")
		selCreateEngineWithLocality = ffi.RegisterName("createEngineWithLocality:")
		selButtonA = ffi.RegisterName("buttonA")
		selButtonB = ffi.RegisterName("buttonB")
		selButtonX = ffi.RegisterName("buttonX")
		selButtonY = ffi.RegisterName("buttonY")
		selLeftShoulder = ffi.RegisterName("leftShoulder")
		selRightShoulder = ffi.RegisterName("rightShoulder")
		selLeftTrigger = ffi.RegisterName("leftTrigger")
		selRightTrigger = ffi.RegisterName("rightTrigger")
		selButtonOptions = ffi.RegisterName("buttonOptions")
		selButtonMenu = ffi.RegisterName("buttonMenu")
		selButtonHome = ffi.RegisterName("buttonHome")
		selLeftThumbstickButton = ffi.RegisterName("leftThumbstickButton")
		selRightThumbstickButton = ffi.RegisterName("rightThumbstickButton")
		selDPad = ffi.RegisterName("dpad")
		selUp = ffi.RegisterName("up")
		selDown = ffi.RegisterName("down")
		selLeft = ffi.RegisterName("left")
		selRight = ffi.RegisterName("right")
		selLeftThumbstick = ffi.RegisterName("leftThumbstick")
		selRightThumbstick = ffi.RegisterName("rightThumbstick")
		selXAxis = ffi.RegisterName("xAxis")
		selYAxis = ffi.RegisterName("yAxis")
		selValue = ffi.RegisterName("value")
		selDefaultCenter = ffi.RegisterName("defaultCenter")
		selAddObserver = ffi.RegisterName("addObserverForName:object:queue:usingBlock:")
		selRemoveObserver = ffi.RegisterName("removeObserver:")
		selAlloc = ffi.RegisterName("alloc")
		selInit = ffi.RegisterName("init")
		selDrain = ffi.RegisterName("drain")
		selRetain = ffi.RegisterName("retain")
		selRelease = ffi.RegisterName("release")
		gcReady = true
	})
	return gcReady
}

func loadCoreHaptics() bool {
	if !loadGameController() {
		return false
	}
	chOnce.Do(func() {
		lib, err := purego.Dlopen(coreHapticsFramework, purego.RTLD_NOW)
		if err != nil {
			return
		}
		chClassParam = ffi.GetClass("CHHapticEventParameter")
		chClassEvent = ffi.GetClass("CHHapticEvent")
		chClassPattern = ffi.GetClass("CHHapticPattern")
		nsClassArray = ffi.GetClass("NSArray")
		nsClassPool = ffi.GetClass("NSAutoreleasePool")
		if chClassParam == 0 || chClassEvent == 0 || chClassPattern == 0 || nsClassArray == 0 {
			return
		}
		chEventContinuous = frameworkGlobalID(lib, "CHHapticEventTypeHapticContinuous")
		chParamIntensity = frameworkGlobalID(lib, "CHHapticEventParameterIDHapticIntensity")
		chParamSharpness = frameworkGlobalID(lib, "CHHapticEventParameterIDHapticSharpness")
		if chEventContinuous == 0 || chParamIntensity == 0 || chParamSharpness == 0 || gcLocalityDefault == 0 {
			return
		}
		selArrayWithObjectsCount = ffi.RegisterName("arrayWithObjects:count:")
		selArray = ffi.RegisterName("array")
		selInitParamIDValue = ffi.RegisterName("initWithParameterID:value:")
		selInitEventTypeDur = ffi.RegisterName("initWithEventType:parameters:relativeTime:duration:")
		selInitPatternEvents = ffi.RegisterName("initWithEvents:parameters:error:")
		selStartAndReturnError = ffi.RegisterName("startAndReturnError:")
		selStopWithCompletion = ffi.RegisterName("stopWithCompletionHandler:")
		selCreatePlayerWithPattern = ffi.RegisterName("createPlayerWithPattern:error:")
		selStartAtTimeError = ffi.RegisterName("startAtTime:error:")
		selStopAtTimeError = ffi.RegisterName("stopAtTime:error:")
		chReady = true
	})
	return chReady
}

func frameworkGlobalID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func platformSource() driver.GamepadSource {
	return gcAppleDefault
}

type appleHaptics struct {
	dual      bool
	leftEng   objc.ID
	rightEng  objc.ID
	leftPlay  objc.ID
	rightPlay objc.ID
}

func (h *appleHaptics) stopPlayers() {
	var errID objc.ID
	if h.leftPlay != 0 {
		ffi.SendFloatPtr(h.leftPlay, selStopAtTimeError, float64(0), unsafe.Pointer(&errID))
		ffi.Send(h.leftPlay, selRelease)
		h.leftPlay = 0
	}
	if h.rightPlay != 0 {
		ffi.SendFloatPtr(h.rightPlay, selStopAtTimeError, float64(0), unsafe.Pointer(&errID))
		ffi.Send(h.rightPlay, selRelease)
		h.rightPlay = 0
	}
}

func (h *appleHaptics) destroy() {
	h.stopPlayers()
	if h.leftEng != 0 {
		ffi.SendID(h.leftEng, selStopWithCompletion, objc.ID(0))
		ffi.Send(h.leftEng, selRelease)
		h.leftEng = 0
	}
	if h.rightEng != 0 {
		ffi.SendID(h.rightEng, selStopWithCompletion, objc.ID(0))
		ffi.Send(h.rightEng, selRelease)
		h.rightEng = 0
	}
}

type appleSource struct {
	mu      sync.Mutex
	ids     map[objc.ID]int
	haptics map[objc.ID]*appleHaptics
}

func (a *appleSource) Poll() []driver.GamepadState {
	if !loadGameController() {
		return nil
	}
	arr := ffi.GetID(objc.ID(gcClass), selControllers)
	if arr == 0 {
		a.mu.Lock()
		for ptr, h := range a.haptics {
			h.destroy()
			delete(a.haptics, ptr)
		}
		clear(a.ids)
		a.mu.Unlock()
		return nil
	}
	n := ffi.GetUint(arr, selCount)
	seen := make(map[objc.ID]bool, n)
	controllers := make([]objc.ID, 0, n)
	for i := range n {
		ctrl := ffi.GetIDOfUint(arr, selObjectAtIndex, i)
		if ctrl == 0 {
			continue
		}
		seen[ctrl] = true
		controllers = append(controllers, ctrl)
	}

	a.mu.Lock()
	for ptr := range a.ids {
		if !seen[ptr] {
			delete(a.ids, ptr)
			if h, ok := a.haptics[ptr]; ok {
				h.destroy()
				delete(a.haptics, ptr)
			}
		}
	}
	assigned := make([]int, len(controllers))
	for i, ctrl := range controllers {
		id, ok := a.ids[ctrl]
		if !ok {
			id = a.nextFreeIDLocked()
			a.ids[ctrl] = id
		}
		assigned[i] = id
	}
	a.mu.Unlock()

	if len(controllers) == 0 {
		return nil
	}
	out := make([]driver.GamepadState, 0, len(controllers))
	for i, ctrl := range controllers {
		out = append(out, readGCController(assigned[i], ctrl))
	}
	slices.SortFunc(out, func(x, y driver.GamepadState) int { return x.ID - y.ID })
	return out
}

func (a *appleSource) nextFreeIDLocked() int {
	used := make(map[int]bool, len(a.ids))
	for _, id := range a.ids {
		used[id] = true
	}
	for id := 0; ; id++ {
		if !used[id] {
			return id
		}
	}
}

func (a *appleSource) Watch(onChange func()) func() {
	if onChange == nil || !loadGameController() {
		return func() {}
	}
	centerCls := ffi.GetClass("NSNotificationCenter")
	if centerCls == 0 {
		return func() {}
	}
	center := ffi.GetID(objc.ID(centerCls), selDefaultCenter)
	block := objcblock.New(func(objc.Block, objc.ID) { onChange() })
	var tokens []objc.ID
	for _, note := range []objc.ID{gcNoteConnect, gcNoteDisconn} {
		if note == 0 {
			continue
		}
		tok := ffi.GetIDOfIDIDIDBlock(center, selAddObserver, note, objc.ID(0), objc.ID(0), block)
		if tok != 0 {
			tokens = append(tokens, ffi.GetID(tok, selRetain))
		}
	}
	ffi.BlockRelease(block)
	return sync.OnceFunc(func() {
		for _, tok := range tokens {
			ffi.SendID(center, selRemoveObserver, tok)
			ffi.Send(tok, selRelease)
		}
	})
}

func (a *appleSource) findCtrlLocked(id int) objc.ID {
	for ptr, cid := range a.ids {
		if cid == id {
			return ptr
		}
	}
	return 0
}

func (a *appleSource) Rumble(id int, lowFreq, highFreq float32, duration time.Duration) {
	if !loadCoreHaptics() {
		return
	}
	lowFreq = clamp01(lowFreq)
	highFreq = clamp01(highFreq)
	if duration <= 0 || (lowFreq == 0 && highFreq == 0) {
		a.StopRumble(id)
		return
	}

	var pool objc.ID
	if nsClassPool != 0 {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		pool = ffi.GetID(ffi.GetID(objc.ID(nsClassPool), selAlloc), selInit)
		defer ffi.Send(pool, selDrain)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	ctrl := a.findCtrlLocked(id)
	if ctrl == 0 {
		return
	}
	h := a.ensureHapticsLocked(ctrl)
	if h == nil {
		return
	}
	h.stopPlayers()

	durSec := duration.Seconds()
	if h.dual {
		if lowFreq > 0 {
			h.leftPlay = startContinuousHaptic(h.leftEng, lowFreq, 0.2, durSec)
		}
		if highFreq > 0 {
			h.rightPlay = startContinuousHaptic(h.rightEng, highFreq, 0.8, durSec)
		}
		return
	}
	intensity := max(lowFreq, highFreq)
	sharpness := float32(0.5)
	if sum := lowFreq + highFreq; sum > 0 {
		sharpness = highFreq / sum
	}
	h.leftPlay = startContinuousHaptic(h.leftEng, intensity, sharpness, durSec)
}

func (a *appleSource) StopRumble(id int) {
	if !loadCoreHaptics() {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	ctrl := a.findCtrlLocked(id)
	if ctrl == 0 {
		return
	}
	if h, ok := a.haptics[ctrl]; ok {
		h.stopPlayers()
	}
}

func (a *appleSource) ensureHapticsLocked(ctrl objc.ID) *appleHaptics {
	if h, ok := a.haptics[ctrl]; ok {
		return h
	}
	if !ffi.GetBoolOfSel(ctrl, selRespondsToSelector, selHaptics) {
		return nil
	}
	devHaptics := ffi.GetID(ctrl, selHaptics)
	if devHaptics == 0 {
		return nil
	}
	dual := false
	if gcLocalityLeft != 0 && gcLocalityRight != 0 && ffi.GetBoolOfSel(devHaptics, selRespondsToSelector, selSupportedLocalities) {
		locs := ffi.GetID(devHaptics, selSupportedLocalities)
		if locs != 0 &&
			ffi.GetBoolOfID(locs, selContainsObject, gcLocalityLeft) &&
			ffi.GetBoolOfID(locs, selContainsObject, gcLocalityRight) {
			dual = true
		}
	}
	h := &appleHaptics{dual: dual}
	if dual {
		left := ffi.GetIDOfID(devHaptics, selCreateEngineWithLocality, gcLocalityLeft)
		right := ffi.GetIDOfID(devHaptics, selCreateEngineWithLocality, gcLocalityRight)
		if left != 0 && right != 0 {
			h.leftEng = ffi.GetID(left, selRetain)
			h.rightEng = ffi.GetID(right, selRetain)
			a.haptics[ctrl] = h
			return h
		}
		h.dual = false
	}
	eng := ffi.GetIDOfID(devHaptics, selCreateEngineWithLocality, gcLocalityDefault)
	if eng == 0 {
		return nil
	}
	h.leftEng = ffi.GetID(eng, selRetain)
	a.haptics[ctrl] = h
	return h
}

func startContinuousHaptic(eng objc.ID, intensity, sharpness float32, durSec float64) objc.ID {
	if eng == 0 {
		return 0
	}
	var errID objc.ID
	if !ffi.GetBoolOfPtr(eng, selStartAndReturnError, unsafe.Pointer(&errID)) {
		return 0
	}
	pIntensity := ffi.GetIDOfIDFloat32(ffi.GetID(objc.ID(chClassParam), selAlloc), selInitParamIDValue, chParamIntensity, intensity)
	if pIntensity == 0 {
		return 0
	}
	defer ffi.Send(pIntensity, selRelease)
	pSharpness := ffi.GetIDOfIDFloat32(ffi.GetID(objc.ID(chClassParam), selAlloc), selInitParamIDValue, chParamSharpness, sharpness)
	if pSharpness == 0 {
		return 0
	}
	defer ffi.Send(pSharpness, selRelease)

	params := [2]objc.ID{pIntensity, pSharpness}
	paramArr := ffi.GetIDOfPtrUintptr(objc.ID(nsClassArray), selArrayWithObjectsCount, unsafe.Pointer(&params[0]), uintptr(2))
	ev := ffi.GetIDOfIDIDFloatFloat(ffi.GetID(objc.ID(chClassEvent), selAlloc), selInitEventTypeDur, chEventContinuous, paramArr, float64(0), durSec)
	if ev == 0 {
		return 0
	}
	defer ffi.Send(ev, selRelease)

	events := [1]objc.ID{ev}
	evArr := ffi.GetIDOfPtrUintptr(objc.ID(nsClassArray), selArrayWithObjectsCount, unsafe.Pointer(&events[0]), uintptr(1))
	emptyArr := ffi.GetID(objc.ID(nsClassArray), selArray)
	errID = 0
	pattern := ffi.GetIDOfIDIDPtr(ffi.GetID(objc.ID(chClassPattern), selAlloc), selInitPatternEvents, evArr, emptyArr, unsafe.Pointer(&errID))
	if pattern == 0 {
		return 0
	}
	defer ffi.Send(pattern, selRelease)

	errID = 0
	player := ffi.GetIDOfIDPtr(eng, selCreatePlayerWithPattern, pattern, unsafe.Pointer(&errID))
	if player == 0 {
		return 0
	}
	errID = 0
	if !ffi.GetBoolOfFloatPtr(player, selStartAtTimeError, float64(0), unsafe.Pointer(&errID)) {
		return 0
	}
	return ffi.GetID(player, selRetain)
}

func readGCController(id int, ctrl objc.ID) driver.GamepadState {
	vendorName := gcNSString(ffi.GetID(ctrl, selVendorName))
	var productCategory string
	if ffi.GetBoolOfSel(ctrl, selRespondsToSelector, selProductCategory) {
		productCategory = gcNSString(ffi.GetID(ctrl, selProductCategory))
	}
	name := vendorName
	if name == "" {
		name = productCategory
	}
	if name == "" {
		name = "Gamepad"
	}

	ext := ffi.GetID(ctrl, selExtendedGamepad)
	family := detectAppleFamily(ext, productCategory, vendorName)
	canRumble := gcCanRumble(ctrl)

	st := driver.GamepadState{
		ID:        id,
		Name:      name,
		Family:    driver.GamepadFamily(family),
		CanRumble: canRumble,
		Mapped:    true,
	}

	if ext != 0 {
		st.Buttons[ButtonSouth] = gcButtonVal(ffi.GetID(ext, selButtonA))
		st.Buttons[ButtonEast] = gcButtonVal(ffi.GetID(ext, selButtonB))
		st.Buttons[ButtonWest] = gcButtonVal(ffi.GetID(ext, selButtonX))
		st.Buttons[ButtonNorth] = gcButtonVal(ffi.GetID(ext, selButtonY))
		st.Buttons[ButtonLB] = gcButtonVal(ffi.GetID(ext, selLeftShoulder))
		st.Buttons[ButtonRB] = gcButtonVal(ffi.GetID(ext, selRightShoulder))
		st.Buttons[ButtonLT] = gcButtonVal(ffi.GetID(ext, selLeftTrigger))
		st.Buttons[ButtonRT] = gcButtonVal(ffi.GetID(ext, selRightTrigger))
		if ffi.GetBoolOfSel(ext, selRespondsToSelector, selButtonOptions) {
			st.Buttons[ButtonBack] = gcButtonVal(ffi.GetID(ext, selButtonOptions))
		}
		if ffi.GetBoolOfSel(ext, selRespondsToSelector, selButtonMenu) {
			st.Buttons[ButtonStart] = gcButtonVal(ffi.GetID(ext, selButtonMenu))
		}
		if ffi.GetBoolOfSel(ext, selRespondsToSelector, selLeftThumbstickButton) {
			st.Buttons[ButtonLeftStick] = gcButtonVal(ffi.GetID(ext, selLeftThumbstickButton))
		}
		if ffi.GetBoolOfSel(ext, selRespondsToSelector, selRightThumbstickButton) {
			st.Buttons[ButtonRightStick] = gcButtonVal(ffi.GetID(ext, selRightThumbstickButton))
		}
		if ffi.GetBoolOfSel(ext, selRespondsToSelector, selButtonHome) {
			st.Buttons[ButtonHome] = gcButtonVal(ffi.GetID(ext, selButtonHome))
		}
		if dpad := ffi.GetID(ext, selDPad); dpad != 0 {
			st.Buttons[ButtonDPadUp] = gcButtonVal(ffi.GetID(dpad, selUp))
			st.Buttons[ButtonDPadDown] = gcButtonVal(ffi.GetID(dpad, selDown))
			st.Buttons[ButtonDPadLeft] = gcButtonVal(ffi.GetID(dpad, selLeft))
			st.Buttons[ButtonDPadRight] = gcButtonVal(ffi.GetID(dpad, selRight))
		}
		if left := ffi.GetID(ext, selLeftThumbstick); left != 0 {
			st.Axes[AxisLeftX] = gcAxisVal(ffi.GetID(left, selXAxis))
			// GCController +Y is up; W3C Standard Gamepad +Y is down.
			st.Axes[AxisLeftY] = clampAxis(-gcAxisVal(ffi.GetID(left, selYAxis)))
		}
		if right := ffi.GetID(ext, selRightThumbstick); right != 0 {
			st.Axes[AxisRightX] = gcAxisVal(ffi.GetID(right, selXAxis))
			st.Axes[AxisRightY] = clampAxis(-gcAxisVal(ffi.GetID(right, selYAxis)))
		}
		return st
	}

	if micro := ffi.GetID(ctrl, selMicroGamepad); micro != 0 {
		st.Buttons[ButtonSouth] = gcButtonVal(ffi.GetID(micro, selButtonA))
		st.Buttons[ButtonWest] = gcButtonVal(ffi.GetID(micro, selButtonX))
		if ffi.GetBoolOfSel(micro, selRespondsToSelector, selButtonMenu) {
			st.Buttons[ButtonStart] = gcButtonVal(ffi.GetID(micro, selButtonMenu))
		}
		if dpad := ffi.GetID(micro, selDPad); dpad != 0 {
			st.Buttons[ButtonDPadUp] = gcButtonVal(ffi.GetID(dpad, selUp))
			st.Buttons[ButtonDPadDown] = gcButtonVal(ffi.GetID(dpad, selDown))
			st.Buttons[ButtonDPadLeft] = gcButtonVal(ffi.GetID(dpad, selLeft))
			st.Buttons[ButtonDPadRight] = gcButtonVal(ffi.GetID(dpad, selRight))
			st.Axes[AxisLeftX] = gcAxisVal(ffi.GetID(dpad, selXAxis))
			st.Axes[AxisLeftY] = clampAxis(-gcAxisVal(ffi.GetID(dpad, selYAxis)))
		}
	}
	return st
}

func detectAppleFamily(ext objc.ID, productCategory, vendorName string) Family {
	if ext != 0 {
		if gcClassDualSense != 0 && ffi.GetBoolOfClass(ext, selIsKindOfClass, gcClassDualSense) {
			return FamilyPlayStation
		}
		if gcClassDualShock != 0 && ffi.GetBoolOfClass(ext, selIsKindOfClass, gcClassDualShock) {
			return FamilyPlayStation
		}
		if gcClassXbox != 0 && ffi.GetBoolOfClass(ext, selIsKindOfClass, gcClassXbox) {
			return FamilyXbox
		}
	}
	if f := DetectFamily(0, 0, productCategory); f != FamilyGeneric {
		return f
	}
	return DetectFamily(0, 0, vendorName)
}

func gcCanRumble(ctrl objc.ID) bool {
	if !loadCoreHaptics() {
		return false
	}
	if !ffi.GetBoolOfSel(ctrl, selRespondsToSelector, selHaptics) {
		return false
	}
	haptics := ffi.GetID(ctrl, selHaptics)
	if haptics == 0 {
		return false
	}
	if ffi.GetBoolOfSel(haptics, selRespondsToSelector, selSupportedLocalities) {
		locs := ffi.GetID(haptics, selSupportedLocalities)
		return locs != 0 && ffi.GetUint(locs, selCount) > 0
	}
	return true
}

func gcButtonVal(btn objc.ID) float32 {
	if btn == 0 {
		return 0
	}
	return clamp01(ffi.GetFloat32(btn, selValue))
}

func gcAxisVal(axis objc.ID) float32 {
	if axis == 0 {
		return 0
	}
	return clampAxis(ffi.GetFloat32(axis, selValue))
}

func gcNSString(s objc.ID) string {
	if s == 0 {
		return ""
	}
	ptr := (*byte)(ffi.GetPtr(s, selUTF8String))
	if ptr == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}
