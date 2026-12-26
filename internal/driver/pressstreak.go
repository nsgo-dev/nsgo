package driver

import "time"

// DefaultDoubleClickInterval is the time within which a press after another at the same place makes a double click where the platform tells none (Environment.DoubleClickInterval).
const DefaultDoubleClickInterval = 500 * time.Millisecond

const (
	// clickSlop is how far apart along each axis two clicks of the mouse make a double click.
	clickSlop = 4
	// tapSlop is how far apart along each axis two taps of a finger make a double tap, as UIKit's recognizer takes them.
	tapSlop = 45
)

// PressStreak follows the presses in a row at one place, a double click's, whatever they land on. An event's Count starts anew on another view, so the second click of the double click that opened a dialog is a first click of the dialog's backdrop; the streak tells that one from a press of its own.
type PressStreak struct {
	id   uint64 // of the streak, from 1
	at   Point
	last time.Time
	slop Points
}

// Press notes a press at at of a pointer of kind pointer: it goes on the streak of one near it at most interval ago, else starts another. Noting one press twice, as it goes down and as it comes up, is harmless.
func (s *PressStreak) Press(at Point, pointer PointerKind, now time.Time, interval time.Duration) {
	if !s.live(now, interval) || abs(at.X-s.at.X) > s.slop || abs(at.Y-s.at.Y) > s.slop {
		s.id++
		s.slop = clickSlop
	}
	if pointer == PointerTouch {
		s.slop = tapSlop
	}
	s.at, s.last = at, now
}

// Open returns the mark of something the app opens now, for Carried: the streak's while a press may still go on it, else 0. The interval counts anew from here, so a slow opening does not outlast it.
func (s *PressStreak) Open(now time.Time, interval time.Duration) uint64 {
	if !s.live(now, interval) {
		return 0
	}
	s.last = now
	return s.id
}

// Hold restarts the interval from now, as a press of the streak ends or what it opened shows.
func (s *PressStreak) Hold(now time.Time) { s.last = now }

// Carried reports whether the last press goes on the streak that was there as what Open marked mark opened.
func (s *PressStreak) Carried(mark uint64) bool { return mark != 0 && mark == s.id }

func (s *PressStreak) live(now time.Time, interval time.Duration) bool {
	if interval <= 0 {
		interval = DefaultDoubleClickInterval
	}
	return s.id != 0 && now.Sub(s.last) <= interval
}
