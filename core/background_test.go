package core_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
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

func TestBackgroundRefreshStorageDataDirAndSecrets(t *testing.T) {
	t.Cleanup(func() { core.OnBackgroundRefresh(nil) })

	var viewScope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		viewScope = cx
		return core.Text{ContentFunc: func() string {
			v, _ := cx.Storage().GetItem("status")
			return "status:" + v
		}}
	}, nsgotest.BackgroundRefresh())

	// Views write a setting, a file in DataDir, and a credential in Secrets.
	app.Post(func() {
		if err := viewScope.Storage().SetItem("endpoint", "https://cluster.example"); err != nil {
			t.Errorf("view SetItem: %v", err)
		}
		if err := viewScope.Storage().SetItem("status", "idle"); err != nil {
			t.Errorf("view SetItem status: %v", err)
		}
	})
	app.Settle()
	viewDataDir := viewScope.DataDir()
	if viewDataDir == "" {
		t.Fatal("view DataDir is empty")
	}
	if err := os.WriteFile(filepath.Join(viewDataDir, "clusters.txt"), []byte("prod\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	vs := viewScope.Secrets()
	vs.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
	if err := vs.Set("api-token", "secret-123"); err != nil {
		t.Fatalf("view Secrets.Set: %v", err)
	}

	var gotEndpoint, gotDataDir, gotFile, gotToken string
	var gotKeys []string
	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		st := r.Storage()
		gotEndpoint, _ = st.GetItem("endpoint")
		gotKeys = st.Keys()
		if err := st.SetItem("status", "checked"); err != nil {
			return err
		}
		if err := st.SetItem("temp", "drop"); err != nil {
			return err
		}
		st.RemoveItem("temp")
		if err := st.Err(); err != nil {
			return err
		}

		gotDataDir = r.DataDir()
		raw, err := os.ReadFile(filepath.Join(gotDataDir, "clusters.txt"))
		if err != nil {
			return err
		}
		gotFile = string(raw)
		if err := os.WriteFile(filepath.Join(gotDataDir, "report.txt"), []byte("healthy\n"), 0o600); err != nil {
			return err
		}

		sec := r.Secrets()
		tok, ok, err := sec.Get("api-token")
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("api-token missing")
		}
		gotToken = tok
		return sec.Set("api-token", "secret-456")
	})

	if err := app.RunBackgroundRefresh(t.Context()); err != nil {
		t.Fatalf("RunBackgroundRefresh: %v", err)
	}

	if gotEndpoint != "https://cluster.example" {
		t.Errorf("endpoint = %q, want https://cluster.example", gotEndpoint)
	}
	if !slices.Equal(gotKeys, []string{"endpoint", "status"}) {
		t.Errorf("keys = %v, want [endpoint status]", gotKeys)
	}
	if gotDataDir != viewDataDir {
		t.Errorf("DataDir = %q, want %q", gotDataDir, viewDataDir)
	}
	if gotFile != "prod\n" {
		t.Errorf("file = %q, want prod\\n", gotFile)
	}
	if gotToken != "secret-123" {
		t.Errorf("token = %q, want secret-123", gotToken)
	}

	// Reactive view must see the Storage change made by the background handler.
	app.Find("status:checked")

	// View's DataDir and Secrets must see what the handler wrote.
	report, err := os.ReadFile(filepath.Join(viewDataDir, "report.txt"))
	if err != nil || string(report) != "healthy\n" {
		t.Errorf("report.txt = %q, %v; want healthy\\n", string(report), err)
	}
	if tok, ok, err := viewScope.Secrets().Get("api-token"); err != nil || !ok || tok != "secret-456" {
		t.Errorf("rotated secret = (%q, %v, %v), want (secret-456, true, nil)", tok, ok, err)
	}
}

func TestBackgroundRefreshViewlessWithoutStoreOrSecrets(t *testing.T) {
	t.Cleanup(func() { core.OnBackgroundRefresh(nil) })
	disconnect, ok := driver.ConnectBackgroundRefreshTest(&driver.BackgroundRefreshHost{
		Schedule: func(time.Duration) error { return nil },
		Cancel:   func() error { return nil },
		Notify:   func(context.Context, driver.Notification) (bool, error) { return false, nil },
	})
	if !ok {
		t.Fatal("another test owns background refresh")
	}
	defer disconnect()

	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		if r.DataDir() != "" {
			return errors.New("expected empty DataDir")
		}
		if err := r.Storage().SetItem("k", "v"); err != nil {
			return err
		}
		if got, ok := r.Storage().GetItem("k"); !ok || got != "v" {
			return errors.New("repeated Storage() did not share fallback store")
		}
		r.Storage().Clear()
		if len(r.Storage().Keys()) != 0 {
			return errors.New("Clear left keys")
		}
		if _, _, err := r.Secrets().Get("tok"); !errors.Is(err, core.ErrSecretsUnavailable) {
			return errors.New("expected ErrSecretsUnavailable without secret store")
		}
		return nil
	})
	if err := driver.RunBackgroundRefresh(t.Context()); err != nil {
		t.Fatalf("RunBackgroundRefresh: %v", err)
	}
}

func TestBackgroundProcessingSchedulesRunsAndCancels(t *testing.T) {
	t.Cleanup(func() { core.OnBackgroundProcessing(nil) })
	core.OnBackgroundProcessing(nil)

	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.BackgroundProcessing())

	if !scope.Env().CanBackgroundProcessing() {
		t.Fatal("CanBackgroundProcessing is false with nsgotest.BackgroundProcessing")
	}
	if err := core.ScheduleBackgroundProcessing(core.BackgroundProcessingOptions{NeedsPower: true}); !errors.Is(err, core.ErrNoBackgroundProcessingHandler) {
		t.Fatalf("schedule without handler = %v", err)
	}
	if err := app.RunBackgroundProcessing(t.Context()); !errors.Is(err, core.ErrNoBackgroundProcessingHandler) {
		t.Fatalf("run without handler = %v", err)
	}

	app.NotificationPermission = core.NotificationsGranted
	var runs int
	core.OnBackgroundProcessing(func(r *core.BackgroundRefresh) error {
		runs++
		if err := r.Storage().SetItem("indexed", "yes"); err != nil {
			return err
		}
		_, err := r.Notify(core.Notification{ID: "proc:done", Title: "Done"})
		return err
	})

	want := core.BackgroundProcessingOptions{Earliest: 5 * time.Minute, NeedsNetwork: true, NeedsPower: true}
	if err := core.ScheduleBackgroundProcessing(want); err != nil {
		t.Fatal(err)
	}
	got, ok := app.BackgroundProcessingRequest()
	if !ok || got != want {
		t.Fatalf("BackgroundProcessingRequest = (%+v, %v), want (%+v, true)", got, ok, want)
	}
	if err := core.CancelBackgroundProcessing(); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.BackgroundProcessingRequest(); ok {
		t.Fatal("pending processing request remained after CancelBackgroundProcessing")
	}

	if err := core.ScheduleBackgroundProcessing(core.BackgroundProcessingOptions{Earliest: -time.Second, NeedsPower: true}); err != nil {
		t.Fatal(err)
	}
	if got, ok := app.BackgroundProcessingRequest(); !ok || got.Earliest != 0 || !got.NeedsPower {
		t.Fatalf("negative Earliest not clamped: (%+v, %v)", got, ok)
	}
	if err := app.RunBackgroundProcessing(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.BackgroundProcessingRequest(); ok {
		t.Fatal("one-shot processing request remained pending after RunBackgroundProcessing")
	}
	if runs != 1 || len(app.Notifications) != 1 || app.Notifications[0].ID != "proc:done" {
		t.Fatalf("runs=%d notifications=%+v", runs, app.Notifications)
	}
	if v, ok := scope.Storage().GetItem("indexed"); !ok || v != "yes" {
		t.Fatalf("storage indexed = (%q, %v), want (yes, true)", v, ok)
	}
}

func TestBackgroundProcessingUnavailableWithoutHost(t *testing.T) {
	var scope *core.Scope
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	if scope.Env().CanBackgroundProcessing() {
		t.Error("CanBackgroundProcessing is true without nsgotest.BackgroundProcessing")
	}
	if err := core.ScheduleBackgroundProcessing(core.BackgroundProcessingOptions{}); !errors.Is(err, core.ErrBackgroundProcessingUnavailable) || !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("schedule = %v", err)
	}
	if err := core.CancelBackgroundProcessing(); !errors.Is(err, core.ErrBackgroundProcessingUnavailable) {
		t.Errorf("cancel = %v", err)
	}
}
