package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestBackgroundRefreshSchedulesRunsAndNotifies(t *testing.T) {
	t.Cleanup(func() { core.OnBackgroundRefresh(nil) })
	core.OnBackgroundRefresh(nil)
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.BackgroundRefresh())
	if !scope.Env().CanBackgroundRefresh() {
		t.Fatal("CanBackgroundRefresh is false with nsgotest.BackgroundRefresh")
	}
	if err := core.ScheduleBackgroundRefresh(time.Hour); !errors.Is(err, core.ErrNoBackgroundRefreshHandler) {
		t.Fatalf("schedule without a handler: %v", err)
	}
	if err := app.RunBackgroundRefresh(t.Context()); !errors.Is(err, core.ErrNoBackgroundRefreshHandler) {
		t.Fatalf("run without a handler: %v", err)
	}

	var runs int
	var shown []bool
	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		runs++
		ok, err := r.Notify(core.Notification{ID: "cluster:prod", Title: "prod", Body: "2 pods crash looping"})
		if err != nil {
			return err
		}
		shown = append(shown, ok)
		if _, err := r.Notify(core.Notification{ID: "bad"}); !errors.Is(err, core.ErrNotification) {
			t.Errorf("a notification without a title: %v", err)
		}
		return nil
	})
	if err := core.ScheduleBackgroundRefresh(time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := app.BackgroundRefreshInterval(); got != core.MinBackgroundRefreshInterval {
		t.Errorf("a minute's schedule is %v, want the minimum %v", got, core.MinBackgroundRefreshInterval)
	}
	if err := core.ScheduleBackgroundRefresh(2 * time.Hour); err != nil || app.BackgroundRefreshInterval() != 2*time.Hour {
		t.Errorf("rescheduled to %v (%v), want 2h", app.BackgroundRefreshInterval(), err)
	}

	// Without the permission the system takes no notification.
	if err := app.RunBackgroundRefresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	app.NotificationPermission = core.NotificationsGranted
	if err := app.RunBackgroundRefresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	if runs != 2 || len(shown) != 2 || shown[0] || !shown[1] {
		t.Errorf("runs %d, shown %v", runs, shown)
	}
	if len(app.Notifications) != 1 || app.Notifications[0].ID != "cluster:prod" {
		t.Errorf("notifications %+v", app.Notifications)
	}

	if err := core.CancelBackgroundRefresh(); err != nil || app.BackgroundRefreshInterval() != 0 {
		t.Errorf("cancelled: %v, interval %v", err, app.BackgroundRefreshInterval())
	}
}

func TestBackgroundRefreshEndsWithTheSystemsTime(t *testing.T) {
	t.Cleanup(func() { core.OnBackgroundRefresh(nil) })
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return core.View{} }, nsgotest.BackgroundRefresh())
	app.NotificationPermission = core.NotificationsGranted
	failed := errors.New("cluster unreachable")
	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		<-r.Context().Done()
		if _, err := r.Notify(core.Notification{ID: "late", Title: "Too late"}); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("notify after the time ran out: %v", err)
		}
		return failed
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := app.RunBackgroundRefresh(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("a run whose time ran out before it started: %v", err)
	}
	ctx, cancel = context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := app.RunBackgroundRefresh(ctx); !errors.Is(err, failed) {
		t.Errorf("run: %v, want the handler's error", err)
	}
	if len(app.Notifications) != 0 {
		t.Errorf("notifications after the time ran out: %+v", app.Notifications)
	}
}

func TestBackgroundRefreshUnavailableWithoutAHost(t *testing.T) {
	var scope *core.Scope
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	if scope.Env().CanBackgroundRefresh() {
		t.Error("CanBackgroundRefresh is true headless without nsgotest.BackgroundRefresh")
	}
	if err := core.ScheduleBackgroundRefresh(time.Hour); !errors.Is(err, core.ErrBackgroundRefreshUnavailable) || !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("schedule: %v", err)
	}
	if err := core.CancelBackgroundRefresh(); !errors.Is(err, core.ErrBackgroundRefreshUnavailable) {
		t.Errorf("cancel: %v", err)
	}
}
