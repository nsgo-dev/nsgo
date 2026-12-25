//go:build darwin && !ios

package nsgotest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const headlessAllocsMark = "NSGO_HEADLESS_ALLOCS_MARK"

// setupSink keeps the slow setup's allocation on the heap.
var setupSink []byte

// In the child process TestHeadlessSetupDoesNotAllocateWhileTestsRun starts, init hands the process to MainFunc, which never returns, before TestMain: TestMain is shared with platforms that have no headless run loop.
func init() {
	mark := os.Getenv(headlessAllocsMark)
	if mark == "" {
		return
	}
	// Stretch the setup so it would land in the tests' first moments if it ran beside them. The real setup runs last, and the park is not delayed: a goroutine that blocks or is preempted can resume on another P, where purego has no call frame cached in its sync.Pool, and the park's call would then allocate one.
	prepare := prepareMainLoop
	prepareMainLoop = func() func() {
		time.Sleep(20 * time.Millisecond)
		setupSink = make([]byte, 64)
		return prepare()
	}
	MainFunc(func() int {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for start := time.Now(); time.Since(start) < 200*time.Millisecond; {
		}
		runtime.ReadMemStats(&after)
		if err := os.WriteFile(mark, []byte(strconv.FormatUint(after.Mallocs-before.Mallocs, 10)), 0o600); err != nil {
			return 1
		}
		return 0
	})
}

// testing.AllocsPerRun counts the whole process's allocations, so the headless host finishes the main run loop's setup before the tests start, and parks in it without allocating (#5991). The test runs itself again with a slowed setup, and reads how many allocations that process made while its tests' first 200 ms spun without allocating.
func TestHeadlessSetupDoesNotAllocateWhileTestsRun(t *testing.T) {
	if onTarget() {
		t.Skip("this test exercises the headless host")
	}
	mark := filepath.Join(t.TempDir(), "mallocs")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "NSGO_TEST_TARGET=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, headlessAllocsMark+"="+mark)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the process ended with %v:\n%s", err, out)
	}
	got, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "0" {
		t.Fatalf("the process allocated %s times while the tests started, want 0", got)
	}
}
