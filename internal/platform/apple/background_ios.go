//go:build ios

package apple

import (
	"context"
	"errors"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const backgroundTasksPath = "/System/Library/Frameworks/BackgroundTasks.framework/BackgroundTasks"

// backgroundRefreshIntervalKey keeps, in the app's user defaults, the interval ScheduleBackgroundRefresh asked for, as an app refresh request runs once and each run submits the next.
const backgroundRefreshIntervalKey = "NSGoBackgroundRefreshInterval"

var backgroundRefresh struct {
	once      sync.Once
	id        string
	procID    string
	scheduler objc.ID
}

// StartBackgroundRefresh registers the background refresh and processing tasks nsgo build permits in Info.plist (background.refresh and background.processing in nsgo.yaml) with BGTaskScheduler, which allows it only until the app finishes launching, and connects the corresponding hosts. Call it from application:didFinishLaunchingWithOptions: (or NSGoStart for embedded iOS hosts), before launch finishes.
func StartBackgroundRefresh(storage BackgroundRefreshStorage) {
	backgroundRefresh.once.Do(func() {
		id := backgroundRefreshID()
		procID := backgroundProcessingID()
		wantRefresh := id != "" && permitsBackgroundTask(id)
		wantProcessing := procID != "" && permitsBackgroundTask(procID)
		if !wantRefresh && !wantProcessing {
			return
		}
		if _, err := loadOptional(backgroundTasksPath); err != nil || Class("BGTaskScheduler") == 0 {
			return
		}
		scheduler := objc.ID(Class("BGTaskScheduler")).Send(sel("sharedScheduler"))
		backgroundRefresh.scheduler = scheduler
		if wantRefresh {
			// The scheduler runs the handler on a queue of its own, as the queue is nil.
			launch := objcblock.New(func(_ objc.Block, task objc.ID) { runBackgroundRefreshTask(task) })
			registered := objc.Send[bool](scheduler, sel("registerForTaskWithIdentifier:usingQueue:launchHandler:"), NSString(id), objc.ID(0), launch)
			launch.Release()
			if registered {
				backgroundRefresh.id = id
				driver.ConnectBackgroundRefresh(&driver.BackgroundRefreshHost{
					Schedule: func(every time.Duration) error {
						var err error
						WithPool(func() {
							key := NSString(backgroundRefreshIntervalKey)
							same := objc.Send[float64](userDefaults(), sel("doubleForKey:"), key) == every.Seconds()
							// A new request starts the wait anew, so the one pending for the same interval stays.
							if same && backgroundRefreshPending() {
								return
							}
							err = submitBackgroundRefresh(every)
							if err == nil {
								userDefaults().Send(sel("setDouble:forKey:"), every.Seconds(), key)
							}
						})
						return err
					},
					Cancel: func() error {
						WithPool(func() {
							userDefaults().Send(sel("removeObjectForKey:"), NSString(backgroundRefreshIntervalKey))
							scheduler.Send(sel("cancelTaskRequestWithIdentifier:"), NSString(id))
						})
						return nil
					},
					Notify:  backgroundRefreshNotify,
					DataDir: storage.DataDir,
					Store:   storage.Store,
					Secrets: storage.secretStore(),
				})
			}
		}
		if wantProcessing {
			launch := objcblock.New(func(_ objc.Block, task objc.ID) { runBackgroundProcessingTask(task) })
			registered := objc.Send[bool](scheduler, sel("registerForTaskWithIdentifier:usingQueue:launchHandler:"), NSString(procID), objc.ID(0), launch)
			launch.Release()
			if registered {
				backgroundRefresh.procID = procID
				driver.ConnectBackgroundProcessing(&driver.BackgroundProcessingHost{
					Schedule: func(opts driver.BackgroundProcessingOptions) error {
						var err error
						WithPool(func() { err = submitBackgroundProcessing(opts) })
						return err
					},
					Cancel: func() error {
						WithPool(func() {
							scheduler.Send(sel("cancelTaskRequestWithIdentifier:"), NSString(procID))
						})
						return nil
					},
					Notify:  backgroundRefreshNotify,
					DataDir: storage.DataDir,
					Store:   storage.Store,
					Secrets: storage.secretStore(),
				})
			}
		}
	})
}

// permitsBackgroundTask reports whether Info.plist's BGTaskSchedulerPermittedIdentifiers lists id, without which BGTaskScheduler refuses to register it.
func permitsBackgroundTask(id string) bool {
	ids := objc.ID(Class("NSBundle")).Send(sel("mainBundle")).Send(sel("objectForInfoDictionaryKey:"), NSString("BGTaskSchedulerPermittedIdentifiers"))
	if ids == 0 || !objc.Send[bool](ids, sel("isKindOfClass:"), objc.ID(Class("NSArray"))) {
		return false
	}
	return objc.Send[bool](ids, sel("containsObject:"), NSString(id))
}

func userDefaults() objc.ID {
	return objc.ID(Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
}

// backgroundRefreshPending reports whether the scheduler holds a request for the app's refresh, waiting a second at most for its answer, which comes on a queue of its own.
func backgroundRefreshPending() bool {
	answer := make(chan bool, 1)
	got := objcblock.New(func(_ objc.Block, requests objc.ID) {
		pending := false
		ForEach(requests, func(r objc.ID) {
			pending = pending || GoString(r.Send(sel("identifier"))) == backgroundRefresh.id
		})
		answer <- pending
	})
	backgroundRefresh.scheduler.Send(sel("getPendingTaskRequestsWithCompletionHandler:"), got)
	got.Release()
	select {
	case pending := <-answer:
		return pending
	case <-time.After(time.Second):
		return false
	}
}

// submitBackgroundRefresh asks for the next run no earlier than every from now, replacing the request pending.
func submitBackgroundRefresh(every time.Duration) error {
	request := objc.ID(Class("BGAppRefreshTaskRequest")).Send(sel("alloc")).Send(sel("initWithIdentifier:"), NSString(backgroundRefresh.id))
	defer request.Send(sel("release"))
	request.Send(sel("setEarliestBeginDate:"), objc.ID(Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), every.Seconds()))
	var failure objc.ID
	if !objc.Send[bool](backgroundRefresh.scheduler, sel("submitTaskRequest:error:"), request, unsafe.Pointer(&failure)) {
		// BGTaskSchedulerErrorCode: unavailable (1), as in the simulator or with Background App Refresh off, too many pending (2), not permitted (3).
		if failure != 0 && objc.Send[int](failure, sel("code")) == 1 {
			return driver.ErrBackgroundRefreshUnavailable
		}
		message := "the system refused the request"
		if failure != 0 {
			message = GoString(failure.Send(sel("localizedDescription")))
		}
		return errors.New("apple: background refresh: " + message)
	}
	return nil
}

// runBackgroundRefreshTask runs the app's handler for a BGAppRefreshTask, its context cancelled by the task's expiration, submits the next run while the schedule stands, and completes the task.
func runBackgroundRefreshTask(task objc.ID) {
	task.Send(sel("retain"))
	ctx, cancel := context.WithCancel(context.Background())
	expire := objcblock.New(func(objc.Block) { cancel() })
	task.Send(sel("setExpirationHandler:"), expire)
	expire.Release()
	go func() {
		err := driver.RunBackgroundRefresh(ctx)
		cancel()
		WithPool(func() {
			// Before the task completes, as the system may suspend the app as soon as it does.
			if every := objc.Send[float64](userDefaults(), sel("doubleForKey:"), NSString(backgroundRefreshIntervalKey)); every > 0 {
				_ = submitBackgroundRefresh(time.Duration(every * float64(time.Second)))
			}
			task.Send(sel("setTaskCompletedWithSuccess:"), err == nil)
			task.Send(sel("release"))
		})
	}()
}

// submitBackgroundProcessing submits a BGProcessingTaskRequest with opts, replacing any pending processing request.
func submitBackgroundProcessing(opts driver.BackgroundProcessingOptions) error {
	request := objc.ID(Class("BGProcessingTaskRequest")).Send(sel("alloc")).Send(sel("initWithIdentifier:"), NSString(backgroundRefresh.procID))
	defer request.Send(sel("release"))
	if opts.Earliest > 0 {
		request.Send(sel("setEarliestBeginDate:"), objc.ID(Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), opts.Earliest.Seconds()))
	}
	request.Send(sel("setRequiresNetworkConnectivity:"), opts.NeedsNetwork)
	request.Send(sel("setRequiresExternalPower:"), opts.NeedsPower)
	var failure objc.ID
	if !objc.Send[bool](backgroundRefresh.scheduler, sel("submitTaskRequest:error:"), request, unsafe.Pointer(&failure)) {
		if failure != 0 && objc.Send[int](failure, sel("code")) == 1 {
			return driver.ErrBackgroundProcessingUnavailable
		}
		message := "the system refused the request"
		if failure != 0 {
			message = GoString(failure.Send(sel("localizedDescription")))
		}
		return errors.New("apple: background processing: " + message)
	}
	return nil
}

// runBackgroundProcessingTask runs the app's processing handler for a BGProcessingTask, cancelling its context on expiration and completing the task when it returns.
func runBackgroundProcessingTask(task objc.ID) {
	task.Send(sel("retain"))
	ctx, cancel := context.WithCancel(context.Background())
	expire := objcblock.New(func(objc.Block) { cancel() })
	task.Send(sel("setExpirationHandler:"), expire)
	expire.Release()
	go func() {
		err := driver.RunBackgroundProcessing(ctx)
		cancel()
		WithPool(func() {
			task.Send(sel("setTaskCompletedWithSuccess:"), err == nil)
			task.Send(sel("release"))
		})
	}()
}
