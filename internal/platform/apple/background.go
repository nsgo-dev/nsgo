//go:build darwin

package apple

import (
	"context"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// BackgroundRefreshStorage supplies the app's data directory, shared *core.Store
// and secret store to a background refresh run so handlers work without views.
// Secrets defaults to Keychain{} when nil.
type BackgroundRefreshStorage struct {
	DataDir func() string
	Store   func() any
	Secrets driver.SecretStore
}

func (s BackgroundRefreshStorage) secretStore() driver.SecretStore {
	if s.Secrets != nil {
		return s.Secrets
	}
	return Keychain{}
}

// backgroundRefreshSuffix follows the bundle identifier in the identifier of the app's background refresh: the BGTaskScheduler task nsgo build permits in Info.plist on iOS and tvOS, and the NSBackgroundActivityScheduler activity on macOS.
const backgroundRefreshSuffix = ".refresh"

// backgroundProcessingSuffix follows the bundle identifier in the identifier of the app's background processing task (BGProcessingTask) on iOS and tvOS.
const backgroundProcessingSuffix = ".processing"

// backgroundRefreshID is the identifier of the app's background refresh, "" outside a bundle.
func backgroundRefreshID() string {
	id := GoString(ffi.GetID(ffi.GetID(objc.ID(Class("NSBundle")), sel("mainBundle")), sel("bundleIdentifier")))
	if id == "" {
		return ""
	}
	return id + backgroundRefreshSuffix
}

// backgroundProcessingID is the identifier of the app's background processing task, "" outside a bundle.
func backgroundProcessingID() string {
	id := GoString(ffi.GetID(ffi.GetID(objc.ID(Class("NSBundle")), sel("mainBundle")), sel("bundleIdentifier")))
	if id == "" {
		return ""
	}
	return id + backgroundProcessingSuffix
}

// BackgroundRefreshNotify shows n through the notification center outside any surface, waiting for its answer or ctx.
func BackgroundRefreshNotify(ctx context.Context, n driver.Notification) (bool, error) {
	return backgroundRefreshNotify(ctx, n)
}

// backgroundRefreshNotify shows n through the notification center, outside any surface, and waits for its answer or ctx.
func backgroundRefreshNotify(ctx context.Context, n driver.Notification) (bool, error) {
	answer := make(chan bool, 1)
	WithPool(func() { ShowNotification(n, func(shown bool) { answer <- shown }) })
	select {
	case shown := <-answer:
		return shown, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
