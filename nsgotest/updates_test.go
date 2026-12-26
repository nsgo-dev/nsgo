//go:build !nsgo_steam

package nsgotest_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
)

// updating is an app that presents updates itself, written with what an app outside this module can import: it finds and downloads an update, then installs it now or as the app quits.
type updating struct {
	*nsgotest.App
	status updater.State
	heard  []error
}

func startUpdating(t *testing.T, version string) *updating {
	t.Helper()
	if nsgotest.Target() != "" {
		t.Skip("the platform's updater answers on a target")
	}
	u := &updating{}
	u.App = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { u.status = updater.Status(cx) })
		hear := func(err error) { u.heard = append(u.heard, err) }
		button := func(label string, press func()) core.Node {
			return core.Text{Content: label, OnPress: func(core.PressEvent) { press() }}
		}
		return core.View{Children: []core.Node{
			button("download", func() {
				updater.Find(cx, false, func(found updater.Update) { updater.Download(cx, found, hear) })
			}),
			button("install", func() { updater.Install(cx, hear) }),
			button("on quit", func() { updater.InstallOnQuit(cx) }),
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	u.Update = func(bool) core.UpdateCheck {
		return core.UpdateCheck{App: "Hello", Current: "1.0", Version: version, Download: "https://example.com/hello-" + version + ".deb?mirror=1", Size: 1000}
	}
	return u
}

// hears waits until the app heard n results in all, and returns the last.
func (u *updating) hears(t *testing.T, n int) error {
	t.Helper()
	u.WaitUntil(5*time.Second, func() bool { return len(u.heard) == n })
	return u.heard[n-1]
}

func TestUpdateDownloadReportsProgressAndInstalls(t *testing.T) {
	t.Parallel()
	u := startUpdating(t, "1.1")
	finish := make(chan error)
	u.DownloadUpdate = func(_ context.Context, update core.UpdateCheck, progress func(loaded, total int64)) error {
		if update.Version != "1.1" || update.Size != 1000 {
			t.Errorf("downloading %+v, want what Update found", update)
		}
		progress(400, 1000)
		return <-finish
	}
	u.Press("text:download")
	u.WaitUntil(5*time.Second, func() bool { return u.status.Loaded == 400 })
	if u.status.Phase != updater.PhaseDownloading || u.status.Fraction() != 0.4 || u.TaskProgress.Value != 0.4 || len(u.heard) != 0 {
		t.Fatalf("downloading: status %+v, task progress %+v, heard %v", u.status, u.TaskProgress, u.heard)
	}
	finish <- nil
	if err := u.hears(t, 1); err != nil || u.status.Phase != updater.PhaseReady || u.status.Loaded != 1000 || len(u.Installs) != 0 {
		t.Fatalf("downloaded: heard %v, status %+v, installs %+v", err, u.status, u.Installs)
	}
	u.InstallPackage = func(path string) error {
		_, err := os.Stat(path)
		return err
	}
	u.Press("text:install")
	if err := u.hears(t, 2); err != nil || u.status.Phase != updater.PhaseIdle || u.Restarts != 1 {
		t.Fatalf("installed: heard %v, status %+v, restarts %d", err, u.status, u.Restarts)
	}
	if len(u.Installs) != 1 || filepath.Base(u.Installs[0].Path) != "hello-1.1.deb" {
		t.Fatalf("installs %+v, want hello-1.1.deb", u.Installs)
	}
}

func TestUpdateDownloadFails(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]error{"failed": errors.New("the connection was lost"), "gone": updater.ErrGone, "cancelled": context.Canceled} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := startUpdating(t, "1.1")
			u.DownloadUpdate = func(_ context.Context, _ core.UpdateCheck, progress func(loaded, total int64)) error {
				progress(400, 1000)
				return want
			}
			u.Press("text:download")
			if err := u.hears(t, 1); !errors.Is(err, want) || u.status.Phase != updater.PhaseIdle || u.TaskProgress.State != core.TaskProgressNone {
				t.Fatalf("heard %v, want %v, status %+v, task progress %+v", err, want, u.status, u.TaskProgress)
			}
			// Without an answer the next one succeeds at once.
			u.DownloadUpdate = nil
			u.Press("text:download")
			if err := u.hears(t, 2); err != nil || u.status.Phase != updater.PhaseReady {
				t.Fatalf("the second download heard %v, status %+v", err, u.status)
			}
		})
	}
}

// A download the test leaves under way ends with the test.
func TestUpdateDownloadEndsWithTheTest(t *testing.T) {
	t.Parallel()
	ended := make(chan error, 1)
	t.Run("app", func(t *testing.T) {
		u := startUpdating(t, "1.1")
		u.DownloadUpdate = func(ctx context.Context, _ core.UpdateCheck, progress func(loaded, total int64)) error {
			progress(1, 1000)
			<-ctx.Done()
			ended <- ctx.Err()
			return ctx.Err()
		}
		u.Press("text:download")
		u.WaitUntil(5*time.Second, func() bool { return u.status.Loaded == 1 })
	})
	if nsgotest.Target() != "" {
		return
	}
	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("the download ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the download outlived its test")
	}
}

func TestFailedUpdateInstallStaysReady(t *testing.T) {
	t.Parallel()
	u := startUpdating(t, "1.1")
	refused := errors.New("authentication cancelled")
	u.InstallPackage = func(string) error { return refused }
	u.Press("text:download")
	if err := u.hears(t, 1); err != nil {
		t.Fatal(err)
	}
	u.Press("text:install")
	if err := u.hears(t, 2); err == nil || err.Error() != refused.Error() || u.status.Phase != updater.PhaseReady || u.Restarts != 0 {
		t.Fatalf("heard %v, status %+v, restarts %d", err, u.status, u.Restarts)
	}
	u.InstallPackage = nil
	u.Press("text:install")
	if err := u.hears(t, 3); err != nil || len(u.Installs) != 2 || u.Restarts != 1 {
		t.Fatalf("installing again heard %v, installs %+v, restarts %d", err, u.Installs, u.Restarts)
	}
}

func TestUpdateInstallsOnQuit(t *testing.T) {
	t.Parallel()
	u := startUpdating(t, "1.1")
	u.Press("text:download")
	if err := u.hears(t, 1); err != nil {
		t.Fatal(err)
	}
	u.Press("text:on quit")
	if len(u.Installs) != 0 {
		t.Fatalf("installed %+v before the app quit", u.Installs)
	}
	u.RequestQuit(false)
	if len(u.Installs) != 1 || filepath.Base(u.Installs[0].Path) != "hello-1.1.deb" || u.Quits != 1 || u.Restarts != 0 {
		t.Fatalf("installs %+v, quits %d, restarts %d", u.Installs, u.Quits, u.Restarts)
	}
}

// Two apps with a download under way at once each hear their own answer.
func TestUpdateDownloadsAreEachApps(t *testing.T) {
	t.Parallel()
	first, second := startUpdating(t, "1.1"), startUpdating(t, "2.0")
	lost := errors.New("the connection was lost")
	finish := make(chan struct{})
	answer := func(u *updating, loaded int64, err error) {
		u.DownloadUpdate = func(_ context.Context, update core.UpdateCheck, progress func(loaded, total int64)) error {
			progress(loaded, update.Size)
			<-finish
			return err
		}
		u.Press("text:download")
		u.WaitUntil(5*time.Second, func() bool { return u.status.Loaded == loaded })
	}
	answer(first, 100, nil)
	answer(second, 200, lost)
	if first.status.Loaded != 100 {
		t.Errorf("the second app's progress reached the first: %+v", first.status)
	}
	close(finish)
	if err := first.hears(t, 1); err != nil || first.status.Phase != updater.PhaseReady {
		t.Errorf("the first app heard %v, status %+v", err, first.status)
	}
	if err := second.hears(t, 1); !errors.Is(err, lost) || second.status.Phase != updater.PhaseIdle {
		t.Errorf("the second app heard %v, status %+v", err, second.status)
	}
}
