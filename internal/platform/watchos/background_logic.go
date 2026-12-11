package watchos

import (
	"context"
	"sync"
	"time"
)

// watchBackgroundRunner tracks active WKApplicationRefreshBackgroundTask runs
// so expiration callbacks cancel the matching Go context and completion notifies
// the Swift host exactly once.
type watchBackgroundRunner struct {
	schedule func(delayMs int64)
	finish   func(id uint64)
	run      func(ctx context.Context) error

	mu   sync.Mutex
	runs map[uint64]context.CancelFunc
}

func newWatchBackgroundRunner(schedule func(int64), finish func(uint64), run func(context.Context) error) *watchBackgroundRunner {
	return &watchBackgroundRunner{
		schedule: schedule,
		finish:   finish,
		run:      run,
		runs:     map[uint64]context.CancelFunc{},
	}
}

func (r *watchBackgroundRunner) Schedule(every time.Duration) error {
	if r.schedule != nil {
		r.schedule(every.Milliseconds())
	}
	return nil
}

func (r *watchBackgroundRunner) Cancel() error {
	if r.schedule != nil {
		r.schedule(0)
	}
	return nil
}

func (r *watchBackgroundRunner) Start(id uint64) {
	ctx, cancel := context.WithCancel(context.Background())
	r.mu.Lock()
	r.runs[id] = cancel
	r.mu.Unlock()
	go func() {
		if r.run != nil {
			_ = r.run(ctx)
		}
		r.mu.Lock()
		delete(r.runs, id)
		r.mu.Unlock()
		cancel()
		if r.finish != nil {
			r.finish(id)
		}
	}()
}

func (r *watchBackgroundRunner) Stop(id uint64) {
	r.mu.Lock()
	cancel := r.runs[id]
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
