//go:build darwin && !ios

package restart

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// bundleWith makes dir/name holding a file named marker.
func bundleWith(t *testing.T, dir, name, marker string) string {
	t.Helper()
	bundle := filepath.Join(dir, name)
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, marker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return bundle
}

func has(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestSwapBundlesExchangesThemAtomically(t *testing.T) {
	dir := t.TempDir()
	old := bundleWith(t, dir, "Hello.app", "old")
	next := bundleWith(t, filepath.Join(dir, ".stage"), "Hello.app", "new")
	if err := swapBundles(next, old); err != nil {
		t.Fatal(err)
	}
	if !has(filepath.Join(old, "new")) || !has(filepath.Join(next, "old")) {
		t.Fatal("the bundles were not swapped")
	}
	if err := swapBundles(filepath.Join(dir, "missing.app"), old); err == nil {
		t.Fatal("swapping a missing bundle succeeded")
	}
}

// The helper, this test binary started in its apply mode, waits for the app to exit, swaps the staged bundle in and removes the old one.
func TestUpdateHelperSwapsOnceTheAppExited(t *testing.T) {
	dir := t.TempDir()
	bundle := bundleWith(t, dir, "Hello.app", "old")
	stage := filepath.Join(dir, ".Hello.app.nsgo-update-1")
	staged := bundleWith(t, stage, "Hello.app", "new")
	app := exec.Command("/bin/sleep", "0.5")
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan time.Time, 1)
	go func() { app.Wait(); exited <- time.Now() }()
	helper := exec.Command(os.Args[0])
	helper.Env = append(os.Environ(), applyEnv+"=quit", applyPID+"="+strconv.Itoa(app.Process.Pid), applyBundle+"="+bundle, applyStaged+"="+staged)
	if out, err := helper.CombinedOutput(); err != nil {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	done := time.Now()
	if at := <-exited; done.Before(at) {
		t.Fatal("the helper finished before the app exited")
	}
	if !has(filepath.Join(bundle, "new")) || has(filepath.Join(bundle, "old")) {
		t.Fatal("the app's bundle is not the update")
	}
	if has(stage) {
		t.Fatal("the old bundle stayed staged")
	}
}

// An app that does not exit keeps its bundle: the helper gives up without swapping.
func TestUpdateHelperLeavesARunningApp(t *testing.T) {
	was := applyWait
	applyWait = 50 * time.Millisecond
	t.Cleanup(func() { applyWait = was })
	dir := t.TempDir()
	bundle := bundleWith(t, dir, "Hello.app", "old")
	staged := bundleWith(t, filepath.Join(dir, ".Hello.app.nsgo-update-1"), "Hello.app", "new")
	t.Setenv(applyPID, strconv.Itoa(os.Getpid()))
	t.Setenv(applyBundle, bundle)
	t.Setenv(applyStaged, staged)
	if status := applyUpdate(false); status != 1 {
		t.Fatalf("status %d", status)
	}
	if !has(filepath.Join(bundle, "old")) || !has(filepath.Join(staged, "new")) {
		t.Fatal("the helper swapped the bundles of an app still running")
	}
}

// The helper swaps and removes only an update staged beside the app, in the folder StageMacUpdate names: paths from its environment that point elsewhere are refused before anything moves.
func TestUpdateHelperRefusesAStagedPathElsewhere(t *testing.T) {
	dir := t.TempDir()
	bundle := bundleWith(t, dir, "Hello.app", "old")
	other := bundleWith(t, filepath.Join(dir, "Documents"), "Hello.app", "mine")
	t.Setenv(applyPID, "1")
	t.Setenv(applyBundle, bundle)
	t.Setenv(applyStaged, other)
	if status := applyUpdate(false); status != 2 {
		t.Fatalf("status %d, want 2", status)
	}
	if !has(filepath.Join(bundle, "old")) || !has(filepath.Join(other, "mine")) {
		t.Fatal("the helper moved or removed a bundle that was not staged beside the app")
	}
}

func TestCheckStaged(t *testing.T) {
	for _, c := range []struct {
		bundle, staged string
		ok             bool
	}{
		{"/Applications/Hello.app", "/Applications/.Hello.app.nsgo-update-123/Hello.app", true},
		{"/Applications/Hello.app", "/Applications/.Hello.app.nsgo-update-123/Other.app", false},
		{"/Applications/Hello.app", "/Users/me/.Hello.app.nsgo-update-123/Hello.app", false},
		{"/Applications/Hello.app", "/Applications/.stage/Hello.app", false},
		{"/Applications/Hello.app", "/Applications/Hello.app", false},
		{"/Applications/Hello.app", "/Applications/.Hello.app.nsgo-update-1/../../Users/Hello.app", false},
		{"/Users/me", "/Users/.me.nsgo-update-1/me", false},
		{"Hello.app", ".Hello.app.nsgo-update-1/Hello.app", false},
	} {
		if err := checkStaged(c.bundle, c.staged); (err == nil) != c.ok {
			t.Errorf("checkStaged(%q, %q) = %v, want ok %v", c.bundle, c.staged, err, c.ok)
		}
	}
}

// Start and FinishUpdate hand a pending update to the helper, the running executable, with what it swaps, the process it waits for and whether it reopens the app with its arguments, once.
func TestPendingUpdateStartsTheHelper(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "report")
	script := filepath.Join(dir, "helper")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n{ env | grep '^NSGO_UPDATE_' | sort; echo \"args=$*\"; } > \""+report+".tmp\"; mv \""+report+".tmp\" \""+report+"\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	was, wasErr := executable, executableErr
	executable, executableErr = script, nil
	t.Cleanup(func() { executable, executableErr = was, wasErr; pending.Store(nil) })
	read := func() string {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if data, err := os.ReadFile(report); err == nil {
				os.Remove(report)
				return string(data)
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("the helper did not start")
		return ""
	}
	want := func(mode, args string) string {
		return strings.Join([]string{applyEnv + "=" + mode, applyBundle + "=/Applications/Hello.app", applyPID + "=" + strconv.Itoa(os.Getpid()),
			applyStaged + "=/Applications/.Hello.app.nsgo-update-1/Hello.app", "args=" + args}, "\n") + "\n"
	}

	SetUpdate("/Applications/Hello.app", "/Applications/.Hello.app.nsgo-update-1/Hello.app")
	if !UpdatePending() {
		t.Fatal("no update pending")
	}
	if err := Start([]string{"--open", "file"}); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != want("relaunch", "--open file") {
		t.Fatalf("restart handed the helper\n%s", got)
	}
	if UpdatePending() {
		t.Fatal("the update stayed pending once handed over")
	}
	if err := FinishUpdate(); err != nil || has(report) {
		t.Fatalf("a second hand-over: %v", err)
	}

	SetUpdate("/Applications/Hello.app", "/Applications/.Hello.app.nsgo-update-1/Hello.app")
	if err := FinishUpdate(); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != want("quit", "") {
		t.Fatalf("quitting handed the helper\n%s", got)
	}
}
