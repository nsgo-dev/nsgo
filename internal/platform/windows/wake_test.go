package windows

import (
	"testing"
	"time"
)

func TestWindowsPowerBroadcastSystemWake(t *testing.T) {
	base := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	var state windowsWakeState
	var wakes int

	// Non-sleep/wake broadcasts are not handled as wakes.
	if handled, wake := state.handlePowerBroadcast(pbtApmPowerStatusChange, base); handled || wake {
		t.Fatalf("power status change: handled=%v wake=%v, want false/false", handled, wake)
	}
	if handled, wake := state.handlePowerBroadcast(pbtPowerSettingChange, base); handled || wake {
		t.Fatalf("power setting change: handled=%v wake=%v, want false/false", handled, wake)
	}

	// Cycle 1: suspend -> resume automatic (wake #1) -> resume suspend (deduplicated) -> duplicate broadcast (deduplicated).
	if handled, wake := state.handlePowerBroadcast(pbtApmSuspend, base); !handled || wake {
		t.Fatalf("suspend: handled=%v wake=%v, want true/false", handled, wake)
	}
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeAutomatic, base.Add(time.Second)); !handled || !wake {
		t.Fatalf("resume automatic 1: handled=%v wake=%v, want true/true", handled, wake)
	} else {
		wakes++
	}
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeSuspend, base.Add(time.Second+10*time.Millisecond)); !handled || wake {
		t.Fatalf("resume suspend 1: handled=%v wake=%v, want true/false", handled, wake)
	}
	// Dual delivery (e.g. RegisterSuspendResumeNotification + root subclass) deduplicates cleanly.
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeAutomatic, base.Add(time.Second+20*time.Millisecond)); !handled || wake {
		t.Fatalf("duplicate resume automatic 1: handled=%v wake=%v, want true/false", handled, wake)
	}
	// Late user-activity PBT_APMRESUMESUSPEND after unattended resume without another sleep does not increment.
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeSuspend, base.Add(5*time.Minute)); !handled || wake {
		t.Fatalf("late resume suspend: handled=%v wake=%v, want true/false", handled, wake)
	}
	if wakes != 1 {
		t.Fatalf("wakes after cycle 1 = %d, want 1", wakes)
	}

	// Cycle 2: second suspend + resume automatic advances to 2; paired resume suspend deduplicates.
	if handled, wake := state.handlePowerBroadcast(pbtApmSuspend, base.Add(6*time.Minute)); !handled || wake {
		t.Fatalf("suspend 2: handled=%v wake=%v, want true/false", handled, wake)
	}
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeAutomatic, base.Add(6*time.Minute+50*time.Millisecond)); !handled || !wake {
		t.Fatalf("resume automatic 2: handled=%v wake=%v, want true/true", handled, wake)
	} else {
		wakes++
	}
	if handled, wake := state.handlePowerBroadcast(pbtApmResumeSuspend, base.Add(6*time.Minute+60*time.Millisecond)); !handled || wake {
		t.Fatalf("resume suspend 2: handled=%v wake=%v, want true/false", handled, wake)
	}
	if wakes != 2 {
		t.Fatalf("wakes after cycle 2 = %d, want 2", wakes)
	}
}
