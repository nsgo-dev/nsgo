//go:build ios

package ios

import (
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// hardwareModel is the hardware's model identifier, such as "iPhone15,2". A simulator's sysctl names the Mac's architecture, so there it is the simulated device's identifier from SIMULATOR_MODEL_IDENTIFIER; UIDevice's generic model, such as "iPhone", when neither says.
var (
	hardwareModelOnce sync.Once
	hardwareModelVal  string
)

func hardwareModel() string {
	hardwareModelOnce.Do(func() {
		hardwareModelVal = func() string {
			if model := apple.ModelIdentifier(); model != "" {
				return model
			}
			return apple.GoString(ffi.GetID(ffi.GetID(objc.ID(apple.Class("UIDevice")), sel("currentDevice")), sel("model")))
		}()
	})
	return hardwareModelVal
}

// deviceIdentity returns the name the user gave the device and its model identifier. Without the user-assigned-device-name entitlement, iOS 16 and later answer UIDevice's name with its generic model, such as "iPhone", which names no device, so the name is empty then.
func deviceIdentity() (name, model string) {
	if device := ffi.GetID(objc.ID(apple.Class("UIDevice")), sel("currentDevice")); device != 0 {
		name = apple.GoString(ffi.GetID(device, sel("name")))
		if name == apple.GoString(ffi.GetID(device, sel("model"))) {
			name = ""
		}
	}
	return name, hardwareModel()
}
