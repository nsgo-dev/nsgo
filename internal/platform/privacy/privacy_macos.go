//go:build darwin && !ios

package privacy

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"structs"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const (
	aeTypeApplicationBundleID    = 0x62756e64 // 'bund'
	aeTypeWildCard               = 0x2a2a2a2a // '****'
	aeErrNotPermitted            = -1743      // errAEEventNotPermitted
	aeErrWouldRequireUserConsent = -1744      // errAEEventWouldRequireUserConsent
)

// aeDesc matches macOS's 64-bit AEDesc (DescType descriptorType; AEDataStorage dataHandle;).
type aeDesc struct {
	_              structs.HostLayout
	descriptorType uint32
	dataHandle     uintptr
}

func loadAE() bool {
	return ffi.LoadAE() && ffi.HasAECreateDesc() && ffi.HasAEDisposeDesc() && ffi.HasAEDeterminePermissionToAutomateTarget()
}

func fromAEStatus(status int32) int {
	switch status {
	case 0:
		return driver.PermissionGranted
	case aeErrWouldRequireUserConsent:
		return driver.PermissionNotAsked
	case aeErrNotPermitted:
		return driver.PermissionDenied
	}
	return driver.PermissionUnknown
}

// automationStatus checks, or with ask requests, macOS Automation permission for the running app with bundleID. When ask is true, AEDeterminePermissionToAutomateTarget may block while the user answers the prompt, so callers must run it off the main thread.
func automationStatus(bundleID string, ask bool) int {
	if bundleID == "" || !loadAE() {
		return driver.PermissionUnknown
	}
	b := []byte(bundleID)
	var desc aeDesc
	if ffi.AECreateDesc(aeTypeApplicationBundleID, &b[0], len(b), unsafe.Pointer(&desc)) != 0 {
		return driver.PermissionUnknown
	}
	defer ffi.AEDisposeDesc(unsafe.Pointer(&desc))
	return fromAEStatus(ffi.AEDeterminePermissionToAutomateTarget(unsafe.Pointer(&desc), aeTypeWildCard, aeTypeWildCard, ask))
}

// loadMacOS loads what only Macs have, through the accessibility API
// (ApplicationServices) and CoreGraphics, whose functions are macOS 10.15's.
func loadMacOS() bool {
	return ffi.LoadApplicationServices() && ffi.LoadCoreGraphics() &&
		ffi.HasAXIsProcessTrusted() && ffi.HasAXIsProcessTrustedWithOptions() &&
		ffi.HasCGPreflightScreenCaptureAccess() && ffi.HasCGRequestScreenCaptureAccess() &&
		ffi.HasCGPreflightListenEventAccess() && ffi.HasCGRequestListenEventAccess()
}

// platformStatus answers what only Macs keep, and the media library, which macOS never tells.
func platformStatus(name string) int {
	switch name {
	case driver.PermissionAccessibility, driver.PermissionScreenRecording, driver.PermissionInputMonitoring:
		if !loadMacOS() {
			return driver.PermissionUnknown
		}
		switch name {
		case driver.PermissionAccessibility:
			return granted(ffi.AXIsProcessTrusted())
		case driver.PermissionScreenRecording:
			return granted(ffi.CGPreflightScreenCaptureAccess())
		}
		return granted(ffi.CGPreflightListenEventAccess())
	case driver.PermissionFullDiskAccess:
		return fullDiskAccess()
	case driver.PermissionAppManagement, driver.PermissionDeveloperTools, driver.PermissionAutomation, driver.PermissionMediaLibrary:
		return driver.PermissionUnknown
	}
	if bundleID, ok := driver.AutomationTarget(name); ok {
		return automationStatus(bundleID, false)
	}
	return driver.PermissionUnavailable
}

// platformAsks says Request answers name with platformRequest: what only Macs keep synchronously, whose prompts need no usage description, and the permissions macOS never asks.
func platformAsks(name string) bool {
	switch name {
	case driver.PermissionMicrophone, driver.PermissionCamera, driver.PermissionContacts,
		driver.PermissionCalendars, driver.PermissionReminders, driver.PermissionPhotos,
		driver.PermissionBluetooth, driver.PermissionTracking:
		return false
	}
	if _, ok := driver.AutomationTarget(name); ok {
		return false
	}
	return true
}

// platformRequest asks for what only Macs keep: Accessibility, Screen Recording and Input Monitoring list the app in their panes as they ask, still off, and answer at once.
func platformRequest(name string) int {
	st := platformStatus(name)
	if st == driver.PermissionGranted || !loadMacOS() {
		return st
	}
	switch name {
	case driver.PermissionAccessibility:
		var trusted bool
		withString("AXTrustedCheckOptionPrompt", func(key objc.ID) {
			options := ffi.GetIDOfIDID(class("NSDictionary"), sel("dictionaryWithObject:forKey:"), ffi.GetIDOfBool(class("NSNumber"), sel("numberWithBool:"), true), key)
			trusted = ffi.AXIsProcessTrustedWithOptions(options)
		})
		return granted(trusted)
	case driver.PermissionScreenRecording:
		return granted(ffi.CGRequestScreenCaptureAccess())
	case driver.PermissionInputMonitoring:
		return granted(ffi.CGRequestListenEventAccess())
	}
	return st
}

// platformAskOnce asks asynchronously for targeted macOS Automation off the main thread.
func platformAskOnce(name string, answer func(int)) {
	if bundleID, ok := driver.AutomationTarget(name); ok {
		go func() { answer(automationStatus(bundleID, true)) }()
		return
	}
	answer(Status(name))
}

// fullDiskAccess reads what only apps with Full Disk Access read: TCC's database of the user, then Safari's files.
func fullDiskAccess() int {
	home, err := os.UserHomeDir()
	if err != nil {
		return driver.PermissionUnknown
	}
	f, err := os.Open(filepath.Join(home, "Library/Application Support/com.apple.TCC/TCC.db"))
	if err == nil {
		f.Close()
		return driver.PermissionGranted
	}
	if errors.Is(err, fs.ErrPermission) {
		return driver.PermissionDenied
	}
	if _, err := os.ReadDir(filepath.Join(home, "Library/Safari")); err == nil {
		return driver.PermissionGranted
	} else if errors.Is(err, fs.ErrPermission) {
		return driver.PermissionDenied
	}
	return driver.PermissionUnknown
}

// ResponsibleExecutable is the executable of the process macOS asks on behalf of, which an app started from another app, as a terminal starts nsgo dev's, is not; ok is false where the system cannot name it.
func ResponsibleExecutable() (path string, ok bool) {
	if !ffi.LoadSystem() || !ffi.HasResponsibilityGetPidResponsibleForPid() || !ffi.HasProcPidpath() {
		return "", false
	}
	pid := ffi.ResponsibilityGetPidResponsibleForPid(int32(os.Getpid()))
	buf := make([]byte, 4096)
	n := ffi.ProcPidpath(pid, &buf[0], uint32(len(buf)))
	if n <= 0 {
		return "", false
	}
	return string(buf[:n]), true
}

// DeclaresUsage reports whether the app macOS asks on behalf of declares key in its Info.plist: the responsible process, which the system ends this one for when it declares none. Where the system cannot name that process, it says yes.
func DeclaresUsage(key string) bool {
	executable, ok := ResponsibleExecutable()
	return !ok || bundleDeclares(executable, key)
}

// bundleDeclares says the Info.plist of the app bundle holding executable declares key; a program outside a bundle declares none. Keys are plain ASCII in both XML and binary property lists.
func bundleDeclares(executable, key string) bool {
	before, _, ok := strings.CutLast(executable, ".app/Contents/")
	if !ok {
		return false
	}
	info, err := os.ReadFile(before + ".app/Contents/Info.plist")
	return err == nil && strings.Contains(string(info), key)
}

// whenAppActive invokes fn immediately on macOS, where ATTrackingManager has no
// UIApplicationStateActive gate.
func whenAppActive(fn func()) { fn() }
