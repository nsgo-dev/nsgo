package windows

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	wmPowerBroadcast        = 0x0218
	pbtApmSuspend           = 0x0004
	pbtApmResumeSuspend     = 0x0007
	pbtApmPowerStatusChange = 0x000A
	pbtApmResumeAutomatic   = 0x0012
	pbtPowerSettingChange   = 0x8013
)

// windowsWakeState tracks WM_POWERBROADCAST sleep and resume transitions for
// one Windows engine, deduplicating PBT_APMRESUMEAUTOMATIC against
// PBT_APMRESUMESUSPEND and against dual delivery from both
// RegisterSuspendResumeNotification and a subclassed embedded root window.
type windowsWakeState struct {
	tracker driver.SystemWakeTracker
}

// handlePowerBroadcast processes WM_POWERBROADCAST wParam kind at now. It
// reports whether kind was a sleep/resume broadcast and whether it should
// advance the app's system-wake counter.
func (s *windowsWakeState) handlePowerBroadcast(kind uintptr, now time.Time) (handled, wake bool) {
	switch kind {
	case pbtApmSuspend:
		s.tracker.Sleep()
		return true, false
	case pbtApmResumeAutomatic:
		return true, s.tracker.Wake(now)
	case pbtApmResumeSuspend:
		return true, s.tracker.WakeSecondary(now)
	default:
		return false, false
	}
}
