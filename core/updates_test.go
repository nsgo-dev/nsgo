package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInstallUpdate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		os      OS
		file    string
		reply   driver.Event
		wantErr string
	}{
		{"linux installs", OSLinux, "hello-1.1.deb", driver.Event{Finished: true}, ""},
		{"linux install fails", OSLinux, "hello-1.1.deb", driver.Event{Text: "exit status 1"}, "exit status 1"},
		{"android opens installer", OSAndroid, "hello-1.1.apk", driver.Event{Finished: true}, ""},
		{"android installer does not start", OSAndroid, "hello-1.1.apk", driver.Event{}, "core: update installer did not start"},
		{"unavailable", OSMacOS, "hello-1.1.pkg", driver.NoPackageInstaller(0), driver.NoInstaller},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cx *Scope
			h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
			h.tree.SetEnvironment(Environment{OS: tc.os})
			h.commit()
			pkg := filepath.Join(t.TempDir(), tc.file)
			if err := os.WriteFile(pkg, []byte("package"), 0o600); err != nil {
				t.Fatal(err)
			}

			calls := 0
			var err error
			InstallUpdate(cx, pkg, func(e error) { calls++; err = e })
			it := command(h.commit(), driver.ItemInstallPackage)
			if it == nil || it.Open().Path != pkg || it.Open().Name != tc.file {
				t.Fatalf("install request = %+v", it)
			}
			if calls != 0 {
				t.Fatalf("callback ran before the backend answered")
			}
			reply := tc.reply
			reply.Kind, reply.Count = driver.EventFiles, it.Count
			h.tree.Dispatch(reply)
			h.tree.Dispatch(reply)
			if calls != 1 {
				t.Fatalf("callback ran %d times, want 1", calls)
			}
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Errorf("install reply = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestUpdaterStateFraction(t *testing.T) {
	for _, tc := range []struct {
		state UpdaterState
		want  float64
	}{
		{UpdaterState{}, 0},
		{UpdaterState{Loaded: 10, Total: 0}, 0},
		{UpdaterState{Loaded: 0, Total: 100}, 0},
		{UpdaterState{Loaded: 25, Total: 100}, 0.25},
		{UpdaterState{Loaded: 150, Total: 100}, 1},
	} {
		if got := tc.state.Fraction(); got != tc.want {
			t.Errorf("Fraction(%+v) = %v, want %v", tc.state, got, tc.want)
		}
	}
}

func setUpdateDownloadStallTimeoutForTest(t *testing.T, d time.Duration) {
	t.Helper()
	updateDownloadStallMu.Lock()
	prev := updateDownloadStallTimeout
	updateDownloadStallTimeout = d
	updateDownloadStallMu.Unlock()
	t.Cleanup(func() {
		updateDownloadStallMu.Lock()
		updateDownloadStallTimeout = prev
		updateDownloadStallMu.Unlock()
	})
}

func TestDownloadAndInstallStagedUpdateSlowProgressSucceedsPastStallTimeout(t *testing.T) {
	setUpdateDownloadStallTimeoutForTest(t, 80*time.Millisecond)
	prevDownload := driver.UpdateDownload
	t.Cleanup(func() { driver.UpdateDownload = prevDownload })

	dir := t.TempDir()
	staged := filepath.Join(dir, "hello-2.0.AppImage")
	if err := os.WriteFile(staged, []byte("verified package"), 0o600); err != nil {
		t.Fatal(err)
	}

	driver.UpdateDownload = func(ctx context.Context, _ driver.Update, _ string, progress func(driver.UpdateDownloadProgress)) (string, error) {
		const chunks = 6
		const total = int64(chunks * 1024)
		for i := 1; i <= chunks; i++ {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(30 * time.Millisecond):
			}
			progress(driver.UpdateDownloadProgress{Loaded: int64(i * 1024), Total: total})
		}
		return staged, nil
	}

	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	h.tree.SetEnvironment(Environment{OS: OSLinux})
	h.commit()

	var (
		doneCalled bool
		donePath   string
		doneErr    error
	)
	DownloadUpdateInBackground(cx, UpdateCheck{Version: "2.0", Size: 6 * 1024}, dir, func(_ *Scope, path string, err error) {
		doneCalled = true
		donePath = path
		doneErr = err
	})
	deadline := time.Now().Add(3 * time.Second)
	for !doneCalled && time.Now().Before(deadline) {
		h.drain()
		time.Sleep(5 * time.Millisecond)
	}
	if !doneCalled {
		t.Fatal("DownloadUpdateInBackground did not complete")
	}
	if doneErr != nil || donePath != staged {
		t.Fatalf("DownloadUpdateInBackground = (%q, %v), want (%q, nil)", donePath, doneErr, staged)
	}
	if update, path, ok := StagedUpdate(cx); !ok || path != staged || update.Version != "2.0" {
		t.Fatalf("staged %+v at %q, %v", update, path, ok)
	}
	if s := cx.rt.updater.GetUntracked(); s.Phase != UpdateReady || s.Loaded != 6*1024 || s.Total != 6*1024 {
		t.Fatalf("after the download the state is %+v, want ready with every byte", s)
	}
	if cx.UpdateActive() {
		t.Fatal("UpdateActive remained true after the download")
	}

	doneCalled = false
	InstallStagedUpdate(cx, func(_ *Scope, update UpdateCheck, path string, err error) {
		doneCalled = true
		donePath, doneErr = path, err
	})
	deadline = time.Now().Add(3 * time.Second)
	for !doneCalled && time.Now().Before(deadline) {
		h.drain()
		if it := command(h.commit(), driver.ItemInstallPackage); it != nil {
			h.tree.Dispatch(driver.Event{Kind: driver.EventFiles, Count: it.Count, Finished: true})
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !doneCalled || doneErr != nil || donePath != staged {
		t.Fatalf("InstallStagedUpdate = (%v, %q, %v), want (true, %q, nil)", doneCalled, donePath, doneErr, staged)
	}
	if _, _, ok := StagedUpdate(cx); ok || cx.UpdateActive() || cx.rt.updater.GetUntracked().Phase != UpdateIdle {
		t.Fatalf("after installing: staged %v, active %v, state %+v", ok, cx.UpdateActive(), cx.rt.updater.GetUntracked())
	}
	InstallStagedUpdate(cx, func(_ *Scope, _ UpdateCheck, _ string, err error) { doneErr = err })
	if doneErr == nil {
		t.Fatal("installing with nothing staged succeeded")
	}
}

func TestDownloadUpdateInBackgroundStallCancelsWithStallError(t *testing.T) {
	setUpdateDownloadStallTimeoutForTest(t, 60*time.Millisecond)
	prevDownload := driver.UpdateDownload
	t.Cleanup(func() { driver.UpdateDownload = prevDownload })

	driver.UpdateDownload = func(ctx context.Context, _ driver.Update, _ string, progress func(driver.UpdateDownloadProgress)) (string, error) {
		progress(driver.UpdateDownloadProgress{Loaded: 1024, Total: 10240})
		// Stop delivering bytes; duplicate zero-delta callbacks must not reset the stall watchdog.
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-ticker.C:
				progress(driver.UpdateDownloadProgress{Loaded: 1024, Total: 10240})
			}
		}
	}

	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	h.tree.SetEnvironment(Environment{OS: OSLinux})
	h.commit()

	var (
		doneCalled bool
		doneErr    error
	)
	DownloadUpdateInBackground(cx, UpdateCheck{Version: "2.0", Size: 10240}, t.TempDir(), func(_ *Scope, _ string, err error) {
		doneCalled = true
		doneErr = err
	})

	deadline := time.Now().Add(3 * time.Second)
	for !doneCalled && time.Now().Before(deadline) {
		h.drain()
		time.Sleep(5 * time.Millisecond)
	}
	if !doneCalled {
		t.Fatal("stalled DownloadUpdateInBackground did not cancel")
	}
	if doneErr == nil || !strings.Contains(doneErr.Error(), "stalled") {
		t.Fatalf("stall error = %v, want error naming the stall", doneErr)
	}
	if cx.UpdateActive() {
		t.Fatal("UpdateActive remained true after stall failure")
	}
}
