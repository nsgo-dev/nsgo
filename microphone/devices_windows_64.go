//go:build windows && (amd64 || arm64)

package microphone

import "syscall"

// micNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// PROPERTYKEY is 20 bytes, passed by pointer on Windows amd64 and arm64.
func micNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_ *micDeviceNotifier, _, _ uintptr) uintptr { return sOK })
}
