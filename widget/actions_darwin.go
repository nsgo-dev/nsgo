//go:build darwin

package widget

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var actionListening sync.Once

// listen has the library report presses and push tokens, which it keeps until then: the press that started the app in the background waits for it.
func listen() {
	if _, err := containerDir(); err != nil {
		return
	}
	actionListening.Do(func() {
		lib, err := kit()
		if err != nil {
			return
		}
		if ffi.BindActivityListen(lib) != "" {
			return
		}
		ffi.ActivityEvent = func(event int32, id, value uintptr) {
			a, v := cString(id), cString(value)
			switch event {
			case eventPress:
				pressed(ActivityPress{Activity: activityByID(a), Action: v})
			case eventToken:
				tokenChanged(PushToken{Activity: activityByID(a), Token: v})
			case eventStartToken:
				tokenChanged(PushToken{Token: v})
			}
		}
		ffi.ActivityListen(ffi.ActivityEventCallback())
	})
}
