//go:build darwin && !ios

package restart

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// applyEnv, set in its environment, starts the running executable as the helper that applies a staged update. What it applies comes only through a pipe the app hands it as file descriptor 3 (applyFD), never from its environment, which anyone launching the app through Launch Services can set: the helper of a request it cannot read does nothing.
const applyEnv = "NSGO_UPDATE_APPLY"

// applyFD is the helper's file descriptor of the pipe its request comes through: the first of exec.Cmd's ExtraFiles.
const applyFD = 3

// request is what the helper applies: the process it waits for, the bundles it swaps, and whether it opens the app again afterwards.
type request struct {
	relaunch       bool
	pid            int
	bundle, staged string
}

// applyWait is how long the helper waits for the app to exit before giving up, leaving the app as it is.
var applyWait = time.Minute

type stagedUpdate struct{ bundle, staged string }

var pending atomic.Pointer[stagedUpdate]

// SetUpdate has the app bundle at bundle updated from staged, a newer bundle staged beside it on its volume, once this process has exited: Start, as the app restarts, and FinishUpdate, as it quits, start the running executable again as a helper that waits for this process to exit, swaps the bundle's Contents in place while keeping the .app directory (preserving its inode for the Dock and Launch Services), removes the old Contents with the stage directory and, restarting, opens the app through Launch Services. A later call replaces the update.
func SetUpdate(bundle, staged string) { pending.Store(&stagedUpdate{bundle, staged}) }

// UpdatePending reports whether SetUpdate staged an update this process has not handed to its helper yet.
func UpdatePending() bool { return pending.Load() != nil }

func init() {
	if os.Getenv(applyEnv) != "" {
		// This process is the helper: it applies the update and exits before the app's main runs.
		os.Unsetenv(applyEnv)
		req, err := readRequest(applyFD)
		if err != nil {
			fmt.Fprintf(os.Stderr, "nsgo: update helper: %v\n", err)
			os.Exit(2)
		}
		os.Exit(applyUpdate(req))
	}
	startUpdate = startHelper
}

// readRequest reads the helper's request from fd, which must be a pipe, as the app that started it hands one: a launch that sets the helper's environment alone has none to read.
func readRequest(fd int) (request, error) {
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFIFO {
		return request{}, errors.New("no request from the app")
	}
	f := os.NewFile(uintptr(fd), "update request")
	defer f.Close()
	return parseRequest(io.LimitReader(f, 64<<10))
}

// parseRequest reads a request as writeRequest writes it: its mode, the process ID and the two bundles, a line each.
func parseRequest(r io.Reader) (request, error) {
	var lines []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return request{}, err
	}
	if len(lines) != 4 || lines[0] != "quit" && lines[0] != "relaunch" {
		return request{}, errors.New("a malformed request")
	}
	pid, err := strconv.Atoi(lines[1])
	if err != nil {
		return request{}, errors.New("a malformed request")
	}
	return request{relaunch: lines[0] == "relaunch", pid: pid, bundle: lines[2], staged: lines[3]}, nil
}

// writeRequest writes req as parseRequest reads it.
func writeRequest(w io.Writer, req request) error {
	mode := "quit"
	if req.relaunch {
		mode = "relaunch"
	}
	if strings.ContainsAny(req.bundle+req.staged, "\n\r") {
		return errors.New("restart: a bundle path holds a line break")
	}
	_, err := fmt.Fprintf(w, "%s\n%d\n%s\n%s\n", mode, req.pid, req.bundle, req.staged)
	return err
}

// startHelper starts the running executable as the helper of a pending update, the same code that staged it, which waits for this process to exit, and hands it the request through a pipe.
func startHelper(args []string, relaunch bool) (bool, error) {
	u := pending.Swap(nil)
	if u == nil {
		return false, nil
	}
	if executableErr != nil {
		return true, executableErr
	}
	r, w, err := os.Pipe()
	if err != nil {
		return true, err
	}
	defer r.Close()
	// The request is far smaller than a pipe's buffer, so it is written whole before the helper starts.
	err = writeRequest(w, request{relaunch: relaunch, pid: os.Getpid(), bundle: u.bundle, staged: u.staged})
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return true, err
	}
	cmd := exec.Command(executable, args...)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "NSGO_UPDATE_")
	}), applyEnv+"=1")
	cmd.ExtraFiles = []*os.File{r}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return true, cmd.Start()
}

// applyUpdate is the helper's work: once the app has exited, it checks the staged bundle again (verifyStaged), swaps it into the app's place, removes the old one and, with relaunch, opens the app again, the old one if the swap failed. It returns the process's exit status.
func applyUpdate(req request) int {
	relaunch, pid, bundle, staged := req.relaunch, req.pid, req.bundle, req.staged
	if pid <= 0 || bundle == "" || staged == "" {
		fmt.Fprintln(os.Stderr, "nsgo: update helper: nothing to apply")
		return 2
	}
	if err := checkStaged(bundle, staged); err != nil {
		fmt.Fprintf(os.Stderr, "nsgo: update helper: %v\n", err)
		return 2
	}
	if !waitForExit(pid, applyWait) {
		fmt.Fprintf(os.Stderr, "nsgo: update helper: the app (process %d) did not exit; the update stays staged\n", pid)
		return 1
	}
	// The stage waited, maybe for hours, until the app quit: it is verified again, as it is now, before it replaces the app.
	err := verifyStaged(bundle, staged)
	if err == nil {
		err = swapBundles(staged, bundle)
	}
	if err == nil {
		// The old bundle now lies where the new one was staged.
		os.RemoveAll(filepath.Dir(staged))
	} else {
		fmt.Fprintf(os.Stderr, "nsgo: update helper: %v\n", err)
	}
	if relaunch {
		program := openBundle(bundle, os.Args[1:])
		if rerr := exec.Command(program[0], program[1:]...).Run(); rerr != nil {
			fmt.Fprintf(os.Stderr, "nsgo: update helper: reopening %s: %v\n", bundle, rerr)
			err = errors.Join(err, rerr)
		}
	}
	if err != nil {
		return 1
	}
	return 0
}

// checkStaged reports whether staged is where updates.StageMacUpdate stages bundle's replacement: a bundle of the same name in a hidden .<bundle>.nsgo-update-* folder beside it (updates.stagingPrefix). The helper swaps the two and removes that folder, so it touches nothing else.
func checkStaged(bundle, staged string) error {
	bundle, staged = filepath.Clean(bundle), filepath.Clean(staged)
	stage := filepath.Dir(staged)
	name := filepath.Base(bundle)
	if !filepath.IsAbs(bundle) || filepath.Ext(name) != ".app" || filepath.Base(staged) != name ||
		filepath.Dir(stage) != filepath.Dir(bundle) || !strings.HasPrefix(filepath.Base(stage), "."+name+".nsgo-update-") {
		return fmt.Errorf("%s is not an update staged beside %s", staged, bundle)
	}
	return nil
}

// verifyStaged reports whether staged may still replace bundle: its code signature verifies, deeply and strictly, against a certificate Apple issued to bundle's team when bundle names one, and it has bundle's bundle ID, as updates.StageMacUpdate checked as it staged it. The helper checks this itself, as it runs in the app's name: what was staged could have been changed since, and the helper trusts only the bundle in the app's place.
func verifyStaged(bundle, staged string) error {
	team, err := teamOf(bundle)
	if err != nil {
		return err
	}
	args := []string{"--verify", "--deep", "--strict"}
	if team != "" {
		if len(team) != 10 || strings.ContainsFunc(team, func(r rune) bool { return (r < 'A' || r > 'Z') && (r < '0' || r > '9') }) {
			return fmt.Errorf("%q is not a Team ID", team)
		}
		args = append(args, "--test-requirement", `=anchor apple generic and certificate leaf[subject.OU] = "`+team+`"`)
	}
	if out, err := exec.Command("/usr/bin/codesign", append(args, staged)...).CombinedOutput(); err != nil {
		return fmt.Errorf("the staged update's code signature: %w: %s", err, strings.TrimSpace(string(out)))
	}
	want, err := bundleID(bundle)
	if err != nil {
		return err
	}
	if got, err := bundleID(staged); err != nil || got != want {
		return fmt.Errorf("the staged update's bundle ID %q is not the app's %q", got, want)
	}
	return nil
}

// teamOf is the Team ID bundle's code signature names, "" for an ad hoc one.
func teamOf(bundle string) (string, error) {
	out, err := exec.Command("/usr/bin/codesign", "--display", "--verbose=2", bundle).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("reading %s's signature: %w: %s", filepath.Base(bundle), err, strings.TrimSpace(string(out)))
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if team, ok := strings.CutPrefix(strings.TrimSpace(line), "TeamIdentifier="); ok && team != "not set" {
			return team, nil
		}
	}
	return "", nil
}

// bundleID is bundle's CFBundleIdentifier.
func bundleID(bundle string) (string, error) {
	plist := filepath.Join(bundle, "Contents", "Info.plist")
	out, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", plist).Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return "", fmt.Errorf("%s has no CFBundleIdentifier", plist)
	}
	return strings.TrimSpace(string(out)), nil
}

// waitForExit waits until process pid has exited, at most wait, and reports whether it has.
func waitForExit(pid int, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		if err := unix.Kill(pid, 0); errors.Is(err, unix.ESRCH) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// swapBundles swaps a's top-level entries (typically Contents) into b in place
// while keeping the outer .app directory (and its inode for pinned Dock tiles
// and Launch Services), using renamex_np(RENAME_SWAP) on APFS/HFS+ with safe
// rollback on failure.
func swapBundles(a, b string) error {
	return swapBundleContents(a, b)
}
