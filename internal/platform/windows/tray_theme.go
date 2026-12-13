package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

const personalizeRegPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

// windowsThemeDark reports whether a surface should use dark appearance.
// Notification-area tray views sit on the Windows taskbar, which follows
// SystemUsesLightTheme (defaulting to dark when absent on older Windows 10
// builds); windows and panels follow AppsUseLightTheme.
func windowsThemeDark(kind driver.SurfaceKind, readDWORD func(path, name string, fallback uint32) uint32) bool {
	if kind == driver.SurfaceTrayIcon {
		return readDWORD(personalizeRegPath, "SystemUsesLightTheme", 0) == 0
	}
	return readDWORD(personalizeRegPath, "AppsUseLightTheme", 1) == 0
}
