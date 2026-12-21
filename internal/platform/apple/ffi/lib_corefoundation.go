//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
	"unsafe"
)

// CoreFoundation's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreFoundationCalls interface {
	//c0:fn symCFAttributedStringSetAttributes
	CFAttributedStringSetAttributes(str uintptr, loc int, length int, attrs uintptr, clearOtherAttributes bool)
	//c0:fn symCFBundleGetIdentifier
	CFBundleGetIdentifier(bundle uintptr) uintptr
	//c0:fn symCFBundleGetMainBundle
	CFBundleGetMainBundle() uintptr
	//c0:fn symCFDataSetLength
	CFDataSetLength(theData uintptr, length int)
	//c0:fn symCFDictionarySetValue
	CFDictionarySetValue(theDict uintptr, key uintptr, value uintptr)
	//c0:fn symCFEqual
	CFEqual(cf1 uintptr, cf2 uintptr) bool
	//c0:fn symCFNotificationCenterAddObserver
	CFNotificationCenterAddObserver(center uintptr, observer uintptr, callBack uintptr, name objc.ID, object uintptr, suspensionBehavior int)
	//c0:fn symCFNotificationCenterGetDarwinNotifyCenter
	CFNotificationCenterGetDarwinNotifyCenter() uintptr
	//c0:fn symCFNotificationCenterGetLocalCenter
	CFNotificationCenterGetLocalCenter() uintptr
	//c0:fn symCFNotificationCenterPostNotification
	CFNotificationCenterPostNotification(center uintptr, name objc.ID, object uintptr, userInfo uintptr, deliverImmediately bool)
	//c0:fn symCFNotificationCenterRemoveObserver
	CFNotificationCenterRemoveObserver(center uintptr, observer uintptr, name objc.ID, object uintptr)
	//c0:fn symCFRunLoopAddSource
	CFRunLoopAddSource(rl uintptr, source uintptr, mode uintptr)
	//c0:fn symCFRunLoopGetMain
	CFRunLoopGetMain() uintptr
	//c0:fn symCFRunLoopPerformBlock
	CFRunLoopPerformBlock(rl uintptr, mode uintptr, block objc.Block)
	//c0:fn symCFRunLoopWakeUp
	CFRunLoopWakeUp(rl uintptr)
	//c0:fn symCFStringTokenizerAdvanceToNextToken
	CFStringTokenizerAdvanceToNextToken(tokenizer uintptr) uintptr
	//c0:fn symCFStringTokenizerGoToTokenAtIndex
	CFStringTokenizerGoToTokenAtIndex(tokenizer uintptr, index int) uintptr
	//c0:fn symCFURLCreateFromFileSystemRepresentation
	CFURLCreateFromFileSystemRepresentation(allocator uintptr, buffer *byte, bufLen int, isDirectory bool) uintptr
	//c0:fn symCFStringCreateWithCString
	CFStringCreateWithCString(alloc uintptr, cStr *byte, encoding uint32) uintptr
}

// CoreFoundation's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreFoundationLeaves interface {
	// CoreFoundation getters read and creators copy or retain plain
	// CoreFoundation values: retaining never calls Go.
	//c0:fn symCFArrayCreate
	CFArrayCreate(allocator uintptr, values *uintptr, numValues int, callBacks uintptr) uintptr
	//c0:fn symCFArrayGetCount
	CFArrayGetCount(theArray uintptr) int
	//c0:fn symCFArrayGetValueAtIndex
	CFArrayGetValueAtIndex(theArray uintptr, idx int) uintptr
	//c0:fn symCFAttributedStringCreate
	CFAttributedStringCreate(alloc uintptr, str uintptr, attributes uintptr) uintptr
	//c0:fn symCFAttributedStringCreateMutableCopy
	CFAttributedStringCreateMutableCopy(alloc uintptr, maxLength int, aStr uintptr) uintptr
	//c0:fn symCFAttributedStringCreateWithSubstring
	CFAttributedStringCreateWithSubstring(alloc uintptr, str uintptr, loc int, length int) uintptr
	//c0:fn symCFAttributedStringGetAttributes
	CFAttributedStringGetAttributes(aStr uintptr, loc int, effectiveRange *CFRange) uintptr
	//c0:fn symCFAttributedStringGetLength
	CFAttributedStringGetLength(aStr uintptr) int
	//c0:fn symCFBooleanGetTypeID
	CFBooleanGetTypeID() uintptr
	//c0:fn symCFBooleanGetValue
	CFBooleanGetValue(boolean uintptr) bool
	//c0:fn symCFDataCreate
	CFDataCreate(allocator uintptr, bytes *byte, length int) uintptr
	//c0:fn symCFDataCreateMutable
	CFDataCreateMutable(allocator uintptr, capacity int) uintptr
	//c0:fn symCFDataGetBytePtr
	CFDataGetBytePtr(theData uintptr) *byte
	//c0:fn symCFDataGetLength
	CFDataGetLength(theData uintptr) int
	//c0:fn symCFDataGetMutableBytePtr
	CFDataGetMutableBytePtr(theData uintptr) unsafe.Pointer
	//c0:fn symCFDictionaryCreate
	CFDictionaryCreate(allocator uintptr, keys *uintptr, values *uintptr, numValues int, keyCallBacks uintptr, valueCallBacks uintptr) uintptr
	//c0:fn symCFDictionaryCreateMutableCopy
	CFDictionaryCreateMutableCopy(allocator uintptr, capacity int, theDict uintptr) uintptr
	//c0:fn symCFDictionaryGetValue
	CFDictionaryGetValue(theDict uintptr, key uintptr) uintptr
	//c0:fn symCFGetRetainCount
	CFGetRetainCount(cf uintptr) int
	//c0:fn symCFGetTypeID
	CFGetTypeID(cf uintptr) uintptr
	//c0:fn symCFNumberCreate
	CFNumberCreate(allocator uintptr, theType int, valuePtr unsafe.Pointer) uintptr
	//c0:fn symCFNumberGetValue
	CFNumberGetValue(number uintptr, theType int, valuePtr unsafe.Pointer) bool
	//c0:fn symCFStringGetCString
	CFStringGetCString(theString uintptr, buffer *byte, bufferSize int, encoding uint32) bool
	//c0:fn symCFStringGetLength
	CFStringGetLength(theString uintptr) int
	//c0:fn symCFStringTokenizerCreate
	CFStringTokenizerCreate(alloc uintptr, str uintptr, loc int, length int, options uintptr, locale uintptr) uintptr
	//c0:fn symCFStringTokenizerGetCurrentTokenRange
	CFStringTokenizerGetCurrentTokenRange(tokenizer uintptr) CFRange
}

var (
	symCFArrayCreate                             uintptr
	symCFArrayGetCount                           uintptr
	symCFArrayGetValueAtIndex                    uintptr
	symCFAttributedStringCreate                  uintptr
	symCFAttributedStringCreateMutableCopy       uintptr
	symCFAttributedStringCreateWithSubstring     uintptr
	symCFAttributedStringGetAttributes           uintptr
	symCFAttributedStringGetLength               uintptr
	symCFAttributedStringSetAttributes           uintptr
	symCFBooleanGetTypeID                        uintptr
	symCFBooleanGetValue                         uintptr
	symCFBundleGetIdentifier                     uintptr
	symCFBundleGetMainBundle                     uintptr
	symCFDataCreate                              uintptr
	symCFDataCreateMutable                       uintptr
	symCFDataGetBytePtr                          uintptr
	symCFDataGetLength                           uintptr
	symCFDataGetMutableBytePtr                   uintptr
	symCFDataSetLength                           uintptr
	symCFDictionaryCreate                        uintptr
	symCFDictionaryCreateMutableCopy             uintptr
	symCFDictionaryGetValue                      uintptr
	symCFDictionarySetValue                      uintptr
	symCFEqual                                   uintptr
	symCFGetRetainCount                          uintptr
	symCFGetTypeID                               uintptr
	symCFNotificationCenterAddObserver           uintptr
	symCFNotificationCenterGetDarwinNotifyCenter uintptr
	symCFNotificationCenterGetLocalCenter        uintptr
	symCFNotificationCenterPostNotification      uintptr
	symCFNotificationCenterRemoveObserver        uintptr
	symCFNumberCreate                            uintptr
	symCFNumberGetValue                          uintptr
	symCFRunLoopAddSource                        uintptr
	symCFRunLoopGetMain                          uintptr
	symCFRunLoopPerformBlock                     uintptr
	symCFRunLoopWakeUp                           uintptr
	symCFStringGetCString                        uintptr
	symCFStringGetLength                         uintptr
	symCFStringTokenizerAdvanceToNextToken       uintptr
	symCFStringTokenizerCreate                   uintptr
	symCFStringTokenizerGetCurrentTokenRange     uintptr
	symCFStringTokenizerGoToTokenAtIndex         uintptr
	symCFURLCreateFromFileSystemRepresentation   uintptr
	symCFStringCreateWithCString                 uintptr
)

func init() {
	coreFoundationLib.bind(&symCFArrayCreate, "CFArrayCreate")
	coreFoundationLib.bind(&symCFArrayGetCount, "CFArrayGetCount")
	coreFoundationLib.bind(&symCFArrayGetValueAtIndex, "CFArrayGetValueAtIndex")
	coreFoundationLib.bind(&symCFAttributedStringCreate, "CFAttributedStringCreate")
	coreFoundationLib.bind(&symCFAttributedStringCreateMutableCopy, "CFAttributedStringCreateMutableCopy")
	coreFoundationLib.bind(&symCFAttributedStringCreateWithSubstring, "CFAttributedStringCreateWithSubstring")
	coreFoundationLib.bind(&symCFAttributedStringGetAttributes, "CFAttributedStringGetAttributes")
	coreFoundationLib.bind(&symCFAttributedStringGetLength, "CFAttributedStringGetLength")
	coreFoundationLib.bind(&symCFAttributedStringSetAttributes, "CFAttributedStringSetAttributes")
	coreFoundationLib.bind(&symCFBooleanGetTypeID, "CFBooleanGetTypeID")
	coreFoundationLib.bind(&symCFBooleanGetValue, "CFBooleanGetValue")
	coreFoundationLib.bind(&symCFBundleGetIdentifier, "CFBundleGetIdentifier")
	coreFoundationLib.bind(&symCFBundleGetMainBundle, "CFBundleGetMainBundle")
	coreFoundationLib.bind(&symCFDataCreate, "CFDataCreate")
	coreFoundationLib.bind(&symCFDataCreateMutable, "CFDataCreateMutable")
	coreFoundationLib.bind(&symCFDataGetBytePtr, "CFDataGetBytePtr")
	coreFoundationLib.bind(&symCFDataGetLength, "CFDataGetLength")
	coreFoundationLib.bind(&symCFDataGetMutableBytePtr, "CFDataGetMutableBytePtr")
	coreFoundationLib.bind(&symCFDataSetLength, "CFDataSetLength")
	coreFoundationLib.bind(&symCFDictionaryCreate, "CFDictionaryCreate")
	coreFoundationLib.bind(&symCFDictionaryCreateMutableCopy, "CFDictionaryCreateMutableCopy")
	coreFoundationLib.bind(&symCFDictionaryGetValue, "CFDictionaryGetValue")
	coreFoundationLib.bind(&symCFDictionarySetValue, "CFDictionarySetValue")
	coreFoundationLib.bind(&symCFEqual, "CFEqual")
	coreFoundationLib.bind(&symCFGetRetainCount, "CFGetRetainCount")
	coreFoundationLib.bind(&symCFGetTypeID, "CFGetTypeID")
	coreFoundationLib.bind(&symCFNotificationCenterAddObserver, "CFNotificationCenterAddObserver")
	coreFoundationLib.bind(&symCFNotificationCenterGetDarwinNotifyCenter, "CFNotificationCenterGetDarwinNotifyCenter")
	coreFoundationLib.bind(&symCFNotificationCenterGetLocalCenter, "CFNotificationCenterGetLocalCenter")
	coreFoundationLib.bind(&symCFNotificationCenterPostNotification, "CFNotificationCenterPostNotification")
	coreFoundationLib.bind(&symCFNotificationCenterRemoveObserver, "CFNotificationCenterRemoveObserver")
	coreFoundationLib.bind(&symCFNumberCreate, "CFNumberCreate")
	coreFoundationLib.bind(&symCFNumberGetValue, "CFNumberGetValue")
	coreFoundationLib.bind(&symCFRunLoopAddSource, "CFRunLoopAddSource")
	coreFoundationLib.bind(&symCFRunLoopGetMain, "CFRunLoopGetMain")
	coreFoundationLib.bind(&symCFRunLoopPerformBlock, "CFRunLoopPerformBlock")
	coreFoundationLib.bind(&symCFRunLoopWakeUp, "CFRunLoopWakeUp")
	coreFoundationLib.bind(&symCFStringGetCString, "CFStringGetCString")
	coreFoundationLib.bind(&symCFStringGetLength, "CFStringGetLength")
	coreFoundationLib.bind(&symCFStringTokenizerAdvanceToNextToken, "CFStringTokenizerAdvanceToNextToken")
	coreFoundationLib.bind(&symCFStringTokenizerCreate, "CFStringTokenizerCreate")
	coreFoundationLib.bind(&symCFStringTokenizerGetCurrentTokenRange, "CFStringTokenizerGetCurrentTokenRange")
	coreFoundationLib.bind(&symCFStringTokenizerGoToTokenAtIndex, "CFStringTokenizerGoToTokenAtIndex")
	coreFoundationLib.bind(&symCFURLCreateFromFileSystemRepresentation, "CFURLCreateFromFileSystemRepresentation")
	coreFoundationLib.bind(&symCFStringCreateWithCString, "CFStringCreateWithCString")
}
