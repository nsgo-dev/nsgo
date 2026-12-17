package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestAndroidBackgroundRefresh starts a packaged app once, then makes JobScheduler start and stop a new Go process without the activity.
func TestAndroidBackgroundRefresh(t *testing.T) {
	if os.Getenv("NSGO_ANDROID_E2E") != "1" {
		t.Skip("set NSGO_ANDROID_E2E=1 to run tests on an Android device")
	}
	ctx := t.Context()
	d, err := adbDevice(ctx, os.Getenv("NSGO_ANDROID_DEVICE"))
	if err != nil {
		t.Fatal(err)
	}
	arch, err := d.goarch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := load(filepath.Join("..", "..", "testdata", "androidbackground"))
	if err != nil {
		t.Fatal(err)
	}
	p = testProject(p)
	p.devAutomation = true // Make the fixture debuggable so run-as can read its private files.
	apk, err := buildAndroidAPK(ctx, p, t.TempDir(), arch)
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		if err := d.run(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	run("install", apk)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.run(cleanup, "uninstall", p.ID); err != nil {
			t.Error(err)
		}
	})
	if err := d.prepareTestScreen(ctx); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		wait, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var err error
		for wait.Err() == nil {
			var value string
			value, err = d.output(wait, "shell", "run-as", p.ID, "cat", "files/"+name)
			if err == nil && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatalf("no %s record from the app: %v", name, err)
		return ""
	}
	run("shell", "am", "start", "-W", "-n", p.ID+androidComponent)
	first := read("scheduled")
	if _, err := strconv.Atoi(first); err != nil {
		t.Fatalf("scheduling failed: %s", first)
	}
	// A force-stop would also cancel the app's scheduled jobs. Let Android kill the background app, and check both the activity host and its Go child have exited.
	run("shell", "am", "start", "-W", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.HOME")
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(500 * time.Millisecond) {
		run("shell", "am", "kill", p.ID)
		alive, err := d.running(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		pids, err := d.output(ctx, "shell", "ps", "-A", "-o", "PID")
		if err != nil {
			t.Fatal(err)
		}
		if !alive && !slices.Contains(strings.Fields(pids), first) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the foreground app did not exit (host running: %v, Go PID: %s)", alive, first)
		}
	}
	sdk, err := d.output(ctx, "shell", "getprop", "ro.build.version.sdk")
	if err != nil {
		t.Fatal(err)
	}
	api, err := strconv.Atoi(strings.TrimSpace(sdk))
	if err != nil {
		t.Fatal(err)
	}
	job := []string{p.ID, "1853056882"}
	if api >= 34 {
		job = append([]string{"-n", "dev.oneo.nsgo"}, job...)
	}
	run(append([]string{"shell", "cmd", "jobscheduler", "run", "-f"}, job...)...)
	second := read("started")
	if _, err := strconv.Atoi(second); err != nil || second == first {
		t.Fatalf("refresh PID %q, want a new Go process after %s", second, first)
	}
	run(append([]string{"shell", "cmd", "jobscheduler", "timeout"}, job...)...)
	if got := read("stopped"); got != context.Canceled.Error() {
		t.Fatalf("stopped refresh context: %q", got)
	}
	t.Logf("JobScheduler started Go PID %s after PID %s exited and cancelled its context", second, first)
}
