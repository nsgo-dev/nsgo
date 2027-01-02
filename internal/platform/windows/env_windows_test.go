//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestEnvironmentLazyDefersFrontmostHooksAndCachesDisplays checks that
// environmentLazy defers FrontmostApp WinEvent hook installation until first
// read via EnvLazyFrontmost and reuses the cached display/HDR snapshot until
// explicitly invalidated.
func TestEnvironmentLazyDefersFrontmostHooksAndCachesDisplays(t *testing.T) {
	savedQuery := queryDisplaySnapshotFn
	savedProbed := winProbed.Load()
	unwatchFrontmost()
	invalidateDisplayCache()
	t.Cleanup(func() {
		queryDisplaySnapshotFn = savedQuery
		unwatchFrontmost()
		invalidateDisplayCache()
		winProbed.Store(savedProbed)
	})

	winProbed.And(^uint32(driver.EnvLazyFrontmost))

	queries := 0
	queryDisplaySnapshotFn = func() []cachedDisplayEntry {
		queries++
		return []cachedDisplayEntry{
			{
				monitor: 1,
				display: driver.DisplayInfo{ID: `\\.\DISPLAY1`, Main: true, Scale: 1},
			},
			{
				monitor: 2,
				display: driver.DisplayInfo{ID: `\\.\DISPLAY2`, Scale: 1.5, HDR: true, HDRSupported: true, HDRHeadroom: 2.5},
			},
		}
	}

	w := &window{scale: 1, kind: driver.SurfaceWindow}
	env1 := w.environmentLazy()
	if env1.Lazy&driver.EnvLazyFrontmost == 0 {
		t.Fatalf("environmentLazy Lazy = %#x, want EnvLazyFrontmost bit set", uint32(env1.Lazy))
	}
	if !env1.CanReadFrontmostApp {
		t.Fatal("CanReadFrontmostApp = false, want true")
	}
	if frontmostWatching {
		t.Fatal("environmentLazy installed global WinEvent hooks before FrontmostApp was read")
	}
	if queries != 1 {
		t.Fatalf("first environmentLazy display queries = %d, want 1", queries)
	}

	// Second lazy read hits the display cache without invoking DXGI/DisplayConfig again.
	env2 := w.environmentLazy()
	if queries != 1 {
		t.Fatalf("second environmentLazy display queries = %d, want 1 (cache hit)", queries)
	}
	if len(env2.Displays) != 2 || env2.Displays[1].ID != `\\.\DISPLAY2` {
		t.Fatalf("cached Displays = %+v, want 2 monitors", env2.Displays)
	}

	// Invalidating the display cache (as on WM_DISPLAYCHANGE/WM_DPICHANGED/WM_SETTINGCHANGE)
	// triggers exactly one refresh.
	invalidateDisplayCache()
	_ = w.environmentLazy()
	if queries != 2 {
		t.Fatalf("post-invalidation display queries = %d, want 2", queries)
	}

	// Eager environment() (used by unit tests) refreshes displays directly.
	_ = w.environment()
	if queries != 3 {
		t.Fatalf("eager environment display queries = %d, want 3", queries)
	}

	// unwatchFrontmost resets EnvLazyFrontmost so subsequent sessions stay lazy.
	winProbed.Or(uint32(driver.EnvLazyFrontmost))
	unwatchFrontmost()
	if winProbed.Load()&uint32(driver.EnvLazyFrontmost) != 0 {
		t.Fatal("unwatchFrontmost left EnvLazyFrontmost marked probed")
	}
}
