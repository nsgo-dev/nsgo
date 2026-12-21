//go:build darwin && !ios

package apple

import (
	"context"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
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
func StartBackgroundRefresh(appID string, storage BackgroundRefreshStorage) {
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
			Notify:  backgroundRefreshNotify,
			DataDir: storage.DataDir,
			Store:   storage.Store,
			Secrets: storage.secretStore(),
		})
	})
}

// scheduleBackgroundActivity replaces the scheduled activity with one repeating every, none for 0, and keeps one that repeats every already, as a new one starts its interval anew. The replaced scheduler is invalidated and released after the lock is let go, so that a run starting on its queue meanwhile sees it replaced (retainBackgroundScheduler) and never touches it.
func scheduleBackgroundActivity(every time.Duration) {
	backgroundActivity.Lock()
	if backgroundActivity.scheduler != 0 && backgroundActivity.every == every {
		backgroundActivity.Unlock()
		return
	}
	backgroundActivity.every = every
	old := backgroundActivity.scheduler
	backgroundActivity.scheduler = 0
	if every > 0 {
		backgroundActivity.scheduler = newBackgroundScheduler(every)
	}
	backgroundActivity.Unlock()
	if old != 0 {
		ffi.Send(old, sel("invalidate"))
		ffi.Send(old, sel("release"))
	}
}

// newBackgroundScheduler schedules an NSBackgroundActivityScheduler repeating every, 0 if none could be made; the caller holds backgroundActivity's lock and owns the reference.
func newBackgroundScheduler(every time.Duration) objc.ID {
	scheduler := ffi.GetIDOfID(ffi.GetID(objc.ID(Class("NSBackgroundActivityScheduler")), sel("alloc")), sel("initWithIdentifier:"), NSString(backgroundActivity.id))
	if scheduler == 0 {
		return 0
	}
	ffi.SendBool(scheduler, sel("setRepeats:"), true)
	ffi.SendFloat(scheduler, sel("setInterval:"), every.Seconds())
	// The system may run it up to half an interval early or late, which lets it group the work with other apps'.
	ffi.SendFloat(scheduler, sel("setTolerance:"), every.Seconds()/2)
	ffi.SendInt(scheduler, sel("setQualityOfService:"), qualityOfServiceUtility)
	run := objcblock.New(func(_ objc.Block, completion objc.ID) {
		if !retainBackgroundScheduler(scheduler) {
			// Replaced, and perhaps already freed: the run has nothing to do.
			CallBlock(completion, uintptr(backgroundActivityFinished))
			return
		}
		runBackgroundActivity(scheduler, ffi.GetID(completion, sel("copy")))
	})
	ffi.SendBlock(scheduler, sel("scheduleWithBlock:"), run)
	ffi.BlockRelease(run)
	return scheduler
}

// retainBackgroundScheduler retains scheduler for a run if it is still the scheduled one, which backgroundActivity's reference keeps alive while its lock is held, and reports whether it did.
func retainBackgroundScheduler(scheduler objc.ID) bool {
	backgroundActivity.Lock()
	defer backgroundActivity.Unlock()
	if backgroundActivity.scheduler != scheduler {
		return false
	}
	ffi.Send(scheduler, sel("retain"))
	return true
}

// runBackgroundActivity runs the app's handler for one of the scheduler's runs, its context cancelled as the scheduler says the system wants the time back, and calls the run's completion: finished, or deferred when the time ran out so the scheduler tries again soon. It takes over the reference retainBackgroundScheduler took.
func runBackgroundActivity(scheduler, completion objc.ID) {
	ctx, cancel := context.WithCancel(context.Background())
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		ticker := time.NewTicker(backgroundDeferPoll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if ffi.GetBool(scheduler, sel("shouldDefer")) {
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
		<-pollDone
		result := uintptr(backgroundActivityFinished)
		if deferred {
			result = backgroundActivityDeferred
		}
		WithPool(func() {
			CallBlock(completion, result)
			ffi.Send(completion, sel("release"))
			ffi.Send(scheduler, sel("release"))
		})
	}()
}
