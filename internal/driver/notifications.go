package driver

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// NextNotificationRepeat returns the first wall time strictly after now matching at's clock reading (in at's location), and at's weekday for NotificationWeekly, evaluated in now's location. It returns the zero time for NotificationOnce or an unknown repeat.
func NextNotificationRepeat(at time.Time, r NotificationRepeat, now time.Time) time.Time {
	h, m, s := at.Clock()
	return NextClockRepeat(h, m, s, at.Weekday(), r, now)
}

// NextClockRepeat returns the first wall time strictly after now matching hour:minute:second (and weekday for NotificationWeekly) in now's location. Constructing the date from calendar offsets avoids wall-clock drift across daylight saving transitions.
func NextClockRepeat(hour, minute, second int, weekday time.Weekday, r NotificationRepeat, now time.Time) time.Time {
	if r != NotificationDaily && r != NotificationWeekly {
		return time.Time{}
	}
	loc := now.Location()
	y, m, d := now.Date()
	offset := 0
	step := 1
	if r == NotificationWeekly {
		step = 7
		offset = (int(weekday) - int(now.Weekday()) + 7) % 7
	}
	next := time.Date(y, m, d+offset, hour, minute, second, 0, loc)
	for !next.After(now) {
		offset += step
		next = time.Date(y, m, d+offset, hour, minute, second, 0, loc)
	}
	return next
}

// NotificationTimer is a cancellable timer used by NotificationScheduler.
type NotificationTimer interface {
	Stop() bool
}

const defaultNotificationMaxStep = time.Minute

// NotificationToken tracks whether a scheduled notification or in-flight delivery has been canceled, replaced, cleared or closed. It remains checkable by asynchronous callbacks after the scheduler drops the ID, without keeping per-ID cancellation history.
type NotificationToken struct {
	sched    *NotificationScheduler
	id       string
	seq      uint64
	canceled atomic.Bool
	refs     int // guarded by sched.mu; positive only while tracked in sched.inFlight
}

// Canceled reports whether this scheduled notification or delivery has since been canceled, replaced, cleared or closed.
func (t *NotificationToken) Canceled() bool {
	if t == nil {
		return true
	}
	if t.canceled.Load() {
		return true
	}
	if t.sched != nil {
		if t.sched.closed.Load() || t.sched.clearSeq.Load() > t.seq {
			return true
		}
	}
	return false
}

// Retain keeps an in-flight one-shot delivery tracked for per-ID cancellation after Fire returns, for backends that hand delivery off to another goroutine or queue. The caller must invoke the returned function once the delivery finishes or is skipped; calling it more than once is a no-op.
func (t *NotificationToken) Retain() func() {
	if t == nil || t.sched == nil {
		return func() {}
	}
	s := t.sched
	s.mu.Lock()
	if s.inFlight[t.id] != t {
		s.mu.Unlock()
		return func() {}
	}
	t.refs++
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.releaseInFlight(t)
		})
	}
}

type scheduledNotification struct {
	n       Notification
	hour    int
	minute  int
	second  int
	weekday time.Weekday
	token   *NotificationToken
	timer   NotificationTimer
}

// NotificationScheduler keeps scheduled notifications in memory while the app runs, invoking Fire as each wall time arrives and re-arming daily and weekly repeats. It is safe for concurrent use.
type NotificationScheduler struct {
	mu       sync.Mutex
	entries  map[string]*scheduledNotification
	inFlight map[string]*NotificationToken
	seq      uint64
	clearSeq atomic.Uint64
	closed   atomic.Bool

	// Fire runs outside the scheduler's lock when a scheduled notification comes due. nextAt is the next scheduled time for repeating notifications and zero for NotificationOnce. Handlers check token.Canceled() before delivering; async handlers call token.Retain() before returning and invoke the returned release function once delivery finishes.
	Fire func(n Notification, nextAt time.Time, token *NotificationToken)

	// Now returns the current wall time; defaults to time.Now.
	Now func() time.Time

	// AfterFunc schedules fn to run after d; defaults to time.AfterFunc.
	AfterFunc func(d time.Duration, fn func()) NotificationTimer

	// MaxStep caps each timer wait so suspend/resume, wall-clock jumps and JavaScript's 32-bit setTimeout limit are handled without drift. Zero uses one minute; a negative duration disables chunking.
	MaxStep time.Duration
}

// Schedule schedules n for its At (and repeats for Daily/Weekly), replacing any pending notification with the same ID. It returns the entry's cancellation token and whether it was scheduled.
func (s *NotificationScheduler) Schedule(n Notification) (*NotificationToken, bool) {
	if n.ID == "" || n.At.IsZero() {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed.Load() {
		return nil, false
	}
	if s.entries == nil {
		s.entries = map[string]*scheduledNotification{}
	}
	if old := s.entries[n.ID]; old != nil {
		if old.timer != nil {
			old.timer.Stop()
		}
		old.token.canceled.Store(true)
	}
	if inflight := s.inFlight[n.ID]; inflight != nil {
		inflight.canceled.Store(true)
		delete(s.inFlight, n.ID)
	}
	s.seq++
	tok := &NotificationToken{
		sched: s,
		id:    n.ID,
		seq:   s.seq,
	}
	h, m, sec := n.At.Clock()
	e := &scheduledNotification{
		n:       n,
		hour:    h,
		minute:  m,
		second:  sec,
		weekday: n.At.Weekday(),
		token:   tok,
	}
	s.entries[n.ID] = e
	s.armLocked(e, s.now())
	return tok, true
}

// Cancel cancels the pending notification called id, or every pending notification when id is empty. It reports whether any pending notification was removed.
func (s *NotificationScheduler) Cancel(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		removed := len(s.entries) > 0
		for _, e := range s.entries {
			if e.timer != nil {
				e.timer.Stop()
			}
			e.token.canceled.Store(true)
		}
		s.entries = nil
		for _, tok := range s.inFlight {
			tok.canceled.Store(true)
		}
		s.inFlight = nil
		s.seq++
		s.clearSeq.Store(s.seq)
		return removed
	}
	if inflight := s.inFlight[id]; inflight != nil {
		inflight.canceled.Store(true)
		delete(s.inFlight, id)
	}
	e, ok := s.entries[id]
	if !ok {
		return false
	}
	if e.timer != nil {
		e.timer.Stop()
	}
	e.token.canceled.Store(true)
	delete(s.entries, id)
	return true
}

// Pending returns a snapshot of the currently pending notifications, sorted by scheduled time then ID.
func (s *NotificationScheduler) Pending() []Notification {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Notification, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, e.n)
	}
	slices.SortFunc(out, func(a, b Notification) int {
		if c := a.At.Compare(b.At); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// Close stops every pending timer and prevents future scheduling or delivery.
func (s *NotificationScheduler) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed.Load() {
		return
	}
	s.closed.Store(true)
	s.seq++
	s.clearSeq.Store(s.seq)
	for _, e := range s.entries {
		if e.timer != nil {
			e.timer.Stop()
		}
		e.token.canceled.Store(true)
	}
	s.entries = nil
	for _, tok := range s.inFlight {
		tok.canceled.Store(true)
	}
	s.inFlight = nil
}

func (s *NotificationScheduler) releaseInFlight(t *NotificationToken) {
	s.mu.Lock()
	if s.inFlight[t.id] == t {
		t.refs--
		if t.refs <= 0 {
			delete(s.inFlight, t.id)
		}
	}
	s.mu.Unlock()
}

func (s *NotificationScheduler) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *NotificationScheduler) maxStep() time.Duration {
	if s.MaxStep < 0 {
		return 0
	}
	if s.MaxStep == 0 {
		return defaultNotificationMaxStep
	}
	return s.MaxStep
}

func (s *NotificationScheduler) afterFunc(d time.Duration, fn func()) NotificationTimer {
	if s.AfterFunc != nil {
		return s.AfterFunc(d, fn)
	}
	return time.AfterFunc(d, fn)
}

func (s *NotificationScheduler) armLocked(e *scheduledNotification, now time.Time) {
	delay := max(e.n.At.Sub(now), 0)
	if step := s.maxStep(); step > 0 && delay > step {
		delay = step
	}
	id, tok := e.n.ID, e.token
	e.timer = s.afterFunc(delay, func() { s.onTick(id, tok) })
}

func (s *NotificationScheduler) onTick(id string, tok *NotificationToken) {
	s.mu.Lock()
	if s.closed.Load() {
		s.mu.Unlock()
		return
	}
	e := s.entries[id]
	if e == nil || e.token != tok {
		s.mu.Unlock()
		return
	}
	now := s.now()
	if now.Before(e.n.At) {
		s.armLocked(e, now)
		s.mu.Unlock()
		return
	}
	fired := e.n
	fire := s.Fire
	var nextAt time.Time
	var trackInFlight bool
	if e.n.Repeat == NotificationDaily || e.n.Repeat == NotificationWeekly {
		nextAt = NextClockRepeat(e.hour, e.minute, e.second, e.weekday, e.n.Repeat, now)
		e.n.At = nextAt
		s.armLocked(e, now)
	} else {
		delete(s.entries, id)
		if fire != nil {
			if s.inFlight == nil {
				s.inFlight = map[string]*NotificationToken{}
			}
			tok.refs = 1
			s.inFlight[id] = tok
			trackInFlight = true
		}
	}
	s.mu.Unlock()
	if fire != nil {
		if trackInFlight {
			defer s.releaseInFlight(tok)
		}
		fire(fired, nextAt, tok)
	}
}
