package updatedownload

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func TestDownloadLocksPartialFileAgainstConcurrentDownload(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("js/wasm has no OS file locks")
	}
	saveHTTPGlobals(t)
	body := bytes.Repeat([]byte("locked-update-package-"), 128)
	u := updateFixture(t, "https://example.com/releases/hello-2.0.deb?token=abc", body)
	dir := privateStagingDir(t)

	started := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	calls := 0
	imageload.HTTPToFile = func(_ context.Context, _ string, _ imageload.Header, dst string, _ imageload.Progress) (*imageload.Response, error) {
		mu.Lock()
		calls++
		call := calls
		mu.Unlock()
		if call == 1 {
			close(started)
			<-release
		}
		return &imageload.Response{Status: 200}, os.WriteFile(dst, body, 0o600)
	}

	var (
		firstPath string
		firstErr  error
		wg        sync.WaitGroup
	)
	wg.Go(func() {
		firstPath, firstErr = Download(context.Background(), u, dir, nil)
	})

	<-started

	// A second concurrent download of the same update must fail immediately
	// with ErrDownloadInProgress without hitting the network or clobbering the
	// in-flight partial file.
	if _, err := Download(context.Background(), u, dir, nil); !errors.Is(err, ErrDownloadInProgress) {
		close(release)
		wg.Wait()
		t.Fatalf("second Download err = %v, want ErrDownloadInProgress", err)
	}

	close(release)
	wg.Wait()
	if firstErr != nil {
		t.Fatalf("first Download err = %v", firstErr)
	}
	defer ForgetVerified(firstPath)

	mu.Lock()
	gotCalls := calls
	mu.Unlock()
	if gotCalls != 1 {
		t.Fatalf("HTTP calls = %d, want 1", gotCalls)
	}
	if !strings.HasSuffix(filepath.Base(firstPath), ".deb") || strings.Contains(filepath.Base(firstPath), "token") {
		t.Fatalf("staged filename %q should keep .deb suffix without leaking query params", filepath.Base(firstPath))
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || entries[0].Name() != filepath.Base(firstPath) {
		t.Fatalf("dir entries after download = %v, want only %s", entries, filepath.Base(firstPath))
	}

	// Once released, a subsequent download of the same update acquires the lock cleanly.
	secondPath, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatalf("subsequent Download after lock release = %v", err)
	}
	ForgetVerified(secondPath)
}

func TestDownloadLockHelperProcess(t *testing.T) {
	partName := os.Getenv("NSGO_TEST_LOCK_PART")
	if partName == "" {
		return
	}
	unlock, err := lockPart(partName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lockPart failed: %v\n", err)
		os.Exit(2)
	}
	defer unlock()
	fmt.Println("LOCKED")
	// Hold the lock until the parent closes stdin.
	_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func TestDownloadLocksPartialFileAcrossProcesses(t *testing.T) {
	if runtime.GOOS == "js" || runtime.GOOS == "ios" || runtime.GOOS == "android" {
		t.Skip("subprocess test requires desktop OS")
	}
	saveHTTPGlobals(t)
	body := []byte("cross-process locked update payload")
	u := updateFixture(t, "https://example.com/releases/hello-2.1.AppImage", body)
	dir := privateStagingDir(t)
	_, partName, _ := partPaths(dir, u)

	// Start a separate process holding the flock/LockFileEx on partName.lock.
	cmd := exec.Command(os.Args[0], "-test.run=^TestDownloadLockHelperProcess$")
	cmd.Env = append(os.Environ(), "NSGO_TEST_LOCK_PART="+partName)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	})

	ready := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdout).ReadString('\n')
		ready <- strings.TrimSpace(line)
	}()
	select {
	case line := <-ready:
		if line != "LOCKED" {
			t.Fatalf("helper printed %q (stderr: %s), want LOCKED", line, stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for helper lock (stderr: %s)", stderr.String())
	}

	httpCalled := false
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		httpCalled = true
		return &imageload.Response{Status: 200, Body: body}, nil
	}

	if _, err := Download(context.Background(), u, dir, nil); !errors.Is(err, ErrDownloadInProgress) {
		t.Fatalf("Download while another process holds lock = %v, want ErrDownloadInProgress", err)
	}
	if httpCalled {
		t.Fatal("HTTP transport was invoked while another process held the lock")
	}

	// Release the child process and wait for it to exit cleanly.
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper process failed: %v (stderr: %s)", err, stderr.String())
	}

	// Now Download succeeds cleanly.
	path, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatalf("Download after helper exited = %v", err)
	}
	defer ForgetVerified(path)
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
		t.Fatalf("staged body mismatch: err=%v len=%d", err, len(got))
	}
}

func TestPruneOtherPartsLeavesActiveLockedDownloadAlone(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("js/wasm has no OS file locks")
	}
	saveHTTPGlobals(t)
	dir := privateStagingDir(t)

	otherUpdate := updateFixture(t, "https://example.com/releases/other-1.0.deb", []byte("other"))
	_, otherPart, otherMeta := partPaths(dir, otherUpdate)
	if err := os.WriteFile(otherPart, []byte("in-progress"), 0o600); err != nil {
		t.Fatal(err)
	}
	writePartMeta(otherMeta, partMeta{Source: otherUpdate.Download, ETag: `"v1"`})
	unlockOther, err := lockPart(otherPart)
	if err != nil {
		t.Fatal(err)
	}
	defer unlockOther()

	staleUpdate := updateFixture(t, "https://example.com/releases/stale-0.9.deb", []byte("stale"))
	_, stalePart, staleMeta := partPaths(dir, staleUpdate)
	if err := os.WriteFile(stalePart, []byte("abandoned"), 0o600); err != nil {
		t.Fatal(err)
	}
	writePartMeta(staleMeta, partMeta{Source: staleUpdate.Download})
	if err := os.WriteFile(partLockPath(stalePart), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	body := []byte("current update package")
	curUpdate := updateFixture(t, "https://example.com/releases/cur-2.0.deb", body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	path, err := Download(context.Background(), curUpdate, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)

	// Active other download's partial files stay untouched.
	if _, err := os.Stat(otherPart); err != nil {
		t.Errorf("active locked download's .part was pruned: %v", err)
	}
	if _, err := os.Stat(otherMeta); err != nil {
		t.Errorf("active locked download's .meta was pruned: %v", err)
	}
	// Stale unlocked download's partial files and lock were cleaned up.
	for _, p := range []string{stalePart, staleMeta, partLockPath(stalePart)} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("stale file %s was not pruned: %v", filepath.Base(p), err)
		}
	}
}
