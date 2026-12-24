//go:build ios && nsgotest

package ios

import "testing"

func TestNativeBackgroundTimeHolds(t *testing.T) {
	onMainSync(func() {
		s := &surface{}
		s.holdBackgroundTime(1, "one")
		first := s.backgroundTime[1]
		if first == nil {
			t.Error("UIKit refused a background task in the foreground")
			return
		}
		s.holdBackgroundTime(1, "one again")
		if s.backgroundTime[1] != first {
			t.Error("a second hold of the same ID took another task")
		}
		s.holdBackgroundTime(2, "two")
		s.releaseBackgroundTime(1)
		s.releaseBackgroundTime(1)
		if len(s.backgroundTime) != 1 || s.backgroundTime[2] == nil {
			t.Errorf("holds %v after releasing the first, want only the second", s.backgroundTime)
		}
		s.releaseAllBackgroundTime()
		if len(s.backgroundTime) != 0 {
			t.Errorf("holds %v outlive their surface", s.backgroundTime)
		}
		s.closed = true
		s.holdBackgroundTime(3, "three")
		if len(s.backgroundTime) != 0 {
			t.Error("a closed surface took a hold")
		}
	})
}
