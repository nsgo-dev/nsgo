//go:build ios

package ios

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// holdBackgroundTime takes hold id as a UIKit background task of its own, which UIKit lists in its logs under reason.
func (s *surface) holdBackgroundTime(id uint32, reason string) {
	if s.closed || s.backgroundTime[id] != nil {
		return
	}
	if reason == "" {
		reason = "NSGo background time"
	}
	expired := func() {
		// The task ends by itself after its grace, so the core's release, which follows at once, leaves the app that time.
		delete(s.backgroundTime, id)
		s.engine.Dispatch(driver.Event{Kind: driver.EventBackgroundTimeExpired, Count: id})
	}
	task := apple.BeginBackgroundTask(reason, expired)
	if task == nil {
		expired()
		return
	}
	if s.backgroundTime == nil {
		s.backgroundTime = map[uint32]*apple.BackgroundTask{}
	}
	s.backgroundTime[id] = task
}

func (s *surface) releaseBackgroundTime(id uint32) {
	s.backgroundTime[id].End()
	delete(s.backgroundTime, id)
}

// releaseAllBackgroundTime ends the surface's holds as it closes: its tree's last releases never reach it.
func (s *surface) releaseAllBackgroundTime() {
	for id := range s.backgroundTime {
		s.releaseBackgroundTime(id)
	}
}
