//go:build ios

package main

import (
	"math"
	"strings"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func center() objc.ID {
	return objc.ID(apple.Class("UNUserNotificationCenter")).Send(objc.RegisterName("currentNotificationCenter"))
}

// allowNotifications asks for provisional notifications, which show quietly.
func allowNotifications(done func(bool)) {
	const alert, provisional = 1 << 2, 1 << 6
	apple.WithPool(func() {
		answer := objcblock.New(func(_ objc.Block, ok bool, _ objc.ID) { done(ok) })
		center().Send(objc.RegisterName("requestAuthorizationWithOptions:completionHandler:"), uint(alert|provisional), answer)
		answer.Release()
	})
}

// delivered answers with the identifiers of the notifications iOS shows for the app.
func delivered(done func(string)) {
	apple.WithPool(func() {
		answer := objcblock.New(func(_ objc.Block, items objc.ID) {
			var ids []string
			apple.ForEach(items, func(item objc.ID) {
				ids = append(ids, apple.GoString(item.Send(objc.RegisterName("request")).Send(objc.RegisterName("identifier"))))
			})
			done(strings.Join(ids, ","))
		})
		center().Send(objc.RegisterName("getDeliveredNotificationsWithCompletionHandler:"), answer)
		answer.Release()
	})
}

// remaining is how long iOS still lets the app run in the background.
func remaining() string {
	app := objc.ID(apple.Class("UIApplication")).Send(objc.RegisterName("sharedApplication"))
	s := objc.Send[float64](app, objc.RegisterName("backgroundTimeRemaining"))
	if s > math.MaxInt32 {
		return "unlimited"
	}
	return time.Duration(s * float64(time.Second)).Round(time.Millisecond).String()
}
