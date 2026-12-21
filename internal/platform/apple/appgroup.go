//go:build darwin

package apple

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// AppGroupContainer returns the shared container granted by the bundle's
// signature. Call on the main thread, as other bundle startup work does.
func AppGroupContainer(group string) (string, error) {
	manager := ffi.GetID(objc.ID(Class("NSFileManager")), Sel("defaultManager"))
	url := ffi.GetIDOfID(manager, Sel("containerURLForSecurityApplicationGroupIdentifier:"), NSString(group))
	path := GoString(ffi.GetID(url, Sel("path")))
	if path == "" {
		return "", fmt.Errorf("nsgo: the app cannot reach the container of its app group %s: its signature must grant the group", group)
	}
	return path, nil
}
