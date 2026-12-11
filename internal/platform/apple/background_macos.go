//go:build darwin && !ios

package apple

import (
	"context"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// NSBackgroundActivityResult and NSQualityOfService values.
const (
	backgroundActivityFinished = 1
	backgroundActivityDeferred = 2
	qualityOfServiceUtility    = 0x11
)

// backgroundDeferPoll is how often a run asks the scheduler whether the system wants the app's time back (shouldDefer), which has no callback of its own.
const backgroundDeferPoll = 5 * time.Second

var backgroundActivity struct {
	once sync.Once
	sync.Mutex
	id        string
	scheduler objc.ID       // the scheduled NSBackgroundActivityScheduler, 0 for none
	every     time.Duration // its interval
}

// StartBackgroundRefresh connects the host of core's background refresh, which NSBackgroundActivityScheduler runs while the app does, under the bundle's identifier, or appID's outside a bundle; without either the app gets no host.
func StartBackgroundRefresh(appID string) {
	backgroundActivity.once.Do(func() {
		id := backgroundRefreshID()
		if id == "" && appID != "" {
			id = appID + backgroundRefreshSuffix
		}
		if id == "" {
			return
		}
		backgroundActivity.id = id
		driver.ConnectBackgroundRefresh(&driver.BackgroundRefreshHost{
			Schedule: func(every time.Duration) error {
				WithPool(func() { scheduleBackgroundActivity(every) })
				return nil
			},
			Cancel: func() error {
				WithPool(func() { scheduleBackgroundActivity(0) })
				return nil
			},
			Notify: backgroundRefreshNotify,
		})
	})
}

// scheduleBackgroundActivity replaces the scheduled activity with one repeating every, none for 0, and keeps one that repeats every already, as a new one starts its interval anew.
func scheduleBackgroundActivity(every time.Duration) {
	backgroundActivity.Lock()
	defer backgroundActivity.Unlock()
	if backgroundActivity.scheduler != 0 && backgroundActivity.every == every {
		return
	}
	backgroundActivity.every = every
	if old := backgroundActivity.scheduler; old != 0 {
		old.Send(sel("invalidate"))
		old.Send(sel("release"))
		backgroundActivity.scheduler = 0
	}
	if every <= 0 {
		return
	}
	scheduler := objc.ID(Class("NSBackgroundActivityScheduler")).Send(sel("alloc")).Send(sel("initWithIdentifier:"), NSString(backgroundActivity.id))
	if scheduler == 0 {
		return
	}
	scheduler.Send(sel("setRepeats:"), true)
	scheduler.Send(sel("setInterval:"), every.Seconds())
	// The system may run it up to half an interval early or late, which lets it group the work with other apps'.
	scheduler.Send(sel("setTolerance:"), every.Seconds()/2)
	scheduler.Send(sel("setQualityOfService:"), qualityOfServiceUtility)
	run := objcblock.New(func(_ objc.Block, completion objc.ID) {
		runBackgroundActivity(scheduler, completion.Send(sel("copy")))
	})
	scheduler.Send(sel("scheduleWithBlock:"), run)
	run.Release()
	backgroundActivity.scheduler = scheduler
}

// runBackgroundActivity runs the app's handler for one of the scheduler's runs, its context cancelled as the scheduler says the system wants the time back, and calls the run's completion: finished, or deferred when the time ran out so the scheduler tries again soon.
func runBackgroundActivity(scheduler, completion objc.ID) {
	scheduler.Send(sel("retain"))
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(backgroundDeferPoll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if objc.Send[bool](scheduler, sel("shouldDefer")) {
					cancel()
					return
				}
			}
		}
	}()
	go func() {
		err := driver.RunBackgroundRefresh(ctx)
		deferred := ctx.Err() != nil && err != nil
		cancel()
		result := uintptr(backgroundActivityFinished)
		if deferred {
			result = backgroundActivityDeferred
		}
		WithPool(func() {
			CallBlock(completion, result)
			completion.Send(sel("release"))
			scheduler.Send(sel("release"))
		})
	}()
}
