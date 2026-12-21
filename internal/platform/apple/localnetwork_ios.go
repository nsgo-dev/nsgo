//go:build ios

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// LocalNetworkGated says the system keeps the local network from the app, as iOS and tvOS do from 14, below every minimum NSGo builds for.
func LocalNetworkGated() bool { return true }

// appActive says the app is active, which it is not while a system prompt shows over it. Main thread.
func appActive() bool {
	const uiApplicationStateActive = 0
	return ffi.GetInt(ffi.GetID(objc.ID(Class("UIApplication")), sel("sharedApplication")), sel("applicationState")) == uiApplicationStateActive
}
