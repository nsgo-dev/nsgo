package nsgotest_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// backgroundJob follows a job that ends 15 seconds after the app started: it holds background time only while the app is off the screen with the job under way, and says how the job went.
func backgroundJob(cx *core.Scope) core.Node {
	running := core.NewSignal(cx, true)
	cx.AfterFunc(15*time.Second, func() {
		cx.ShowNotification(core.Notification{ID: "job", Title: "The job ended"}, nil)
		running.Set(false)
	})
	cx.Effect(func() {
		if running.Get() && cx.Env().Lifecycle() == core.LifecycleBackground {
			cx.HoldBackgroundTime("job", func() {
				cx.ShowNotification(core.Notification{ID: "job", Title: "The job goes on without the app"}, nil)
			})
		}
	})
	return core.View{}
}

func TestBackgroundTimeHold(t *testing.T) {
	setLifecycle := func(app *nsgotest.App, l core.Lifecycle) {
		app.SetEnvironment(core.Environment{Lifecycle: l})
	}
	start := func(t *testing.T) *nsgotest.App {
		app := nsgotest.Start(t, backgroundJob)
		app.NotificationPermission = core.NotificationsGranted
		if len(app.BackgroundTimeHolds) != 0 {
			t.Fatalf("holds %+v on screen, want none", app.BackgroundTimeHolds)
		}
		setLifecycle(app, core.LifecycleBackground)
		if len(app.BackgroundTimeHolds) != 1 || app.BackgroundTimeHolds[0].Reason != "job" {
			t.Fatalf("holds %+v in the background, want the job's", app.BackgroundTimeHolds)
		}
		return app
	}
	t.Run("work ends", func(t *testing.T) {
		app := start(t)
		app.Advance(15 * time.Second)
		if len(app.BackgroundTimeHolds) != 0 || len(app.Notifications) != 1 || app.Notifications[0].Title != "The job ended" {
			t.Fatalf("holds %+v, notifications %+v", app.BackgroundTimeHolds, app.Notifications)
		}
	})
	t.Run("the app returns", func(t *testing.T) {
		app := start(t)
		setLifecycle(app, core.LifecycleActive)
		if len(app.BackgroundTimeHolds) != 0 {
			t.Fatalf("holds %+v back on screen, want none", app.BackgroundTimeHolds)
		}
		setLifecycle(app, core.LifecycleBackground)
		if len(app.BackgroundTimeHolds) != 1 {
			t.Fatalf("holds %+v, want a new one", app.BackgroundTimeHolds)
		}
	})
	t.Run("time runs out", func(t *testing.T) {
		app := start(t)
		app.ExpireBackgroundTime()
		if len(app.BackgroundTimeHolds) != 0 || len(app.Notifications) != 1 || app.Notifications[0].Title != "The job goes on without the app" {
			t.Fatalf("holds %+v, notifications %+v", app.BackgroundTimeHolds, app.Notifications)
		}
	})
}
