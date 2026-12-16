//go:build darwin && !ios

package restart

import (
	"errors"
	"fmt"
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

// The environment of the helper that applies a staged update: applyEnv is "relaunch" to open the app again afterwards, else "quit", applyPID the process it waits for, and applyBundle and applyStaged the bundles it swaps.
const (
	applyEnv    = "NSGO_UPDATE_APPLY"
	applyPID    = "NSGO_UPDATE_PID"
	applyBundle = "NSGO_UPDATE_BUNDLE"
	applyStaged = "NSGO_UPDATE_STAGED"
)

// applyWait is how long the helper waits for the app to exit before giving up, leaving the app as it is.
var applyWait = time.Minute

type stagedUpdate struct{ bundle, staged string }

var pending atomic.Pointer[stagedUpdate]

// SetUpdate has the app bundle at bundle replaced with staged, a newer bundle staged beside it on its volume, once this process has exited: Start, as the app restarts, and FinishUpdate, as it quits, start the running executable again as a helper that waits for this process to exit, swaps the two bundles atomically (renamex_np with RENAME_SWAP), removes the old one and, restarting, opens the app through Launch Services. A later call replaces the update.
func SetUpdate(bundle, staged string) { pending.Store(&stagedUpdate{bundle, staged}) }

// UpdatePending reports whether SetUpdate staged an update this process has not handed to its helper yet.
func UpdatePending() bool { return pending.Load() != nil }

func init() {
	if mode := os.Getenv(applyEnv); mode != "" {
		// This process is the helper: it applies the update and exits before the app's main runs.
		os.Exit(applyUpdate(mode == "relaunch"))
	}
	startUpdate = startHelper
}

// startHelper starts the running executable as the helper of a pending update, the same code that staged it, which waits for this process to exit.
func startHelper(args []string, relaunch bool) (bool, error) {
	u := pending.Swap(nil)
	if u == nil {
		return false, nil
	}
	if executableErr != nil {
		return true, executableErr
	}
	mode := "quit"
	if relaunch {
		mode = "relaunch"
	}
	cmd := exec.Command(executable, args...)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "NSGO_UPDATE_")
	}), applyEnv+"="+mode, applyPID+"="+strconv.Itoa(os.Getpid()), applyBundle+"="+u.bundle, applyStaged+"="+u.staged)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return true, cmd.Start()
}

// applyUpdate is the helper's work: once the app has exited, it swaps the staged bundle into the app's place, removes the old one and, with relaunch, opens the app again, the old one if the swap failed. It returns the process's exit status.
func applyUpdate(relaunch bool) int {
	pid, _ := strconv.Atoi(os.Getenv(applyPID))
	bundle, staged := os.Getenv(applyBundle), os.Getenv(applyStaged)
	for _, key := range []string{applyEnv, applyPID, applyBundle, applyStaged} {
		os.Unsetenv(key)
	}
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
	err := swapBundles(staged, bundle)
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

// checkStaged reports whether staged is where updates.StageMacUpdate stages bundle's replacement: a bundle of the same name in a hidden .<bundle>.nsgo-update-* folder beside it (updates.stagingPrefix). The helper swaps the two and removes that folder, and it learns both paths from its environment, so it touches nothing else.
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

// swapBundles exchanges the folders at a and b atomically, as renamex_np's RENAME_SWAP does on APFS and HFS+, so the app's path never lacks a whole bundle.
func swapBundles(a, b string) error {
	if err := unix.RenamexNp(a, b, unix.RENAME_SWAP); err != nil {
		return fmt.Errorf("swapping %s into %s: %w", a, b, err)
	}
	return nil
}
