package driver

import (
	"math"
	"time"
)

// AudioClock anchors a Web Audio context's clock, its currentTime, to the Go clock, for the backends that schedule an AudioPlay's StartAt on it: the web's and mini games'. currentTime advances a render callback at a time, so starts scheduled in different turns keep their spacing only on an anchor, which moves when currentTime strays from it by more than a render callback, as when the context was suspended or its clock drifted.
//
// A context can report running before its clock starts, as Chrome renders only once a source plays, and a suspended or resumed one stands still until it renders again. An anchor taken on that stopped clock would move once the clock starts, the stop looking like drift, and shift a later start against an earlier one by the time the clock stood still. So a schedule on a stopped clock takes a pending anchor, which holds until the clock runs past it; the backend then moves the starts it scheduled on the pending anchor to their times on the running clock.
type AudioClock struct {
	goAt    time.Time
	at      float64
	pending bool
}

// Update anchors the clock at now, when the context's currentTime is current and running says whether its state is running, and reports whether a pending anchor gave way to the running clock: the starts scheduled while Pending then move to Time of their own times.
func (c *AudioClock) Update(now time.Time, current float64, running bool) (started bool) {
	switch {
	case c.pending:
		if running && current > c.at {
			c.goAt, c.at, c.pending = now, current, false
			return true
		}
	case !running || current <= 0:
		c.goAt, c.at, c.pending = now, current, true
	case c.goAt.IsZero() || math.Abs(c.at+now.Sub(c.goAt).Seconds()-current) > 0.05:
		c.goAt, c.at = now, current
	}
	return false
}

// Time is the context's time for t on the Go clock, as of the last Update.
func (c *AudioClock) Time(t time.Time) float64 { return c.at + t.Sub(c.goAt).Seconds() }

// Pending reports whether the anchor was taken on a stopped clock that has not run since.
func (c *AudioClock) Pending() bool { return c.pending }
