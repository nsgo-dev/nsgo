package nsgotest

import (
	"context"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// BackgroundRefresh has the app run background refreshes in the model: Env.CanBackgroundRefresh reports true, ScheduleBackgroundRefresh and CancelBackgroundRefresh change BackgroundRefreshInterval, and RunBackgroundRefresh runs the handler core.OnBackgroundRefresh set, whose BackgroundRefresh.Notify shows its notifications in App.Notifications as Scope.ShowNotification does headless, also under nsgo test -target. The service is process-wide, so tests using it must run one at a time.
func BackgroundRefresh() Option {
	return func(a *App) { a.background = &backgroundRefresh{} }
}

type backgroundRefresh struct {
	mu    sync.Mutex
	every time.Duration
}

func (b *backgroundRefresh) connect(a *App) {
	a.t.Helper()
	host := &driver.BackgroundRefreshHost{
		Schedule: func(every time.Duration) error {
			b.mu.Lock()
			b.every = every
			b.mu.Unlock()
			return nil
		},
		Cancel: func() error {
			b.mu.Lock()
			b.every = 0
			b.mu.Unlock()
			return nil
		},
		Notify: func(_ context.Context, n driver.Notification) (bool, error) {
			return a.notifyInBackground(n), nil
		},
		DataDir: func() string {
			if a.target != nil {
				a.target.mu.Lock()
				scope := a.target.appScope
				a.target.mu.Unlock()
				if scope != nil {
					return scope.DataDir()
				}
			}
			return a.dataDir
		},
		Store: func() any {
			return a.store
		},
		Secrets: a.Secrets,
	}
	disconnect, ok := driver.ConnectBackgroundRefreshTest(host)
	if !ok {
		a.t.Fatal("nsgotest: another app owns background refresh; run background refresh tests one at a time")
		return
	}
	a.t.Cleanup(disconnect)
}

// BackgroundRefreshInterval is the interval the app last asked background refreshes for with core.ScheduleBackgroundRefresh, MinBackgroundRefreshInterval at least, and 0 before it asked and after core.CancelBackgroundRefresh. It needs the BackgroundRefresh option.
func (a *App) BackgroundRefreshInterval() time.Duration {
	a.t.Helper()
	if a.background == nil {
		a.t.Fatal("nsgotest: BackgroundRefreshInterval needs the BackgroundRefresh option")
		return 0
	}
	a.background.mu.Lock()
	defer a.background.mu.Unlock()
	return a.background.every
}

// RunBackgroundRefresh has the system run the handler core.OnBackgroundRefresh set once, on the test's goroutine, as when its schedule comes due, with ctx as its context: cancel ctx to take the time back as the system does. It settles once the handler returns, and returns the handler's error, or core.ErrNoBackgroundRefreshHandler without one. It needs the BackgroundRefresh option, and runs whether or not the app scheduled refreshes.
func (a *App) RunBackgroundRefresh(ctx context.Context) error {
	a.t.Helper()
	if a.background == nil {
		a.t.Fatal("nsgotest: RunBackgroundRefresh needs the BackgroundRefresh option")
		return nil
	}
	err := driver.RunBackgroundRefresh(ctx)
	if err == driver.ErrNoBackgroundRefreshHandler {
		err = core.ErrNoBackgroundRefreshHandler
	}
	a.Settle()
	return err
}

// notifyInBackground shows or schedules n as the model does a ShowNotification's, while the permission is granted, and reports whether it did.
func (a *App) notifyInBackground(n driver.Notification) bool {
	if a.notificationPermission() != core.NotificationsGranted {
		return false
	}
	a.takeNotification(n)
	return true
}
