//go:build unix

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const groupOwnerReady = "NSGO_TEST_GROUP_OWNER_READY"

// groupOwnerProgram ignores the signals a closed terminal or a broken output pipe sends, as Postgres does, so only a kill ends it.
const groupOwnerProgram = "trap '' PIPE HUP; sleep 600"

// TestGroupOwner is the owner the tests below kill: it starts a guarded group, as nsgo dev starts a service and nsgo test -failfast starts go test, writes the group's id to the file NSGO_TEST_GROUP_OWNER_READY names and waits on standard input.
func TestGroupOwner(t *testing.T) {
	ready := os.Getenv(groupOwnerReady)
	if ready == "" {
		t.Skip("run as an owner by the tests below")
	}
	var pgid int
	switch os.Getenv("NSGO_TEST_GROUP_OWNER") {
	case "service":
		// The killed owner removes no directory of its own, so the service runs in the test's.
		ds, err := startDevServices(t.Context(), servicesProject(filepath.Dir(ready), devServiceConfig{Name: "db", Run: groupOwnerProgram}))
		if err != nil {
			t.Fatal(err)
		}
		pgid = ds.list[0].proc.cmd.Process.Pid
	case "test":
		cmd := exec.Command("sh", "-c", groupOwnerProgram)
		prepareTestProcess(cmd)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		pgid = cmd.Process.Pid
	}
	if err := os.WriteFile(ready, []byte(strconv.Itoa(pgid)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var b [1]byte
	os.Stdin.Read(b[:])
}

func TestDevServiceStopsWhenOwnerIsKilled(t *testing.T) {
	testGroupStopsWhenOwnerIsKilled(t, "service")
}

func TestTestProcessStopsWhenOwnerIsKilled(t *testing.T) { testGroupStopsWhenOwnerIsKilled(t, "test") }

func testGroupStopsWhenOwnerIsKilled(t *testing.T, kind string) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	owner := exec.CommandContext(ctx, self, "-test.run=^TestGroupOwner$")
	owner.Env = append(os.Environ(), groupOwnerReady+"="+ready, "NSGO_TEST_GROUP_OWNER="+kind)
	owner.Stdout, owner.Stderr = os.Stdout, os.Stderr
	input, err := owner.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = owner.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		input.Close()
		owner.Process.Kill()
		<-done
	})

	var pgid int
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for pgid == 0 {
		select {
		case <-done:
			t.Fatalf("owner exited before starting its group: %v", waitErr)
		case <-tick.C:
		}
		if data, err := os.ReadFile(ready); err == nil && strings.HasSuffix(string(data), "\n") {
			pgid, _ = strconv.Atoi(strings.TrimSpace(string(data)))
		}
	}
	// Even against code without the guard, leave nothing of this test's group behind.
	t.Cleanup(func() { syscall.Kill(-pgid, syscall.SIGKILL) })
	if !processGroupAlive(pgid) {
		t.Fatalf("group %d is not running", pgid)
	}

	owner.Process.Kill()
	deadline := time.Now().Add(5 * time.Second)
	for processGroupAlive(pgid) {
		if time.Now().After(deadline) {
			t.Fatalf("process group %d outlived its killed owner", pgid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// processGroupAlive reports whether a process that has not exited is in the group pgid.
func processGroupAlive(pgid int) bool {
	if runtime.GOOS == "linux" {
		// A container's PID 1 may not promptly reap the orphaned watchdog, which kill counts.
		entries, err := os.ReadDir("/proc")
		if err == nil {
			for _, e := range entries {
				stat, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
				if err != nil {
					continue
				}
				// After the command's name: state, parent and group.
				fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
				if len(fields) > 2 && fields[0] != "Z" && fields[2] == strconv.Itoa(pgid) {
					return true
				}
			}
			return false
		}
	}
	return !errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
}
