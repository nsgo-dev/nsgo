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
	CFAttributedStringSetAttributes(str uintptr, loc int, length int, attrs uintptr, a4 bool)
	//c0:fn symCFBundleGetIdentifier
	CFBundleGetIdentifier(bundle uintptr) uintptr
	//c0:fn symCFBundleGetMainBundle
	CFBundleGetMainBundle() uintptr
	//c0:fn symCFDataSetLength
	CFDataSetLength(data uintptr, n int)
	//c0:fn symCFDictionarySetValue
	CFDictionarySetValue(dict uintptr, key uintptr, val uintptr)
	//c0:fn symCFEqual
	CFEqual(a0 uintptr, a1 uintptr) bool
	//c0:fn symCFNotificationCenterAddObserver
	CFNotificationCenterAddObserver(a0 uintptr, a1 uintptr, a2 uintptr, a3 objc.ID, a4 uintptr, a5 int)
	//c0:fn symCFNotificationCenterGetDarwinNotifyCenter
	CFNotificationCenterGetDarwinNotifyCenter() uintptr
	//c0:fn symCFNotificationCenterGetLocalCenter
	CFNotificationCenterGetLocalCenter() uintptr
	//c0:fn symCFNotificationCenterPostNotification
	CFNotificationCenterPostNotification(center uintptr, name objc.ID, object uintptr, userInfo uintptr, deliverImmediately bool)
	//c0:fn symCFNotificationCenterRemoveObserver
	CFNotificationCenterRemoveObserver(a0 uintptr, a1 uintptr, a2 objc.ID, a3 uintptr)
	//c0:fn symCFRunLoopAddSource
	CFRunLoopAddSource(a0 uintptr, a1 uintptr, a2 uintptr)
	//c0:fn symCFRunLoopGetMain
	CFRunLoopGetMain() uintptr
	//c0:fn symCFRunLoopPerformBlock
	CFRunLoopPerformBlock(rl uintptr, mode uintptr, block objc.Block)
	//c0:fn symCFRunLoopWakeUp
	CFRunLoopWakeUp(rl uintptr)
	//c0:fn symCFStringTokenizerAdvanceToNextToken
	CFStringTokenizerAdvanceToNextToken(tok uintptr) uintptr
	//c0:fn symCFStringTokenizerGoToTokenAtIndex
	CFStringTokenizerGoToTokenAtIndex(tok uintptr, index int) uintptr
	//c0:fn symCFURLCreateFromFileSystemRepresentation
	CFURLCreateFromFileSystemRepresentation(alloc uintptr, buf *byte, n int, dir bool) uintptr
	//c0:fn symCFStringCreateWithCString
	CFStringCreateWithCString(alloc uintptr, text *byte, encoding uint32) uintptr
}

// CoreFoundation's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreFoundationLeaves interface {
	// CoreFoundation getters read and creators copy or retain plain
	// CoreFoundation values: retaining never calls Go.
	//c0:fn symCFArrayCreate
	CFArrayCreate(alloc uintptr, values *uintptr, n int, cb uintptr) uintptr
	//c0:fn symCFArrayGetCount
	CFArrayGetCount(a0 uintptr) int
	//c0:fn symCFArrayGetValueAtIndex
	CFArrayGetValueAtIndex(arr uintptr, i int) uintptr
	//c0:fn symCFAttributedStringCreate
	CFAttributedStringCreate(alloc uintptr, str uintptr, attrs uintptr) uintptr
	//c0:fn symCFAttributedStringCreateMutableCopy
	CFAttributedStringCreateMutableCopy(alloc uintptr, a1 int, str uintptr) uintptr
	//c0:fn symCFAttributedStringCreateWithSubstring
	CFAttributedStringCreateWithSubstring(alloc uintptr, str uintptr, loc int, length int) uintptr
	//c0:fn symCFAttributedStringGetAttributes
	CFAttributedStringGetAttributes(str uintptr, loc int, effective *CFRange) uintptr
	//c0:fn symCFAttributedStringGetLength
	CFAttributedStringGetLength(a0 uintptr) int
	//c0:fn symCFBooleanGetTypeID
	CFBooleanGetTypeID() uintptr
	//c0:fn symCFBooleanGetValue
	CFBooleanGetValue(b uintptr) bool
	//c0:fn symCFDataCreate
	CFDataCreate(alloc uintptr, bytes *byte, n int) uintptr
	//c0:fn symCFDataCreateMutable
	CFDataCreateMutable(alloc uintptr, capacity int) uintptr
	//c0:fn symCFDataGetBytePtr
	CFDataGetBytePtr(data uintptr) *byte
	//c0:fn symCFDataGetLength
	CFDataGetLength(data uintptr) int
	//c0:fn symCFDataGetMutableBytePtr
	CFDataGetMutableBytePtr(data uintptr) unsafe.Pointer
	//c0:fn symCFDictionaryCreate
	CFDictionaryCreate(alloc uintptr, keys *uintptr, values *uintptr, n int, keyCB uintptr, valueCB uintptr) uintptr
	//c0:fn symCFDictionaryCreateMutableCopy
	CFDictionaryCreateMutableCopy(alloc uintptr, a1 int, dict uintptr) uintptr
	//c0:fn symCFDictionaryGetValue
	CFDictionaryGetValue(dict uintptr, key uintptr) uintptr
	//c0:fn symCFGetRetainCount
	CFGetRetainCount(a0 uintptr) int
	//c0:fn symCFGetTypeID
	CFGetTypeID(ref uintptr) uintptr
	//c0:fn symCFNumberCreate
	CFNumberCreate(alloc uintptr, kind int, value unsafe.Pointer) uintptr
	//c0:fn symCFNumberGetValue
	CFNumberGetValue(num uintptr, kind int, value unsafe.Pointer) bool
	//c0:fn symCFStringGetCString
	CFStringGetCString(str uintptr, buf *byte, size int, encoding uint32) bool
	//c0:fn symCFStringGetLength
	CFStringGetLength(str uintptr) int
	//c0:fn symCFStringTokenizerCreate
	CFStringTokenizerCreate(alloc uintptr, str uintptr, loc int, length int, options uintptr, locale uintptr) uintptr
	//c0:fn symCFStringTokenizerGetCurrentTokenRange
	CFStringTokenizerGetCurrentTokenRange(tok uintptr) CFRange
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
