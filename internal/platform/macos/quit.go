//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const (
	quitEventClass = uint32(0x61657674) // 'aevt', kCoreEventClass
	quitEventID    = uint32(0x71756974) // 'quit', kAEQuitApplication
	quitReasonKey  = uint32(0x7768793f) // 'why?', keyAEQuitReason
	errorNumberKey = uint32(0x6572726e) // 'errn', keyErrorNumber
)

// forcedQuitEvents holds the Apple event replies that Run sends after shutdown. Only the main thread uses it.
var forcedQuitEvents []uintptr

func isForcedQuitEvent(event objc.ID) bool {
	if event == 0 || uint32(ffi.GetUint(event, sel("eventClass"))) != quitEventClass || uint32(ffi.GetUint(event, sel("eventID"))) != quitEventID {
		return false
	}
	reason := ffi.GetIDOfUint(event, sel("paramDescriptorForKeyword:"), uint(quitReasonKey))
	if reason == 0 {
		reason = ffi.GetIDOfUint(event, sel("attributeDescriptorForKeyword:"), uint(quitReasonKey))
	}
	code := uint32(ffi.GetUint(reason, sel("enumCodeValue")))
	if code == 0 {
		code = uint32(ffi.GetUint(reason, sel("typeCodeValue")))
	}
	switch code {
	case 0x6c6f676f, // 'logo', kAELogOut
		0x726c676f, // 'rlgo', kAEReallyLogOut
		0x72727374, // 'rrst', kAEShowRestartDialog
		0x72657374, // 'rest', kAERestart
		0x7273646e, // 'rsdn', kAEShowShutdownDialog
		0x73687574: // 'shut', kAEShutDown
		return true
	}
	return false
}

func suspendForcedQuit() bool {
	manager := ffi.GetID(objc.ID(apple.Class("NSAppleEventManager")), sel("sharedAppleEventManager"))
	if !isForcedQuitEvent(ffi.GetID(manager, sel("currentAppleEvent"))) {
		return false
	}
	suspension := ffi.GetUintptr(manager, sel("suspendCurrentAppleEvent"))
	if suspension == 0 {
		return false
	}
	forcedQuitEvents = append(forcedQuitEvents, suspension)
	return true
}

// replyToForcedQuits acknowledges the system's quit after OnQuit and the storage flush. Holding the Apple event reply lets Run stop the event loop and return, while AppKit's own termination replies would cancel the Apple event or exit the process.
func replyToForcedQuits() {
	if len(forcedQuitEvents) == 0 {
		return
	}
	manager := ffi.GetID(objc.ID(apple.Class("NSAppleEventManager")), sel("sharedAppleEventManager"))
	for _, suspension := range forcedQuitEvents {
		reply := ffi.GetIDOfUintptr(manager, sel("replyAppleEventForSuspensionID:"), suspension)
		const nullDescriptor, errorStringKey = uint32(0x6e756c6c), uint32(0x65727273) // 'null', 'errs'
		if reply != 0 && uint32(ffi.GetUint(reply, sel("descriptorType"))) != nullDescriptor {
			ffi.SendUint(reply, sel("removeParamDescriptorWithKeyword:"), uint(errorNumberKey))
			ffi.SendUint(reply, sel("removeParamDescriptorWithKeyword:"), uint(errorStringKey))
		}
		ffi.SendUintptr(manager, sel("resumeWithSuspensionID:"), suspension)
	}
	forcedQuitEvents = nil
}
