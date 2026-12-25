package linux

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	logindBusName   = "org.freedesktop.login1"
	logindObjPath   = "/org/freedesktop/login1"
	logindInterface = "org.freedesktop.login1.Manager"
	logindSignal    = "PrepareForSleep"
)

// linuxWakeState tracks systemd-logind PrepareForSleep(bool) signals and
// deduplicates duplicate resume notifications for one wake cycle.
type linuxWakeState struct {
	mu      sync.Mutex
	tracker driver.SystemWakeTracker
}

// handlePrepareForSleep processes a logind g-signal callback. PrepareForSleep(true)
// arms the next wake; PrepareForSleep(false) advances the wake counter unless
// deduplicated. Other signals or malformed payloads are ignored.
func (s *linuxWakeState) handlePrepareForSleep(signalName string, hasArg, goingToSleep bool, now time.Time) bool {
	if signalName != logindSignal || !hasArg {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if goingToSleep {
		s.tracker.Sleep()
		return false
	}
	return s.tracker.Wake(now)
}
