//go:build darwin && !ios

package macos

import (
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestMacOSSystemWakeNotificationsAndDeduplication(t *testing.T) {
	// Save and reset the package wake tracker for deterministic timestamps.
	base := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	now := base
	macSystemWakeMu.Lock()
	prevTracker := macSystemWakeTracker
	prevNow := macSystemWakeNow
	macSystemWakeTracker = driver.SystemWakeTracker{}
	macSystemWakeNow = func() time.Time { return now }
	macSystemWakeMu.Unlock()
	t.Cleanup(func() {
		macSystemWakeMu.Lock()
		macSystemWakeTracker = prevTracker
		macSystemWakeNow = prevNow
		macSystemWakeMu.Unlock()
	})

	var mu sync.Mutex
	var wakes []int
	gotWake := make(chan int, 8)
	var embeddedView *View
	var hostWindow objc.ID

	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		hostWindow = objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 200, 140), uint(0), uint(2), false)
		hostWindow.Send(sel("setReleasedWhenClosed:"), false)

		embeddedView = NewView(func(cx *core.Scope) core.Node {
			cx.Effect(func() {
				n := cx.Env().SystemWakes()
				mu.Lock()
				wakes = append(wakes, n)
				mu.Unlock()
				gotWake <- n
			})
			return core.View{}
		}, Options{Width: 200, Height: 140})

		hostWindow.Send(sel("setContentView:"), objc.ID(embeddedView.Handle()))
	})
	t.Cleanup(func() {
		onMain(func() {
			if embeddedView != nil {
				embeddedView.Close()
			}
			if hostWindow != 0 {
				hostWindow.Send(sel("close"))
				hostWindow.Send(selRelease)
			}
		})
	})

	waitWake := func(want int) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case got := <-gotWake:
				if got == want {
					return
				}
			case <-deadline:
				mu.Lock()
				snapshot := append([]int(nil), wakes...)
				mu.Unlock()
				t.Fatalf("timed out waiting for wake %d; saw %v", want, snapshot)
			}
		}
	}

	// Initial read must be 0.
	waitWake(0)

	postWorkspace := func(name string) {
		onMain(func() {
			ws := objc.ID(apple.Class("NSWorkspace")).Send(sel("sharedWorkspace"))
			wsCenter := ws.Send(sel("notificationCenter"))
			wsCenter.Send(sel("postNotificationName:object:"), apple.Global(appKitPath, name), ws)
		})
	}

	// Display wake alone must not advance SystemWakes.
	postWorkspace("NSWorkspaceScreensDidWakeNotification")

	// Cycle 1: sleep + wake + duplicate wake within burst window -> advances once to 1.
	postWorkspace("NSWorkspaceWillSleepNotification")
	now = base.Add(time.Second)
	postWorkspace("NSWorkspaceDidWakeNotification")
	waitWake(1)

	now = base.Add(time.Second + 50*time.Millisecond)
	postWorkspace("NSWorkspaceDidWakeNotification")

	// Cycle 2: second sleep + wake -> advances to 2.
	postWorkspace("NSWorkspaceWillSleepNotification")
	now = base.Add(2 * time.Second)
	postWorkspace("NSWorkspaceDidWakeNotification")
	waitWake(2)

	mu.Lock()
	snapshot := append([]int(nil), wakes...)
	mu.Unlock()
	if len(snapshot) != 3 || snapshot[0] != 0 || snapshot[1] != 1 || snapshot[2] != 2 {
		t.Fatalf("observed wakes = %v, want [0 1 2]", snapshot)
	}

	// Closing the embedded view ensures subsequent wakes do not reach it.
	onMain(func() {
		embeddedView.Close()
		embeddedView = nil
	})
	postWorkspace("NSWorkspaceWillSleepNotification")
	now = base.Add(5 * time.Second)
	postWorkspace("NSWorkspaceDidWakeNotification")
	select {
	case extra := <-gotWake:
		t.Fatalf("closed embedded view received wake %d", extra)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestMacOSSystemWakeDispatchesOncePerStandaloneEngine(t *testing.T) {
	base := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	macSystemWakeMu.Lock()
	prevTracker := macSystemWakeTracker
	prevNow := macSystemWakeNow
	macSystemWakeTracker = driver.SystemWakeTracker{}
	macSystemWakeNow = func() time.Time { return base }
	macSystemWakeMu.Unlock()
	t.Cleanup(func() {
		macSystemWakeMu.Lock()
		macSystemWakeTracker = prevTracker
		macSystemWakeNow = prevNow
		macSystemWakeMu.Unlock()
	})

	var mu sync.Mutex
	var wakes []int
	gotWake := make(chan int, 4)
	var primary, secondary *surface
	var hostWindow objc.ID

	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		hostWindow = objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 200, 140), uint(0), uint(2), false)
		hostWindow.Send(sel("setReleasedWhenClosed:"), false)

		primary = newSurface(Options{Width: 200, Height: 140}, false)
		primary.window = hostWindow
		hostWindow.Send(sel("setContentView:"), primary.native)
		primary.start(func(cx *core.Scope) core.Node {
			cx.Effect(func() {
				n := cx.Env().SystemWakes()
				mu.Lock()
				wakes = append(wakes, n)
				mu.Unlock()
				gotWake <- n
			})
			return core.View{}
		}, Options{Width: 200, Height: 140})

		// Register a secondary surface sharing the same engine (as an opened window does).
		secondary = newSurface(Options{Width: 160, Height: 120}, false)
		secondary.id = 1
		secondary.engine = primary.engine
	})
	t.Cleanup(func() {
		onMain(func() {
			if secondary != nil {
				secondary.engine = nil
				secondary.close()
				delete(views, secondary.native)
				secondary.native.Send(selRelease)
			}
			if primary != nil {
				primary.close()
				delete(views, primary.native)
				primary.native.Send(selRelease)
			}
			if hostWindow != 0 {
				hostWindow.Send(sel("close"))
				hostWindow.Send(selRelease)
			}
		})
	})

	waitWake := func(want int) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case got := <-gotWake:
				if got == want {
					return
				}
			case <-deadline:
				t.Fatalf("timed out waiting for wake %d", want)
			}
		}
	}

	waitWake(0)
	onMain(func() {
		systemWakeWillSleep()
		systemWakeDidWake()
	})
	waitWake(1)

	select {
	case extra := <-gotWake:
		t.Fatalf("secondary surface caused duplicate wake %d", extra)
	case <-time.After(150 * time.Millisecond):
	}
}
