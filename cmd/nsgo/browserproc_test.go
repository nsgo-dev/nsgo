//go:build darwin || linux || windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const browserOwnerReady = "NSGO_TEST_BROWSER_OWNER_READY"

type browserOwnerSnapshot struct {
	Profile string
	PIDs    []int
}

func TestBrowserStopsWhenOwnerIsKilled(t *testing.T) {
	if ready := os.Getenv(browserOwnerReady); ready != "" {
		b, err := startBrowser(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer b.close()
		raw, err := b.call("", "SystemInfo.getProcessInfo", nil)
		if err != nil {
			t.Fatal(err)
		}
		var processes struct {
			ProcessInfo []struct {
				ID   int
				Type string
			}
		}
		if err := json.Unmarshal(raw, &processes); err != nil {
			t.Fatal(err)
		}
		snapshot := browserOwnerSnapshot{Profile: b.profile}
		browser := false
		for _, p := range processes.ProcessInfo {
			browser = browser || p.Type == "browser"
			snapshot.PIDs = append(snapshot.PIDs, p.ID)
		}
		if !browser || len(snapshot.PIDs) < 2 {
			t.Fatalf("expected a browser with helpers, got %s", raw)
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ready, data, 0o600); err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, os.Stdin)
		return
	}

	if _, err := findBrowser(); err != nil {
		t.Skip(err)
	}
	ready := filepath.Join(t.TempDir(), "ready.json")
	owner := startBrowserOwner(t, ready)
	var snapshot browserOwnerSnapshot
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		return err == nil && json.Unmarshal(data, &snapshot) == nil
	})
	t.Cleanup(func() {
		if err := removeBrowserProfile(snapshot.Profile); err != nil {
			t.Errorf("removing %s: %v", snapshot.Profile, err)
		}
	})
	for _, pid := range browserProfileHolders(t, snapshot.Profile) {
		if pid != owner.cmd.Process.Pid && !slices.Contains(snapshot.PIDs, pid) {
			snapshot.PIDs = append(snapshot.PIDs, pid)
		}
	}
	owner.kill(t)
	if alive := waitForBrowserProfileExit(t.Context(), snapshot.PIDs, snapshot.Profile); len(alive) != 0 {
		described := describeBrowserProcesses(alive)
		for _, pid := range alive {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Kill()
				_ = p.Release()
			}
		}
		t.Fatalf("processes %v survived their owner for %s", described, snapshot.Profile)
	}
}

func TestBrowserStartupStopsWhenOwnerIsKilled(t *testing.T) {
	// This stand-in starts a child but never publishes a DevTools port.
	// Kill the owner while it is still waiting, before CDP can help.
	fakeBrowser(t, `sleep 12 &
printf '%s %s\n' "$$" "$!" > "$NSGO_TEST_BROWSER_OWNER_READY"
wait
`)
	ready := filepath.Join(t.TempDir(), "ready")
	owner := startBrowserOwner(t, ready)
	pids := make([]int, 2)
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		_, err = fmt.Sscan(string(data), &pids[0], &pids[1])
		return err == nil
	})
	for _, pid := range pids {
		if pid <= 0 || !browserProcessRunning(pid) {
			t.Fatalf("startup process %d is not running", pid)
		}
	}
	profile, err := os.ReadFile(os.Getenv("NSGO_TEST_BROWSER_PROFILE"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = removeBrowserProfile(string(profile)) })
	owner.kill(t)
	if alive := waitForBrowserProfileExit(t.Context(), pids, string(profile)); len(alive) != 0 {
		t.Fatalf("startup processes %v survived their owner for %s", describeBrowserProcesses(alive), profile)
	}
}

type browserTestOwner struct {
	cmd     *exec.Cmd
	done    chan struct{}
	waitErr error
}

func startBrowserOwner(t *testing.T, ready string) *browserTestOwner {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestBrowserStopsWhenOwnerIsKilled$")
	cmd.Env = append(os.Environ(), browserOwnerReady+"="+ready)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	owner := &browserTestOwner{cmd: cmd, done: make(chan struct{})}
	go func() {
		owner.waitErr = cmd.Wait()
		close(owner.done)
	}()
	t.Cleanup(func() {
		input.Close()
		<-owner.done
	})
	return owner
}

func waitForBrowserOwner(t *testing.T, owner *browserTestOwner, ready func() bool) {
	t.Helper()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for !ready() {
		select {
		case <-owner.done:
			t.Fatalf("browser owner exited before readiness: %v", owner.waitErr)
		case <-tick.C:
		}
	}
}

func (owner *browserTestOwner) kill(t *testing.T) {
	t.Helper()
	if err := owner.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-owner.done
	if _, ok := errors.AsType[*exec.ExitError](owner.waitErr); !ok {
		t.Fatalf("killed browser owner exited with %v, want a process failure", owner.waitErr)
	}
}

func browserProfileHolders(t *testing.T, profile string) []int {
	t.Helper()
	switch runtime.GOOS {
	case "darwin":
		// Crashpad self-detaches and is not reported by CDP. It inherits
		// stderr, so include holders of this browser's private log.
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-t", "--", filepath.Join(profile, "browser.log")).Output()
		if err != nil {
			t.Fatalf("finding processes using this browser's log: %v", err)
		}
		var pids []int
		for word := range strings.FieldsSeq(string(out)) {
			pid, err := strconv.Atoi(word)
			if err != nil || pid <= 0 {
				t.Fatalf("invalid PID in log owners: %q", word)
			}
			pids = append(pids, pid)
		}
		return pids
	case "linux":
		// Crashpad self-detaches, and zygotes or other helpers may not be
		// reported by CDP. Include every process holding an open FD or cwd
		// under the browser profile.
		pids, err := linuxProfileHolders(profile)
		if err != nil {
			t.Fatalf("finding processes using browser profile %s: %v", profile, err)
		}
		return pids
	default:
		return nil
	}
}

func linuxProfileHolders(profile string) ([]int, error) {
	cleaned := filepath.Clean(profile)
	resolved := cleaned
	if r, err := filepath.EvalSymlinks(cleaned); err == nil {
		resolved = filepath.Clean(r)
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	self := os.Getpid()
	var pids []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 || pid == self {
			continue
		}
		if linuxProcessHoldsProfile(entry.Name(), cleaned, resolved) {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

func linuxProcessHoldsProfile(pidName, profile, resolved string) bool {
	matches := func(target string) bool {
		return pathInBrowserProfile(target, profile) || (resolved != profile && pathInBrowserProfile(target, resolved))
	}
	if cwd, err := os.Readlink(filepath.Join("/proc", pidName, "cwd")); err == nil && matches(cwd) {
		return true
	}
	fds, err := os.ReadDir(filepath.Join("/proc", pidName, "fd"))
	if err != nil {
		return false
	}
	for _, fd := range fds {
		if target, err := os.Readlink(filepath.Join("/proc", pidName, "fd", fd.Name())); err == nil && matches(target) {
			return true
		}
	}
	return false
}

func pathInBrowserProfile(target, profile string) bool {
	if profile == "" {
		return false
	}
	return target == profile || target == profile+" (deleted)" || strings.HasPrefix(target, profile+"/")
}

func waitForBrowserExit(ctx context.Context, pids []int) []int {
	return waitForBrowserProfileExit(ctx, pids, "")
}

func waitForBrowserProfileExit(ctx context.Context, pids []int, profile string) []int {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		var alive []int
		for _, pid := range pids {
			if browserProcessRunning(pid) {
				alive = append(alive, pid)
			}
		}
		if runtime.GOOS == "linux" && profile != "" {
			if holders, err := linuxProfileHolders(profile); err == nil {
				for _, pid := range holders {
					if browserProcessRunning(pid) && !slices.Contains(alive, pid) {
						alive = append(alive, pid)
					}
				}
			}
		}
		if len(alive) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return alive
		case <-tick.C:
		}
	}
}

func browserProcessRunning(pid int) bool {
	if runtime.GOOS == "linux" {
		// A container's PID 1 may not promptly reap orphaned workers.
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err == nil {
			_, status, _ := strings.Cut(string(stat[strings.LastIndexByte(string(stat), ')')+1:]), " ")
			return !strings.HasPrefix(status, "Z ")
		}
	}
	return processAlive(pid)
}

func describeBrowserProcesses(pids []int) []string {
	out := make([]string, len(pids))
	for i, pid := range pids {
		out[i] = describeBrowserProcess(pid)
	}
	return out
}

func describeBrowserProcess(pid int) string {
	switch runtime.GOOS {
	case "linux":
		dir := "/proc/" + strconv.Itoa(pid)
		cmdline, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		comm, _ := os.ReadFile(filepath.Join(dir, "comm"))
		return formatBrowserProcessName(pid, cmdline, string(comm))
	case "darwin":
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if out, err := exec.CommandContext(ctx, "/bin/ps", "-o", "comm=", "-p", strconv.Itoa(pid)).Output(); err == nil {
			if name := filepath.Base(strings.TrimSpace(string(out))); name != "" && name != "." {
				return fmt.Sprintf("%d (%s)", pid, name)
			}
		}
	}
	return strconv.Itoa(pid)
}

func formatBrowserProcessName(pid int, cmdline []byte, comm string) string {
	args := strings.Split(string(cmdline), "\x00")
	if len(args) > 0 && args[0] != "" {
		parts := []string{filepath.Base(args[0])}
		for _, arg := range args[1:] {
			if arg == browserWatchdogCommand ||
				strings.HasPrefix(arg, "--type=") ||
				strings.HasPrefix(arg, "--utility-sub-type=") {
				parts = append(parts, arg)
			}
		}
		return fmt.Sprintf("%d (%s)", pid, strings.Join(parts, " "))
	}
	if name := strings.TrimSpace(comm); name != "" {
		return fmt.Sprintf("%d (%s)", pid, name)
	}
	return strconv.Itoa(pid)
}

func removeBrowserProfile(path string) error {
	if path == "" {
		return nil
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		err := os.RemoveAll(path)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestPathInBrowserProfile(t *testing.T) {
	profile := "/tmp/nsgo-browser-123"
	cases := []struct {
		target string
		want   bool
	}{
		{profile, true},
		{profile + " (deleted)", true},
		{profile + "/browser.log", true},
		{profile + "/Default/History-journal (deleted)", true},
		{"/tmp/nsgo-browser-1234/browser.log", false},
		{"pipe:[12345]", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := pathInBrowserProfile(tc.target, profile); got != tc.want {
			t.Errorf("pathInBrowserProfile(%q, %q) = %v, want %v", tc.target, profile, got, tc.want)
		}
	}
}

func TestFormatBrowserProcessName(t *testing.T) {
	cases := []struct {
		name    string
		cmdline string
		comm    string
		want    string
	}{
		{
			name:    "crashpad",
			cmdline: "/opt/chrome-for-testing/chrome_crashpad_handler\x00--monitor-self\x00",
			comm:    "chrome_crashpad\n",
			want:    "42 (chrome_crashpad_handler)",
		},
		{
			name:    "zygote",
			cmdline: "/opt/chrome-for-testing/chrome\x00--type=zygote\x00--no-sandbox\x00",
			comm:    "chrome\n",
			want:    "42 (chrome --type=zygote)",
		},
		{
			name:    "utility",
			cmdline: "/opt/chrome-for-testing/chrome\x00--type=utility\x00--utility-sub-type=storage.mojom.StorageService\x00",
			comm:    "chrome\n",
			want:    "42 (chrome --type=utility --utility-sub-type=storage.mojom.StorageService)",
		},
		{
			name:    "watchdog",
			cmdline: "/tmp/nsgo.test\x00--nsgo-browser-watchdog\x00/usr/bin/google-chrome\x00",
			comm:    "nsgo.test\n",
			want:    "42 (nsgo.test --nsgo-browser-watchdog)",
		},
		{
			name: "comm fallback",
			comm: "chrome_crashpad\n",
			want: "42 (chrome_crashpad)",
		},
		{
			name: "pid fallback",
			want: "42",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatBrowserProcessName(42, []byte(tc.cmdline), tc.comm); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLinuxBrowserProfileHoldersAndSurvivorDetection(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux /proc holder scan")
	}
	profile := t.TempDir()
	defaultDir := filepath.Join(profile, "Default")
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		t.Fatal(err)
	}
	heldFile, err := os.Create(filepath.Join(defaultDir, "held"))
	if err != nil {
		t.Fatal(err)
	}
	fdCmd := exec.Command("sleep", "30")
	fdCmd.ExtraFiles = []*os.File{heldFile}
	if err := fdCmd.Start(); err != nil {
		heldFile.Close()
		t.Fatal(err)
	}
	heldFile.Close()
	t.Cleanup(func() {
		if fdCmd.Process != nil {
			_ = fdCmd.Process.Kill()
			_ = fdCmd.Wait()
		}
	})

	cwdCmd := exec.Command("sleep", "30")
	cwdCmd.Dir = defaultDir
	if err := cwdCmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cwdCmd.Process != nil {
			_ = cwdCmd.Process.Kill()
			_ = cwdCmd.Wait()
		}
	})

	fdPID, cwdPID := fdCmd.Process.Pid, cwdCmd.Process.Pid
	holders, err := linuxProfileHolders(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(holders, fdPID) {
		t.Fatalf("linuxProfileHolders(%s) = %v, missing FD holder %d", profile, holders, fdPID)
	}
	if !slices.Contains(holders, cwdPID) {
		t.Fatalf("linuxProfileHolders(%s) = %v, missing cwd holder %d", profile, holders, cwdPID)
	}
	if slices.Contains(holders, os.Getpid()) {
		t.Fatalf("linuxProfileHolders(%s) unexpectedly included test process %d", profile, os.Getpid())
	}

	// Unlisted helpers holding the profile must be caught as survivors and named.
	shortCtx, cancel := context.WithTimeout(t.Context(), 120*time.Millisecond)
	defer cancel()
	alive := waitForBrowserProfileExit(shortCtx, nil, profile)
	if !slices.Contains(alive, fdPID) || !slices.Contains(alive, cwdPID) {
		t.Fatalf("waitForBrowserProfileExit missed profile holders: got %v, want %d and %d", alive, fdPID, cwdPID)
	}
	for _, pid := range []int{fdPID, cwdPID} {
		desc := describeBrowserProcess(pid)
		if !strings.Contains(desc, "sleep") {
			t.Errorf("describeBrowserProcess(%d) = %q, want it to name sleep", pid, desc)
		}
	}

	_ = fdCmd.Process.Kill()
	_ = fdCmd.Wait()
	_ = cwdCmd.Process.Kill()
	_ = cwdCmd.Wait()

	if alive := waitForBrowserProfileExit(t.Context(), []int{fdPID, cwdPID}, profile); len(alive) != 0 {
		t.Fatalf("expected stopped helpers to clear, got %v", alive)
	}
	if err := removeBrowserProfile(profile); err != nil {
		t.Fatalf("removeBrowserProfile(%s): %v", profile, err)
	}
}
