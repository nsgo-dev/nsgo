package driver

import "time"

// DefaultWakeDedupeWindow is how long duplicate OS wake notifications without
// an intervening sleep notification are collapsed into a single wake event.
const DefaultWakeDedupeWindow = 2 * time.Second

// SystemWakeTracker deduplicates OS sleep/wake notifications into one wake per
// sleep/wake cycle. Backends call Sleep when the OS announces sleep, Wake for
// primary resume notifications (macOS NSWorkspaceDidWakeNotification, Windows
// PBT_APMRESUMEAUTOMATIC, Linux PrepareForSleep(false)), and WakeSecondary for
// redundant secondary resume notifications (Windows PBT_APMRESUMESUSPEND).
type SystemWakeTracker struct {
	// Window overrides DefaultWakeDedupeWindow when > 0.
	Window time.Duration

	sleeping   bool
	hasWake    bool
	sawPrimary bool
	lastWake   time.Time
}

func (t *SystemWakeTracker) window() time.Duration {
	if t.Window > 0 {
		return t.Window
	}
	return DefaultWakeDedupeWindow
}

// withinWindow reports whether now falls inside the duplicate-resume burst
// window after t.lastWake. Checking both monotonic and wall-clock deltas avoids
// suppressing a real wake when the OS paused the monotonic clock during sleep
// and no sleep notification preceded it.
func (t *SystemWakeTracker) withinWindow(now time.Time) bool {
	w := t.window()
	mono := now.Sub(t.lastWake)
	wall := now.Round(0).Sub(t.lastWake.Round(0))
	return mono < w && wall < w
}

// Sleep records that the system entered sleep, arming the next wake event.
func (t *SystemWakeTracker) Sleep() {
	t.sleeping = true
	t.sawPrimary = false
}

// Wake records a primary system wake notification at now and reports whether it
// represents a new wake cycle.
func (t *SystemWakeTracker) Wake(now time.Time) bool {
	if t.sleeping || !t.hasWake || !t.withinWindow(now) {
		t.sleeping = false
		t.hasWake = true
		t.sawPrimary = true
		t.lastWake = now
		return true
	}
	t.sawPrimary = true
	return false
}

// WakeSecondary records a secondary resume notification (such as Windows'
// PBT_APMRESUMESUSPEND) at now and reports whether it represents a new wake
// cycle. Once a primary wake has been recorded in the current awake period,
// secondary notifications are ignored until the next Sleep.
func (t *SystemWakeTracker) WakeSecondary(now time.Time) bool {
	if t.sawPrimary {
		return false
	}
	if t.sleeping || !t.hasWake || !t.withinWindow(now) {
		t.sleeping = false
		t.hasWake = true
		t.lastWake = now
		return true
	}
	return false
}
