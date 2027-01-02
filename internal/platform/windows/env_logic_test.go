package windows

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDisplaySnapshotCacheHitInvalidateAndHotPlug(t *testing.T) {
	var cache displaySnapshotCache
	refreshes := 0
	currentEntries := []cachedDisplayEntry{
		{
			monitor: 101,
			display: driver.DisplayInfo{ID: `\\.\DISPLAY1`, Main: true, Scale: 1, HDR: false},
		},
		{
			monitor: 202,
			display: driver.DisplayInfo{ID: `\\.\DISPLAY2`, Scale: 1.5, HDR: true, HDRSupported: true, HDRHeadroom: 3.0},
		},
	}
	refresh := func() []cachedDisplayEntry {
		refreshes++
		return slices.Clone(currentEntries)
	}

	// First read populates the cache once.
	displays, id := cache.get(101, refresh)
	if refreshes != 1 {
		t.Fatalf("initial refreshes = %d, want 1", refreshes)
	}
	if id != `\\.\DISPLAY1` || len(displays) != 2 {
		t.Fatalf("initial get = (%d displays, %q), want (2, DISPLAY1)", len(displays), id)
	}

	// Subsequent reads for the same monitor, another known monitor, or monitor 0
	// hit the cache without re-querying DXGI/DisplayConfig.
	displays2, id2 := cache.get(202, refresh)
	if refreshes != 1 {
		t.Fatalf("known second monitor triggered refresh: refreshes = %d, want 1", refreshes)
	}
	if id2 != `\\.\DISPLAY2` || !displayWideColor(displays2, id2) {
		t.Fatalf("second monitor get = (%q, wide=%v), want (DISPLAY2, true)", id2, displayWideColor(displays2, id2))
	}
	if _, id0 := cache.get(0, refresh); refreshes != 1 || id0 != "" {
		t.Fatalf("hidden monitor get: refreshes=%d id=%q, want (1, empty)", refreshes, id0)
	}

	// Mutating a returned slice must not corrupt cached entries.
	displays[0].ID = "corrupted"
	displaysCheck, idCheck := cache.get(101, refresh)
	if refreshes != 1 || displaysCheck[0].ID != `\\.\DISPLAY1` || idCheck != `\\.\DISPLAY1` {
		t.Fatalf("cache was aliased to caller slice: refreshes=%d first=%q id=%q", refreshes, displaysCheck[0].ID, idCheck)
	}

	// A monitor handle missing from the cached snapshot (hot-plug race before
	// WM_DISPLAYCHANGE arrives) triggers a refresh automatically.
	currentEntries = append(currentEntries, cachedDisplayEntry{
		monitor: 303,
		display: driver.DisplayInfo{ID: `\\.\DISPLAY3`, Scale: 2, HDR: true},
	})
	displays3, id3 := cache.get(303, refresh)
	if refreshes != 2 {
		t.Fatalf("hot-plugged monitor refreshes = %d, want 2", refreshes)
	}
	if id3 != `\\.\DISPLAY3` || len(displays3) != 3 {
		t.Fatalf("hot-plugged monitor = (%d displays, %q), want (3, DISPLAY3)", len(displays3), id3)
	}

	// Explicit invalidation forces one refresh, and subsequent reads hit again.
	cache.invalidate()
	_, idAfterInv := cache.get(101, refresh)
	if refreshes != 3 || idAfterInv != `\\.\DISPLAY1` {
		t.Fatalf("after invalidate: refreshes=%d id=%q, want (3, DISPLAY1)", refreshes, idAfterInv)
	}
	_, _ = cache.get(202, refresh)
	if refreshes != 3 {
		t.Fatalf("post-invalidate cache hit failed: refreshes=%d, want 3", refreshes)
	}

	// Eager refreshAndGet always queries fresh and repopulates the cache.
	_, _ = cache.refreshAndGet(101, refresh)
	if refreshes != 4 {
		t.Fatalf("refreshAndGet refreshes=%d, want 4", refreshes)
	}
	_, _ = cache.get(101, refresh)
	if refreshes != 4 {
		t.Fatalf("get after refreshAndGet refreshes=%d, want 4", refreshes)
	}
}

func TestDisplaySnapshotCacheConcurrentInvalidationDropsStaleSnapshot(t *testing.T) {
	var cache displaySnapshotCache
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan []driver.DisplayInfo, 1)

	go func() {
		displays, _ := cache.get(1, func() []cachedDisplayEntry {
			close(entered)
			<-release
			return []cachedDisplayEntry{{monitor: 1, display: driver.DisplayInfo{ID: "stale"}}}
		})
		done <- displays
	}()

	<-entered
	cache.invalidate()
	close(release)
	<-done

	refreshes := 0
	displays, id := cache.get(1, func() []cachedDisplayEntry {
		refreshes++
		return []cachedDisplayEntry{{monitor: 1, display: driver.DisplayInfo{ID: "fresh"}}}
	})
	if refreshes != 1 || id != "fresh" || len(displays) != 1 || displays[0].ID != "fresh" {
		t.Fatalf("after concurrent invalidation: refreshes=%d id=%q displays=%+v, want fresh snapshot", refreshes, id, displays)
	}
}

func TestShouldInvalidateDisplayCacheOnSettingChange(t *testing.T) {
	cases := []struct {
		name    string
		wParam  uintptr
		section string
		want    bool
	}{
		{"work area SPI_SETWORKAREA", spiSetWorkArea, "", true},
		{"work area overrides section", spiSetWorkArea, "ImmersiveColorSet", true},
		{"empty lParam broadcast", 0, "", true},
		{"display section", 0, "Display", true},
		{"theme element section", 0, "WindowsThemeElement", true},
		{"locale/timezone intl", 0, "intl", false},
		{"locale/timezone uppercase", 0, "INTL", false},
		{"environment vars", 0, "Environment", false},
		{"immersive color set", 0, "ImmersiveColorSet", false},
		{"group policy background refresh", 0, " Policy ", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldInvalidateDisplayCacheOnSettingChange(tc.wParam, tc.section); got != tc.want {
				t.Fatalf("shouldInvalidateDisplayCacheOnSettingChange(%#x, %q) = %v, want %v", tc.wParam, tc.section, got, tc.want)
			}
		})
	}
}

func TestIncrementalEnvironmentPatches(t *testing.T) {
	env := driver.Environment{
		Dark:        true,
		AccentColor: 0x112233ff,
		Locale:      "en-US",
		Lifecycle:   driver.LifecycleInactive,
		Lazy:        driver.EnvLazyCamera | driver.EnvLazyFrontmost | driver.EnvLazyGPU,
	}

	// Lifecycle patch updates only Lifecycle and detects no-ops.
	if patchLifecycleEnv(&env, driver.LifecycleInactive) {
		t.Fatal("unchanged lifecycle reported changed")
	}
	if !patchLifecycleEnv(&env, driver.LifecycleActive) || env.Lifecycle != driver.LifecycleActive {
		t.Fatalf("lifecycle patch failed: %v", env.Lifecycle)
	}
	if !env.Dark || env.AccentColor != 0x112233ff || env.Locale != "en-US" {
		t.Fatal("lifecycle patch clobbered unrelated environment fields")
	}

	// Frontmost patch clears EnvLazyFrontmost while preserving other lazy groups.
	front := driver.FrontmostAppInfo{PID: 42, ID: `C:\App\demo.exe`, Name: "Demo"}
	if !patchFrontmostEnv(&env, front) {
		t.Fatal("initial frontmost patch reported unchanged")
	}
	if env.FrontmostApp != front {
		t.Fatalf("FrontmostApp = %+v, want %+v", env.FrontmostApp, front)
	}
	if env.Lazy&driver.EnvLazyFrontmost != 0 {
		t.Fatalf("EnvLazyFrontmost still set in Lazy: %#x", env.Lazy)
	}
	if env.Lazy != (driver.EnvLazyCamera | driver.EnvLazyGPU) {
		t.Fatalf("unrelated Lazy bits changed: %#x", env.Lazy)
	}
	if patchFrontmostEnv(&env, front) {
		t.Fatal("duplicate frontmost patch reported changed")
	}

	// Power patch updates LowPowerMode and Battery incrementally.
	bat := driver.Battery{Level: 0.85, State: driver.BatteryCharging}
	if !patchPowerEnv(&env, driver.LowPowerOn, bat) {
		t.Fatal("power patch reported unchanged")
	}
	if patchPowerEnv(&env, driver.LowPowerOn, bat) {
		t.Fatal("duplicate power patch reported changed")
	}

	// Window state patch updates geometry/display/lifecycle and reports flags accurately.
	d1 := []driver.DisplayInfo{{ID: `\\.\DISPLAY1`, Main: true, Scale: 1, HDR: false}, {ID: `\\.\DISPLAY2`, Scale: 1, HDR: true}}
	snap := windowStateSnapshot{
		pixelRatio:  1.25,
		titleBar:    driver.Edges{Top: 32, Right: 138},
		maximized:   true,
		windowFrame: driver.WindowFrame{X: 10, Y: 20, Width: 800, Height: 600, Move: true},
		lifecycle:   driver.LifecycleActive,
		displays:    d1,
		displayID:   `\\.\DISPLAY2`,
		wideColor:   true,
	}
	changed, lcChanged, dispChanged, frameChanged := patchWindowStateEnv(&env, snap)
	if !changed || lcChanged || !dispChanged || !frameChanged {
		t.Fatalf("first state patch flags = (%v, %v, %v, %v), want (true, false, true, true)", changed, lcChanged, dispChanged, frameChanged)
	}
	if !env.WideColor || env.DisplayID != `\\.\DISPLAY2` || env.FrontmostApp != front {
		t.Fatalf("state patch result = (wide=%v id=%q front=%+v)", env.WideColor, env.DisplayID, env.FrontmostApp)
	}
	if changed, _, _, _ := patchWindowStateEnv(&env, snap); changed {
		t.Fatal("identical window state snapshot reported changed")
	}

	// shouldUpdateAppSurface only fires when both updateHost and lifecycleChanged hold.
	if shouldUpdateAppSurface(false, true) || shouldUpdateAppSurface(true, false) || !shouldUpdateAppSurface(true, true) {
		t.Fatal("shouldUpdateAppSurface did not match updateHost && lifecycleChanged")
	}
}
