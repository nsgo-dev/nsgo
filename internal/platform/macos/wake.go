//go:build darwin && !ios

package macos

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	macSystemWakeMu      sync.Mutex
	macSystemWakeTracker driver.SystemWakeTracker
	macSystemWakeNow     = time.Now
)

func systemWakeWillSleep() {
	macSystemWakeMu.Lock()
	macSystemWakeTracker.Sleep()
	macSystemWakeMu.Unlock()
}

func systemWakeDidWake() {
	macSystemWakeMu.Lock()
	emit := macSystemWakeTracker.Wake(macSystemWakeNow())
	macSystemWakeMu.Unlock()
	if !emit {
		return
	}
	dispatchSystemWake()
}

func dispatchSystemWake() {
	for s := range surfaces {
		if s.id == 0 && s.engine != nil && !s.closed {
			s.engine.Dispatch(driver.Event{Kind: driver.EventSystemWake})
		}
	}
}
