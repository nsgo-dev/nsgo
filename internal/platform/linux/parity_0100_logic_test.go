package linux

import "testing"

func init() {
	maximizedTestMode = true
}

func TestHyprlandMaximizedMeaninglessLogic(t *testing.T) {
	if !hyprlandMaximizedMeaningless(func(k string) (string, bool) {
		if k == "HYPRLAND_INSTANCE_SIGNATURE" {
			return "abc123_1700000000", true
		}
		return "", false
	}) {
		t.Error("expected HYPRLAND_INSTANCE_SIGNATURE to mark maximized meaningless")
	}
	if hyprlandMaximizedMeaningless(func(string) (string, bool) { return "", true }) {
		t.Error("empty HYPRLAND_INSTANCE_SIGNATURE should not mark maximized meaningless")
	}
	if hyprlandMaximizedMeaningless(func(string) (string, bool) { return "", false }) {
		t.Error("missing HYPRLAND_INSTANCE_SIGNATURE should not mark maximized meaningless")
	}
	if reportedMaximized(true, true) {
		t.Error("reportedMaximized(true, true) = true, want false")
	}
	if !reportedMaximized(true, false) {
		t.Error("reportedMaximized(true, false) = false, want true")
	}
	if reportedMaximized(false, false) {
		t.Error("reportedMaximized(false, false) = true, want false")
	}
}
