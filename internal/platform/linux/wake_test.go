package linux

import (
	"testing"
	"time"
)

func TestLinuxSystemWakePrepareForSleep(t *testing.T) {
	base := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	var state linuxWakeState
	var wakes int

	// Unrelated logind signals or missing bool arguments are ignored.
	if state.handlePrepareForSleep("SessionNew", true, false, base) {
		t.Fatal("unrelated signal should not emit wake")
	}
	if state.handlePrepareForSleep(logindSignal, false, false, base) {
		t.Fatal("PrepareForSleep without bool argument should not emit wake")
	}

	// Cycle 1: PrepareForSleep(true) arms sleep; PrepareForSleep(false) wakes once.
	if state.handlePrepareForSleep(logindSignal, true, true, base) {
		t.Fatal("PrepareForSleep(true) should not emit wake")
	}
	if state.handlePrepareForSleep(logindSignal, true, false, base.Add(time.Second)) {
		wakes++
	}
	// Duplicate PrepareForSleep(false) for the same resume is deduplicated.
	if state.handlePrepareForSleep(logindSignal, true, false, base.Add(time.Second+50*time.Millisecond)) {
		wakes++
	}
	if wakes != 1 {
		t.Fatalf("wakes after cycle 1 + duplicate = %d, want 1", wakes)
	}

	// Cycle 2: second PrepareForSleep(true) followed by PrepareForSleep(false) advances to 2.
	if state.handlePrepareForSleep(logindSignal, true, true, base.Add(2*time.Second)) {
		t.Fatal("second PrepareForSleep(true) should not emit wake")
	}
	if state.handlePrepareForSleep(logindSignal, true, false, base.Add(2*time.Second+20*time.Millisecond)) {
		wakes++
	}
	if wakes != 2 {
		t.Fatalf("wakes after cycle 2 = %d, want 2", wakes)
	}
}
