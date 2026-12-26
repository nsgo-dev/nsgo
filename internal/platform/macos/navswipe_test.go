//go:build darwin && !ios

package macos

import "testing"

func TestNavSwipeProgress(t *testing.T) {
	if got := navSwipeProgress(60, 0); got != 0.5 {
		t.Fatalf("back half progress = %v, want 0.5", got)
	}
	if got := navSwipeProgress(180, 0); got != 1.0 {
		t.Fatalf("back clamped progress = %v, want 1.0", got)
	}
	if got := navSwipeProgress(-20, 0); got != 0 {
		t.Fatalf("back negative pullback = %v, want 0", got)
	}
	if got := navSwipeProgress(-120, 1); got != 1.0 {
		t.Fatalf("forward full progress = %v, want 1.0", got)
	}
	if got := navSwipeProgress(10, 1); got != 0 {
		t.Fatalf("forward opposite pullback = %v, want 0", got)
	}
}
