package driver

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestNoNotification(t *testing.T) {
	permission := NoNotification(&MountItem{Kind: ItemNotificationPermission, Count: 7})
	if permission.Kind != EventNotification || permission.Count != 7 || permission.Index != NotificationsUnavailable || permission.Finished {
		t.Fatalf("permission = %+v", permission)
	}
	show := NoNotification(&MountItem{Kind: ItemShowNotification, Count: 8})
	if show.Kind != EventNotification || show.Count != 8 || show.Index != 0 || show.Finished {
		t.Fatalf("show = %+v", show)
	}
}

func TestNextNotificationRepeatAndDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("timezone America/New_York unavailable: %v", err)
	}

	// Daily across spring-forward (2026-03-08 skips 02:00-02:59): 09:00 stays 09:00 EDT (23 hours later).
	before := time.Date(2026, 3, 7, 9, 0, 0, 0, ny)
	got := NextNotificationRepeat(before, NotificationDaily, before)
	want := time.Date(2026, 3, 8, 9, 0, 0, 0, ny)
	if !got.Equal(want) || got.Hour() != 9 || got.Sub(before) != 23*time.Hour {
		t.Fatalf("spring-forward daily = %v (delta %v), want %v", got, got.Sub(before), want)
	}

	// Daily across fall-back (2026-11-01 repeats 01:00-01:59): 09:00 stays 09:00 EST (25 hours later).
	beforeFall := time.Date(2026, 10, 31, 9, 0, 0, 0, ny)
	gotFall := NextNotificationRepeat(beforeFall, NotificationDaily, beforeFall)
	wantFall := time.Date(2026, 11, 1, 9, 0, 0, 0, ny)
	if !gotFall.Equal(wantFall) || gotFall.Hour() != 9 || gotFall.Sub(beforeFall) != 25*time.Hour {
		t.Fatalf("fall-back daily = %v (delta %v), want %v", gotFall, gotFall.Sub(beforeFall), wantFall)
	}

	// Weekly lands on the matching weekday and moves ahead 7 days when now >= target.
	wed := time.Date(2026, 1, 7, 14, 30, 0, 0, time.UTC)
	mon := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	if got := NextNotificationRepeat(wed, NotificationWeekly, mon); !got.Equal(wed) {
		t.Fatalf("weekly before target = %v, want %v", got, wed)
	}
	nextWed := time.Date(2026, 1, 14, 14, 30, 0, 0, time.UTC)
	if got := NextNotificationRepeat(wed, NotificationWeekly, wed); !got.Equal(nextWed) {
		t.Fatalf("weekly at target = %v, want %v", got, nextWed)
	}
	if got := NextNotificationRepeat(wed, NotificationOnce, mon); !got.IsZero() {
		t.Fatalf("once repeat = %v, want zero", got)
	}
}

type fakeNotifTimer struct {
	at      time.Time
	fn      func()
	stopped bool
}

func (f *fakeNotifTimer) Stop() bool {
	if f.stopped {
		return false
	}
	f.stopped = true
	return true
}

type fakeNotifClock struct {
	now    time.Time
	timers []*fakeNotifTimer
}

func (c *fakeNotifClock) Now() time.Time { return c.now }

func (c *fakeNotifClock) AfterFunc(d time.Duration, fn func()) NotificationTimer {
	t := &fakeNotifTimer{at: c.now.Add(d), fn: fn}
	c.timers = append(c.timers, t)
	return t
}

func (c *fakeNotifClock) Advance(d time.Duration) {
	target := c.now.Add(d)
	for {
		var next *fakeNotifTimer
		nextIdx := -1
		for i, t := range c.timers {
			if t.stopped {
				continue
			}
			if !t.at.After(target) && (next == nil || t.at.Before(next.at)) {
				next = t
				nextIdx = i
			}
		}
		if next == nil {
			c.now = target
			return
		}
		c.now = next.at
		next.stopped = true
		c.timers = append(c.timers[:nextIdx], c.timers[nextIdx+1:]...)
		next.fn()
	}
}

func TestNotificationSchedulerOnceReplaceCancelAndChunking(t *testing.T) {
	clk := &fakeNotifClock{now: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)}
	type delivery struct {
		n      Notification
		nextAt time.Time
		tok    *NotificationToken
	}
	var fired []delivery
	sched := &NotificationScheduler{
		Now:       clk.Now,
		AfterFunc: clk.AfterFunc,
		MaxStep:   30 * time.Second,
		Fire: func(n Notification, nextAt time.Time, tok *NotificationToken) {
			fired = append(fired, delivery{n: n, nextAt: nextAt, tok: tok})
		},
	}

	tokA, ok := sched.Schedule(Notification{ID: "a", Title: "A", At: clk.now.Add(2 * time.Minute)})
	if !ok || tokA == nil {
		t.Fatal("failed to schedule a")
	}
	tokB, ok := sched.Schedule(Notification{ID: "b", Title: "B", At: clk.now.Add(time.Minute)})
	if !ok {
		t.Fatal("failed to schedule b")
	}
	// Replacing "a" moves it earlier and invalidates tokA.
	tokA2, ok := sched.Schedule(Notification{ID: "a", Title: "A2", At: clk.now.Add(90 * time.Second)})
	if !ok || !tokA.Canceled() || tokA2.Canceled() {
		t.Fatalf("replace cancel tracking wrong: old=%v new=%v", tokA.Canceled(), tokA2.Canceled())
	}
	// Cancel "b" before it fires.
	if !sched.Cancel("b") || !tokB.Canceled() {
		t.Fatal("cancel b failed")
	}

	clk.Advance(89 * time.Second)
	if len(fired) != 0 {
		t.Fatalf("fired early: %+v", fired)
	}
	clk.Advance(time.Second)
	if len(fired) != 1 || fired[0].n.ID != "a" || fired[0].n.Title != "A2" || !fired[0].nextAt.IsZero() || fired[0].tok != tokA2 {
		t.Fatalf("fired = %+v", fired)
	}
	if len(sched.Pending()) != 0 {
		t.Fatalf("pending after once = %+v", sched.Pending())
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("retained after sync one-shot: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
	// A one-shot that fired without being canceled still reports Canceled == false.
	if tokA2.Canceled() {
		t.Fatal("fired one-shot unexpectedly reported canceled")
	}
	// Closing marks even previously fired tokens canceled and stops new schedules.
	sched.Close()
	if !tokA2.Canceled() {
		t.Fatal("closed scheduler should report canceled")
	}
	if _, ok := sched.Schedule(Notification{ID: "c", Title: "C", At: clk.now.Add(time.Minute)}); ok {
		t.Fatal("closed scheduler accepted schedule")
	}
}

func TestNotificationSchedulerDailyAndWeeklyRepeats(t *testing.T) {
	clk := &fakeNotifClock{now: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)} // Thursday
	var fired []Notification
	sched := &NotificationScheduler{
		Now:       clk.Now,
		AfterFunc: clk.AfterFunc,
		MaxStep:   -1,
		Fire: func(n Notification, _ time.Time, _ *NotificationToken) {
			fired = append(fired, n)
		},
	}

	sched.Schedule(Notification{
		ID:     "daily",
		Title:  "Daily",
		At:     time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
		Repeat: NotificationDaily,
	})
	sched.Schedule(Notification{
		ID:     "weekly",
		Title:  "Weekly",
		At:     time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
		Repeat: NotificationWeekly,
	})

	clk.Advance(2 * time.Hour) // 10:00 Thu
	if len(fired) != 2 || fired[0].ID != "daily" || fired[1].ID != "weekly" {
		t.Fatalf("first day fired = %+v", fired)
	}

	// Next day: only daily fires.
	clk.Advance(24 * time.Hour) // 10:00 Fri
	if len(fired) != 3 || fired[2].ID != "daily" {
		t.Fatalf("second day fired = %+v", fired)
	}

	// Cancel all: nothing fires over the next week.
	if !sched.Cancel("") {
		t.Fatal("Cancel(\"\") reported nothing removed")
	}
	clk.Advance(7 * 24 * time.Hour)
	if len(fired) != 3 {
		t.Fatalf("fired after cancel all = %+v", fired)
	}
}

func TestNotificationSchedulerCancelNeverScheduledDoesNotGrowHistory(t *testing.T) {
	var s NotificationScheduler
	defer s.Close()
	for i := range 10000 {
		if s.Cancel(strconv.Itoa(i)) {
			t.Fatalf("unexpected cancel of never-scheduled id %d", i)
		}
	}
	if len(s.Pending()) != 0 || len(s.entries) != 0 || len(s.inFlight) != 0 {
		t.Fatalf("pending=%d entries=%d inFlight=%d", len(s.Pending()), len(s.entries), len(s.inFlight))
	}
}

func TestNotificationSchedulerOneShotReclaimedAfterSyncAndAsyncDelivery(t *testing.T) {
	clk := &fakeNotifClock{now: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)}
	var queued []func()
	var delivered int
	async := false
	sched := &NotificationScheduler{
		Now:       clk.Now,
		AfterFunc: clk.AfterFunc,
		MaxStep:   -1,
		Fire: func(n Notification, _ time.Time, tok *NotificationToken) {
			if async {
				done := tok.Retain()
				queued = append(queued, func() {
					defer done()
					if !tok.Canceled() {
						delivered++
					}
					// Calling done more than once is a no-op.
					done()
				})
				return
			}
			if !tok.Canceled() {
				delivered++
			}
		},
	}
	defer sched.Close()

	// Synchronous one-shots leave nothing retained after firing.
	for i := range 1000 {
		if _, ok := sched.Schedule(Notification{
			ID: "sync-" + strconv.Itoa(i),
			At: clk.now.Add(time.Second),
		}); !ok {
			t.Fatalf("schedule sync-%d failed", i)
		}
	}
	clk.Advance(time.Second)
	if delivered != 1000 {
		t.Fatalf("sync delivered = %d, want 1000", delivered)
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("retained after sync: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}

	// Async retained one-shots remain tracked only until callbacks finish.
	async = true
	for i := range 500 {
		if _, ok := sched.Schedule(Notification{
			ID: "async-" + strconv.Itoa(i),
			At: clk.now.Add(time.Second),
		}); !ok {
			t.Fatalf("schedule async-%d failed", i)
		}
	}
	clk.Advance(time.Second)
	if len(sched.entries) != 0 || len(sched.inFlight) != 500 {
		t.Fatalf("while queued: entries=%d inFlight=%d, want 0 and 500", len(sched.entries), len(sched.inFlight))
	}
	for _, fn := range queued {
		fn()
	}
	if delivered != 1500 {
		t.Fatalf("total delivered = %d, want 1500", delivered)
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("retained after async drain: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
}

func TestNotificationSchedulerInFlightCancelReplaceClearAndClose(t *testing.T) {
	clk := &fakeNotifClock{now: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)}
	type queuedItem struct {
		id   string
		tok  *NotificationToken
		done func()
	}
	var queued []queuedItem
	sched := &NotificationScheduler{
		Now:       clk.Now,
		AfterFunc: clk.AfterFunc,
		MaxStep:   -1,
		Fire: func(n Notification, _ time.Time, tok *NotificationToken) {
			queued = append(queued, queuedItem{id: n.ID, tok: tok, done: tok.Retain()})
		},
	}

	// 1. Cancel by ID while one-shot is in-flight drops scheduler tracking immediately
	// while keeping the token canceled for the queued callback.
	sched.Schedule(Notification{ID: "cancel-me", At: clk.now.Add(time.Second)})
	clk.Advance(time.Second)
	if len(queued) != 1 || len(sched.inFlight) != 1 {
		t.Fatalf("queued=%d inFlight=%d, want 1 and 1", len(queued), len(sched.inFlight))
	}
	if sched.Cancel("cancel-me") {
		t.Fatal("Cancel of already-fired one-shot reported pending removed")
	}
	if len(sched.inFlight) != 0 {
		t.Fatalf("inFlight after cancel = %d, want 0", len(sched.inFlight))
	}
	if !queued[0].tok.Canceled() {
		t.Fatal("in-flight token not marked canceled")
	}

	// Re-scheduling the same ID and letting it fire must not be affected when the old callback finishes.
	sched.Schedule(Notification{ID: "cancel-me", At: clk.now.Add(time.Second)})
	clk.Advance(time.Second)
	if len(queued) != 2 || len(sched.inFlight) != 1 {
		t.Fatalf("after reschedule queued=%d inFlight=%d, want 2 and 1", len(queued), len(sched.inFlight))
	}
	queued[0].done() // old callback finishes
	if queued[1].tok.Canceled() || len(sched.inFlight) != 1 {
		t.Fatalf("old done() disturbed replacement: canceled=%v inFlight=%d", queued[1].tok.Canceled(), len(sched.inFlight))
	}

	// 2. Replacing an in-flight one-shot via Schedule cancels the old in-flight token.
	sched.Schedule(Notification{ID: "cancel-me", At: clk.now.Add(time.Minute)})
	if !queued[1].tok.Canceled() || len(sched.inFlight) != 0 {
		t.Fatalf("replace did not cancel in-flight: canceled=%v inFlight=%d", queued[1].tok.Canceled(), len(sched.inFlight))
	}
	queued[1].done()

	// 3. Repeating notification canceled while queued suppresses queued delivery.
	sched.Schedule(Notification{ID: "daily", At: clk.now.Add(time.Second), Repeat: NotificationDaily})
	clk.Advance(time.Second)
	if len(queued) != 3 {
		t.Fatalf("queued = %d, want 3", len(queued))
	}
	if !sched.Cancel("daily") {
		t.Fatal("Cancel(daily) failed")
	}
	if !queued[2].tok.Canceled() {
		t.Fatal("canceled repeating token not marked canceled")
	}
	queued[2].done()

	// 4. Cancel("") cancels both pending and in-flight tokens and clears state,
	// while still allowing subsequent schedules.
	sched.Schedule(Notification{ID: "inflight-clear", At: clk.now.Add(time.Second)})
	clk.Advance(time.Second)
	pendingTok, _ := sched.Schedule(Notification{ID: "pending-clear", At: clk.now.Add(time.Hour)})
	if len(sched.entries) == 0 || len(sched.inFlight) == 0 {
		t.Fatalf("expected pending and inFlight before clear: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
	if !sched.Cancel("") {
		t.Fatal("Cancel(\"\") returned false with pending entries")
	}
	if !pendingTok.Canceled() || !queued[3].tok.Canceled() {
		t.Fatalf("Cancel(\"\") missed token: pending=%v inflight=%v", pendingTok.Canceled(), queued[3].tok.Canceled())
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("state left after Cancel(\"\"): entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
	queued[3].done()

	// 5. Close() cancels pending and in-flight tokens and clears state.
	sched.Schedule(Notification{ID: "inflight-close", At: clk.now.Add(time.Second)})
	clk.Advance(time.Second)
	closePendingTok, ok := sched.Schedule(Notification{ID: "pending-close", At: clk.now.Add(time.Hour)})
	if !ok || closePendingTok.Canceled() {
		t.Fatal("schedule after Cancel(\"\") failed")
	}
	sched.Close()
	if !closePendingTok.Canceled() || !queued[4].tok.Canceled() {
		t.Fatalf("Close() missed token: pending=%v inflight=%v", closePendingTok.Canceled(), queued[4].tok.Canceled())
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("state left after Close(): entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
	queued[4].done()
}

func TestNotificationSchedulerCancelDuringSyncFire(t *testing.T) {
	clk := &fakeNotifClock{now: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)}
	var sched *NotificationScheduler
	var canceledBefore, canceledAfter bool
	sched = &NotificationScheduler{
		Now:       clk.Now,
		AfterFunc: clk.AfterFunc,
		MaxStep:   -1,
		Fire: func(n Notification, _ time.Time, tok *NotificationToken) {
			canceledBefore = tok.Canceled()
			sched.Cancel(n.ID)
			canceledAfter = tok.Canceled()
		},
	}
	defer sched.Close()

	sched.Schedule(Notification{ID: "during", At: clk.now.Add(time.Second)})
	clk.Advance(time.Second)
	if canceledBefore || !canceledAfter {
		t.Fatalf("cancel during Fire: before=%v after=%v, want false then true", canceledBefore, canceledAfter)
	}
	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("state left after Fire: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
}

func TestNotificationSchedulerConcurrentRace(t *testing.T) {
	var delivered sync.WaitGroup
	sched := &NotificationScheduler{
		MaxStep: -1,
		Fire: func(n Notification, _ time.Time, tok *NotificationToken) {
			done := tok.Retain()
			delivered.Go(func() {
				defer done()
				_ = tok.Canceled()
			})
		},
	}
	defer sched.Close()

	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 200 {
				id := strconv.Itoa((g*17 + i) % 32)
				switch i % 4 {
				case 0:
					sched.Schedule(Notification{ID: id, At: time.Now().Add(time.Millisecond)})
				case 1:
					sched.Cancel(id)
				case 2:
					sched.Cancel("never-" + strconv.Itoa(g) + "-" + strconv.Itoa(i))
				case 3:
					if i%40 == 39 {
						sched.Cancel("")
					}
				}
			}
		})
	}
	wg.Wait()
	sched.Close()
	delivered.Wait()

	if len(sched.entries) != 0 || len(sched.inFlight) != 0 {
		t.Fatalf("state left after Close: entries=%d inFlight=%d", len(sched.entries), len(sched.inFlight))
	}
}
