//go:build ios

package ffi

// IOKit's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type ioKitCallsIos interface {
	//c0:fn symIOHIDEventAppendEvent
	IOHIDEventAppendEvent(parent uintptr, child uintptr, options uint32)
	//c0:fn symIOHIDEventCreateDigitizerEvent
	optIOHIDEventCreateDigitizerEvent(alloc uintptr, time uint64, transducer uint32, index uint32, identity uint32, mask uint32, buttons uint32, x float64, y float64, z float64, tip float64, barrel float64, inRange uint8, touching uint8, options uint32) uintptr
	//c0:fn symIOHIDEventCreateDigitizerFingerEvent
	optIOHIDEventCreateDigitizerFingerEvent(alloc uintptr, time uint64, index uint32, identity uint32, mask uint32, x float64, y float64, z float64, tip float64, twist float64, inRange uint8, touching uint8, options uint32) uintptr
	//c0:fn symIOHIDEventCreateKeyboardEvent
	IOHIDEventCreateKeyboardEvent(alloc uintptr, time uint64, page uint32, usage uint32, down uint8, options uint32) uintptr
	//c0:fn symIOHIDEventGetSenderID
	optIOHIDEventGetSenderID(event uintptr) uint64
	//c0:fn symIOHIDEventGetTimeStamp
	optIOHIDEventGetTimeStamp(event uintptr) uint64
	//c0:fn symIOHIDEventSetFloatValue
	IOHIDEventSetFloatValue(event uintptr, field uint32, value float64)
	//c0:fn symIOHIDEventSetIntegerValue
	IOHIDEventSetIntegerValue(event uintptr, field uint32, value int64)
	//c0:fn symIOHIDEventSetSenderID
	IOHIDEventSetSenderID(event uintptr, sender uint64)
}

// HasIOHIDEventCreateDigitizerEvent reports whether IOHIDEventCreateDigitizerEvent exists, once LoadIOKit has run.
func HasIOHIDEventCreateDigitizerEvent() bool { return symIOHIDEventCreateDigitizerEvent != 0 }

// IOHIDEventCreateDigitizerEvent calls the function of that name, which only some systems have, as it is private: ask HasIOHIDEventCreateDigitizerEvent first.
func IOHIDEventCreateDigitizerEvent(alloc uintptr, time uint64, transducer uint32, index uint32, identity uint32, mask uint32, buttons uint32, x float64, y float64, z float64, tip float64, barrel float64, inRange uint8, touching uint8, options uint32) uintptr {
	need(symIOHIDEventCreateDigitizerEvent, "IOHIDEventCreateDigitizerEvent")
	return optIOHIDEventCreateDigitizerEvent(alloc, time, transducer, index, identity, mask, buttons, x, y, z, tip, barrel, inRange, touching, options)
}

// HasIOHIDEventCreateDigitizerFingerEvent reports whether IOHIDEventCreateDigitizerFingerEvent exists, once LoadIOKit has run.
func HasIOHIDEventCreateDigitizerFingerEvent() bool {
	return symIOHIDEventCreateDigitizerFingerEvent != 0
}

// IOHIDEventCreateDigitizerFingerEvent calls the function of that name, which only some systems have, as it is private: ask HasIOHIDEventCreateDigitizerFingerEvent first.
func IOHIDEventCreateDigitizerFingerEvent(alloc uintptr, time uint64, index uint32, identity uint32, mask uint32, x float64, y float64, z float64, tip float64, twist float64, inRange uint8, touching uint8, options uint32) uintptr {
	need(symIOHIDEventCreateDigitizerFingerEvent, "IOHIDEventCreateDigitizerFingerEvent")
	return optIOHIDEventCreateDigitizerFingerEvent(alloc, time, index, identity, mask, x, y, z, tip, twist, inRange, touching, options)
}

// HasIOHIDEventGetSenderID reports whether IOHIDEventGetSenderID exists, once LoadIOKit has run.
func HasIOHIDEventGetSenderID() bool { return symIOHIDEventGetSenderID != 0 }

// IOHIDEventGetSenderID calls the function of that name, which only some systems have, as it is private: ask HasIOHIDEventGetSenderID first.
func IOHIDEventGetSenderID(event uintptr) uint64 {
	need(symIOHIDEventGetSenderID, "IOHIDEventGetSenderID")
	return optIOHIDEventGetSenderID(event)
}

// HasIOHIDEventGetTimeStamp reports whether IOHIDEventGetTimeStamp exists, once LoadIOKit has run.
func HasIOHIDEventGetTimeStamp() bool { return symIOHIDEventGetTimeStamp != 0 }

// IOHIDEventGetTimeStamp calls the function of that name, which only some systems have, as it is private: ask HasIOHIDEventGetTimeStamp first.
func IOHIDEventGetTimeStamp(event uintptr) uint64 {
	need(symIOHIDEventGetTimeStamp, "IOHIDEventGetTimeStamp")
	return optIOHIDEventGetTimeStamp(event)
}

var (
	symIOHIDEventAppendEvent                uintptr
	symIOHIDEventCreateDigitizerEvent       uintptr
	symIOHIDEventCreateDigitizerFingerEvent uintptr
	symIOHIDEventCreateKeyboardEvent        uintptr
	symIOHIDEventGetSenderID                uintptr
	symIOHIDEventGetTimeStamp               uintptr
	symIOHIDEventSetFloatValue              uintptr
	symIOHIDEventSetIntegerValue            uintptr
	symIOHIDEventSetSenderID                uintptr
)

func init() {
	ioKitLib.bind(&symIOHIDEventAppendEvent, "IOHIDEventAppendEvent")
	ioKitLib.bind(&symIOHIDEventCreateDigitizerEvent, "IOHIDEventCreateDigitizerEvent")
	ioKitLib.bind(&symIOHIDEventCreateDigitizerFingerEvent, "IOHIDEventCreateDigitizerFingerEvent")
	ioKitLib.bind(&symIOHIDEventCreateKeyboardEvent, "IOHIDEventCreateKeyboardEvent")
	ioKitLib.bind(&symIOHIDEventGetSenderID, "IOHIDEventGetSenderID")
	ioKitLib.bind(&symIOHIDEventGetTimeStamp, "IOHIDEventGetTimeStamp")
	ioKitLib.bind(&symIOHIDEventSetFloatValue, "IOHIDEventSetFloatValue")
	ioKitLib.bind(&symIOHIDEventSetIntegerValue, "IOHIDEventSetIntegerValue")
	ioKitLib.bind(&symIOHIDEventSetSenderID, "IOHIDEventSetSenderID")
}
