//go:build darwin

package main

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The center returns only this fixture's requests, never another app's.
func inspect() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), ffi.RegisterName("new"))
	defer ffi.Send(pool, ffi.RegisterName("drain"))
	apple.WatchNotifications()
	center := ffi.GetID(objc.ID(apple.Class("UNUserNotificationCenter")), ffi.RegisterName("currentNotificationCenter"))
	var lines []string
	for _, kind := range []string{"pending", "delivered"} {
		result := make(chan []string, 1)
		callback := objcblock.New(func(_ objc.Block, items objc.ID) {
			var entries []string
			for i := uint(0); i < ffi.GetUint(items, ffi.RegisterName("count")); i++ {
				item := ffi.GetIDOfUint(items, ffi.RegisterName("objectAtIndex:"), i)
				request := item
				if kind == "delivered" {
					request = ffi.GetID(item, ffi.RegisterName("request"))
				}
				id := apple.GoString(ffi.GetID(request, ffi.RegisterName("identifier")))
				content := ffi.GetID(request, ffi.RegisterName("content"))
				title := apple.GoString(ffi.GetID(content, ffi.RegisterName("title")))
				sound := "none"
				if s := ffi.GetID(content, ffi.RegisterName("sound")); s != 0 {
					sound = apple.GoString(ffi.GetID(s, ffi.RegisterName("description")))
				}
				entries = append(entries, fmt.Sprintf("%s %s %q sound %s", kind, id, title, sound))
			}
			result <- entries
		})
		method := "getPendingNotificationRequestsWithCompletionHandler:"
		if kind == "delivered" {
			method = "getDeliveredNotificationsWithCompletionHandler:"
		}
		ffi.SendBlock(center, ffi.RegisterName(method), callback)
		ffi.BlockRelease(callback)
		select {
		case entries := <-result:
			lines = append(lines, entries...)
		case <-time.After(10 * time.Second):
			return "FAIL: query timed out"
		}
	}
	return strings.Join(lines, "\n")
}
