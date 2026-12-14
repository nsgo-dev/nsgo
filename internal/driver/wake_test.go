package driver

import (
	"testing"
	"time"
)

func TestSystemWakeTrackerCyclesAndDeduplication(t *testing.T) {
	base := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)

	t.Run("two sleep/wake cycles advance twice even when rapid", func(t *testing.T) {
		var tr SystemWakeTracker
		tr.Sleep()
		if !tr.Wake(base) {
			t.Fatal("first wake after sleep should emit")
		}
		// Duplicate notification for the same resume is ignored.
		if tr.Wake(base.Add(50 * time.Millisecond)) {
			t.Fatal("duplicate wake within burst window should be deduplicated")
		}
		// Second sleep/wake cycle emits even within the burst window.
		tr.Sleep()
		if !tr.Wake(base.Add(100 * time.Millisecond)) {
			t.Fatal("second wake after second sleep should emit")
		}
	})

	t.Run("windows primary and secondary resume notifications deduplicate", func(t *testing.T) {
		var tr SystemWakeTracker
		tr.Sleep()
		if !tr.Wake(base) {
			t.Fatal("PBT_APMRESUMEAUTOMATIC should emit")
		}
		if tr.WakeSecondary(base.Add(5 * time.Millisecond)) {
			t.Fatal("immediate PBT_APMRESUMESUSPEND should be deduplicated")
		}
		// User activity minutes after an unattended wake must not add a second wake.
		if tr.WakeSecondary(base.Add(10 * time.Minute)) {
			t.Fatal("late PBT_APMRESUMESUSPEND without another sleep should be ignored")
		}
		// Next sleep rearms both.
		tr.Sleep()
		if !tr.Wake(base.Add(15 * time.Minute)) {
			t.Fatal("next sleep/wake should emit")
		}
		if tr.WakeSecondary(base.Add(15*time.Minute + 5*time.Millisecond)) {
			t.Fatal("second cycle PBT_APMRESUMESUSPEND should be deduplicated")
		}
	})

	t.Run("secondary alone still reports a wake and deduplicates duplicates", func(t *testing.T) {
		var tr SystemWakeTracker
		if !tr.WakeSecondary(base) {
			t.Fatal("standalone PBT_APMRESUMESUSPEND should emit")
		}
		if tr.WakeSecondary(base.Add(10 * time.Millisecond)) {
			t.Fatal("duplicate PBT_APMRESUMESUSPEND should be deduplicated")
		}
		// Primary arriving right after secondary in reversed order is deduplicated too.
		if tr.Wake(base.Add(20 * time.Millisecond)) {
			t.Fatal("reversed PBT_APMRESUMEAUTOMATIC within burst window should be deduplicated")
		}
		// After primary was seen, later secondary without sleep is ignored.
		if tr.WakeSecondary(base.Add(5 * time.Minute)) {
			t.Fatal("secondary after primary without sleep should be ignored")
		}
	})

	t.Run("wakes without preceding sleep emit after dedupe window", func(t *testing.T) {
		var tr SystemWakeTracker
		if !tr.Wake(base) {
			t.Fatal("initial wake without sleep should emit")
		}
		if tr.Wake(base.Add(DefaultWakeDedupeWindow - time.Millisecond)) {
			t.Fatal("wake inside dedupe window should be deduplicated")
		}
		if !tr.Wake(base.Add(DefaultWakeDedupeWindow)) {
			t.Fatal("wake at dedupe window boundary should emit")
		}
	})
}
