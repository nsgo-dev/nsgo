//go:build darwin && !ios

package restart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// signedApp makes dir/Hello.app, an ad hoc signed app whose bundle ID is id holding a file named marker, as updates' tests make one.
func signedApp(t *testing.T, dir, id, marker string) string {
	t.Helper()
	bundle := filepath.Join(dir, "Hello.app")
	exe := filepath.Join(bundle, "Contents", "MacOS", "Hello")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, program, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>Hello</string>
	<key>CFBundleIdentifier</key><string>%s</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleVersion</key><string>1</string>
</dict>
</plist>
`, id)
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(bundle, "Contents", "Resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Resources", marker), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("codesign", "--force", "--sign", "-", bundle).CombinedOutput(); err != nil {
		t.Fatalf("codesign: %v\n%s", err, out)
	}
	return bundle
}

// marked reports whether bundle holds the file marker signedApp made.
func marked(bundle, marker string) bool {
	return has(filepath.Join(bundle, "Contents", "Resources", marker))
}

// startApply starts this test binary as the helper, handing it req through a pipe as startHelper does.
func startApply(t *testing.T, req request) *exec.Cmd {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	if err := writeRequest(w, req); err != nil {
		t.Fatal(err)
	}
	w.Close()
	helper := exec.Command(os.Args[0])
	helper.Env = append(os.Environ(), applyEnv+"=1")
	helper.ExtraFiles = []*os.File{r}
	return helper
}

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
	before, err := os.Stat(old)
	if err != nil {
		t.Fatal(err)
	}
	beforeIno := before.Sys().(*syscall.Stat_t).Ino
	next := bundleWith(t, filepath.Join(dir, ".stage"), "Hello.app", "new")
	if err := swapBundles(next, old); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(old)
	if err != nil {
		t.Fatal(err)
	}
	if afterIno := after.Sys().(*syscall.Stat_t).Ino; afterIno != beforeIno {
		t.Fatalf(".app directory inode changed from %d to %d", beforeIno, afterIno)
	}
	if !has(filepath.Join(old, "new")) || !has(filepath.Join(next, "old")) {
		t.Fatal("the bundles were not swapped")
	}
	if err := swapBundles(filepath.Join(dir, "missing.app"), old); err == nil {
		t.Fatal("swapping a missing bundle succeeded")
	}
}

// The helper, this test binary started in its apply mode, waits for the app to exit, swaps the staged bundle's Contents in place while keeping the .app directory, and removes the old one.
func TestUpdateHelperSwapsOnceTheAppExited(t *testing.T) {
	dir := t.TempDir()
	bundle := signedApp(t, dir, "dev.nsgo.hello", "old")
	before, err := os.Stat(bundle)
	if err != nil {
		t.Fatal(err)
	}
	beforeIno := before.Sys().(*syscall.Stat_t).Ino
	stage := filepath.Join(dir, ".Hello.app.nsgo-update-1")
	staged := signedApp(t, stage, "dev.nsgo.hello", "new")
	app := exec.Command("/bin/sleep", "0.5")
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan time.Time, 1)
	go func() { app.Wait(); exited <- time.Now() }()
	helper := startApply(t, request{pid: app.Process.Pid, bundle: bundle, staged: staged})
	if out, err := helper.CombinedOutput(); err != nil {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	done := time.Now()
	if at := <-exited; done.Before(at) {
		t.Fatal("the helper finished before the app exited")
	}
	after, err := os.Stat(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if afterIno := after.Sys().(*syscall.Stat_t).Ino; afterIno != beforeIno {
		t.Fatalf(".app directory inode changed from %d to %d", beforeIno, afterIno)
	}
	entries, err := os.ReadDir(bundle)
	if err != nil || len(entries) != 1 || entries[0].Name() != "Contents" {
		t.Fatalf("bundle entries = %v, %v; want only [Contents]", entries, err)
	}
	if !marked(bundle, "new") || marked(bundle, "old") {
		t.Fatal("the app's bundle is not the update")
	}
	if has(stage) {
		t.Fatal("the old bundle stayed staged")
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", bundle).CombinedOutput(); err != nil {
		t.Fatalf("codesign verify after Contents swap: %v\n%s", err, out)
	}
}

// A helper started with its environment alone, as a launch through Launch Services could start one, has no request from the app and does nothing.
func TestUpdateHelperRefusesARequestFromItsEnvironment(t *testing.T) {
	dir := t.TempDir()
	bundle := signedApp(t, dir, "dev.nsgo.hello", "old")
	staged := signedApp(t, filepath.Join(dir, ".Hello.app.nsgo-update-1"), "dev.nsgo.hello", "new")
	helper := exec.Command(os.Args[0])
	helper.Env = append(os.Environ(), applyEnv+"=quit", "NSGO_UPDATE_PID=1", "NSGO_UPDATE_BUNDLE="+bundle, "NSGO_UPDATE_STAGED="+staged)
	out, err := helper.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !strings.Contains(string(out), "no request") {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	if !marked(bundle, "old") || !marked(staged, "new") {
		t.Fatal("the helper swapped bundles no request named")
	}
}

// The helper verifies the stage again once the app exited: a staged bundle changed since, or of another app, is not swapped in, and a restart reopens the app as it was.
func TestUpdateHelperVerifiesTheStageAgain(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, staged string)
	}{
		{"changed", func(t *testing.T, staged string) {
			if err := os.WriteFile(filepath.Join(staged, "Contents", "MacOS", "Hello"), []byte("#!/bin/sh\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"another app", func(t *testing.T, staged string) {
			os.RemoveAll(staged)
			signedApp(t, filepath.Dir(staged), "dev.example.other", "new")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			bundle := signedApp(t, dir, "dev.nsgo.hello", "old")
			staged := signedApp(t, filepath.Join(dir, ".Hello.app.nsgo-update-1"), "dev.nsgo.hello", "new")
			tc.change(t, staged)
			if status := applyUpdate(request{pid: 999999, bundle: bundle, staged: staged}); status != 1 {
				t.Fatalf("status %d, want 1", status)
			}
			if !marked(bundle, "old") || !marked(staged, "new") {
				t.Fatal("the helper swapped in a stage that no longer verifies")
			}
		})
	}
}

func TestRequestRoundTrips(t *testing.T) {
	var b strings.Builder
	want := request{relaunch: true, pid: 42, bundle: "/Applications/Hello.app", staged: "/Applications/.Hello.app.nsgo-update-1/Hello.app"}
	if err := writeRequest(&b, want); err != nil {
		t.Fatal(err)
	}
	if got, err := parseRequest(strings.NewReader(b.String())); err != nil || got != want {
		t.Fatalf("parseRequest = %+v, %v", got, err)
	}
	for _, bad := range []string{"", "quit\n1\n/a.app\n", "install\n1\n/a.app\n/b.app\n", "quit\nx\n/a.app\n/b.app\n", "quit\n1\n/a.app\n/b.app\nmore\n"} {
		if _, err := parseRequest(strings.NewReader(bad)); err == nil {
			t.Errorf("parseRequest(%q) succeeded", bad)
		}
	}
	if err := writeRequest(&b, request{pid: 1, bundle: "/a\n.app", staged: "/b.app"}); err == nil {
		t.Error("a path with a line break was written")
	}
	// A descriptor that is not a pipe is no request.
	f, err := os.CreateTemp(t.TempDir(), "request")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := readRequest(int(f.Fd())); err == nil {
		t.Error("a request was read from a file")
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
	if status := applyUpdate(request{pid: os.Getpid(), bundle: bundle, staged: staged}); status != 1 {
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
	if status := applyUpdate(request{pid: 1, bundle: bundle, staged: other}); status != 2 {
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
	if err := os.WriteFile(script, []byte("#!/bin/sh\n{ env | grep '^NSGO_UPDATE_' | sort; cat <&3; echo \"args=$*\"; } > \""+report+".tmp\"; mv \""+report+".tmp\" \""+report+"\"\n"), 0o755); err != nil {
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
		return strings.Join([]string{applyEnv + "=1", mode, strconv.Itoa(os.Getpid()), "/Applications/Hello.app",
			"/Applications/.Hello.app.nsgo-update-1/Hello.app", "args=" + args}, "\n") + "\n"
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
