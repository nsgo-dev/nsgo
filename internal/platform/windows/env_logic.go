package windows

import (
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// spiSetWorkArea is Win32 SPI_SETWORKAREA (WM_SETTINGCHANGE wParam when the
	// taskbar or desktop work area changes).
	spiSetWorkArea uintptr = 0x002F
)

// cachedDisplayEntry pairs a Win32 HMONITOR handle with its resolved DisplayInfo.
type cachedDisplayEntry struct {
	monitor uintptr
	display driver.DisplayInfo
}

// displaySnapshotCache caches system-wide display geometry, refresh rates, and
// HDR metadata so window activation, movement, resize, and frontmost updates
// never re-enumerate DXGI adapters or DisplayConfig paths on the Win32 UI thread.
// Callers invalidate it on display, DPI, and display-affecting setting changes.
type displaySnapshotCache struct {
	mu      sync.Mutex
	gen     uint64
	valid   bool
	entries []cachedDisplayEntry
}

// get returns a copy of the cached display list and the ID matching
// currentMonitor. When the cache is invalid or currentMonitor is non-zero and
// absent from the cached snapshot (for example, a monitor hot-plug race before
// WM_DISPLAYCHANGE arrives), refresh is called outside the lock to rebuild it.
func (c *displaySnapshotCache) get(currentMonitor uintptr, refresh func() []cachedDisplayEntry) ([]driver.DisplayInfo, string) {
	c.mu.Lock()
	if c.valid {
		if displays, currentID, found := extractDisplaySnapshot(c.entries, currentMonitor); currentMonitor == 0 || found {
			c.mu.Unlock()
			return displays, currentID
		}
	}
	gen := c.gen
	c.mu.Unlock()

	entries := refresh()
	c.mu.Lock()
	if c.gen == gen {
		c.entries = slices.Clone(entries)
		c.valid = true
	}
	c.mu.Unlock()
	displays, currentID, _ := extractDisplaySnapshot(entries, currentMonitor)
	return displays, currentID
}

// refreshAndGet forces a fresh display query (used by eager environment reads)
// and updates the cache unless a concurrent invalidation occurred.
func (c *displaySnapshotCache) refreshAndGet(currentMonitor uintptr, refresh func() []cachedDisplayEntry) ([]driver.DisplayInfo, string) {
	c.mu.Lock()
	c.gen++
	gen := c.gen
	c.valid = false
	c.entries = nil
	c.mu.Unlock()

	entries := refresh()
	c.mu.Lock()
	if c.gen == gen {
		c.entries = slices.Clone(entries)
		c.valid = true
	}
	c.mu.Unlock()
	displays, currentID, _ := extractDisplaySnapshot(entries, currentMonitor)
	return displays, currentID
}

// invalidate clears the cached display snapshot so the next read re-queries
// monitor layout, refresh rates, and HDR metadata.
func (c *displaySnapshotCache) invalidate() {
	c.mu.Lock()
	c.gen++
	c.valid = false
	c.entries = nil
	c.mu.Unlock()
}

func extractDisplaySnapshot(entries []cachedDisplayEntry, currentMonitor uintptr) (displays []driver.DisplayInfo, currentID string, found bool) {
	if len(entries) == 0 {
		return nil, "", false
	}
	displays = make([]driver.DisplayInfo, len(entries))
	for i, entry := range entries {
		displays[i] = entry.display
		if currentMonitor != 0 && entry.monitor == currentMonitor {
			currentID = entry.display.ID
			found = true
		}
	}
	return displays, currentID, found
}

// shouldInvalidateDisplayCacheOnSettingChange reports whether a WM_SETTINGCHANGE
// broadcast can affect display work areas, DPI, or HDR/SDR white-level metadata.
// Known non-display sections (locale/timezone, environment variables, accent/dark
// theme, and background Group Policy refreshes) keep the cached snapshot intact.
func shouldInvalidateDisplayCacheOnSettingChange(wParam uintptr, section string) bool {
	if wParam == spiSetWorkArea {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(section)) {
	case "intl", "environment", "immersivecolorset", "policy":
		return false
	default:
		return true
	}
}

// shouldUpdateAppSurface reports whether a window environment change should
// refresh its hidden primary root surface's aggregate lifecycle.
func shouldUpdateAppSurface(updateHost, lifecycleChanged bool) bool {
	return updateHost && lifecycleChanged
}

// patchLifecycleEnv updates only Lifecycle on env and reports whether it changed.
func patchLifecycleEnv(env *driver.Environment, lifecycle driver.Lifecycle) bool {
	if env.Lifecycle == lifecycle {
		return false
	}
	env.Lifecycle = lifecycle
	return true
}

// patchFrontmostEnv updates FrontmostApp on env, clears EnvLazyFrontmost from
// env.Lazy, and reports whether either changed.
func patchFrontmostEnv(env *driver.Environment, app driver.FrontmostAppInfo) bool {
	wasLazy := env.Lazy&driver.EnvLazyFrontmost != 0
	if !wasLazy && env.FrontmostApp == app {
		return false
	}
	env.FrontmostApp = app
	env.Lazy &^= driver.EnvLazyFrontmost
	return true
}

// patchPowerEnv updates LowPowerMode and Battery on env and reports whether
// either changed.
func patchPowerEnv(env *driver.Environment, lowPower driver.LowPowerMode, bat driver.Battery) bool {
	if env.LowPowerMode == lowPower && env.Battery == bat {
		return false
	}
	env.LowPowerMode = lowPower
	env.Battery = bat
	return true
}

// windowStateSnapshot holds the per-window state fields updated incrementally
// on show/hide, size, move, maximize, chrome, or embedded-root transitions
// without rebuilding the full OS environment.
type windowStateSnapshot struct {
	pixelRatio  float32
	titleBar    driver.Edges
	maximized   bool
	fullScreen  bool
	minimized   bool
	windowFrame driver.WindowFrame
	lifecycle   driver.Lifecycle
	displays    []driver.DisplayInfo
	displayID   string
	wideColor   bool
}

// patchWindowStateEnv applies snap to env in place and reports whether anything
// changed along with which dependent side effects (host lifecycle, docked-panel
// display layout, or dev frame notification) are needed.
func patchWindowStateEnv(env *driver.Environment, snap windowStateSnapshot) (changed, lifecycleChanged, displaysChanged, frameChanged bool) {
	lifecycleChanged = env.Lifecycle != snap.lifecycle
	displaysChanged = !slices.Equal(env.Displays, snap.displays)
	frameChanged = env.WindowFrame != snap.windowFrame
	if !lifecycleChanged && !displaysChanged && !frameChanged &&
		env.PixelRatio == snap.pixelRatio &&
		env.TitleBar == snap.titleBar &&
		env.Maximized == snap.maximized &&
		env.FullScreen == snap.fullScreen &&
		env.Minimized == snap.minimized &&
		env.DisplayID == snap.displayID &&
		env.WideColor == snap.wideColor {
		return false, false, false, false
	}
	env.PixelRatio = snap.pixelRatio
	env.TitleBar = snap.titleBar
	env.Maximized = snap.maximized
	env.FullScreen = snap.fullScreen
	env.Minimized = snap.minimized
	env.WindowFrame = snap.windowFrame
	env.Lifecycle = snap.lifecycle
	env.Displays = snap.displays
	env.DisplayID = snap.displayID
	env.WideColor = snap.wideColor
	return true, lifecycleChanged, displaysChanged, frameChanged
}
