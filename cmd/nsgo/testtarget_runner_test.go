package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestTargetTestDiscoveryUsesProjectAndGoFlagTags(t *testing.T) {
	p := &project{Dir: t.TempDir()}
	p.Build.Tags = []string{"project", "shared"}
	// nsgo test -tags adds its own (#4728).
	p.testTags = []string{"fixture"}
	calls := 0
	ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		if cmd.name != "go" || cmd.dir != p.Dir || !slices.Contains(cmd.env, "GOOS=android") ||
			!slices.Contains(cmd.env, "GOARCH=arm64") || !slices.Contains(cmd.env, "CGO_ENABLED=0") {
			t.Fatalf("discovery ran %s %q in %s", cmd.name, cmd.args, cmd.dir)
		}
		calls++
		switch calls {
		case 1:
			if !slices.Equal(cmd.args, []string{"env", "GOFLAGS"}) {
				t.Fatalf("first command args = %q, want env GOFLAGS", cmd.args)
			}
			return []byte("-tags=env,shared -mod=readonly\n"), nil
		case 2:
			want := []string{"list", "-tags", "env,shared,project,fixture,nsgotest", "-json", "."}
			if !slices.Equal(cmd.args, want) {
				t.Fatalf("go list args = %q, want %q", cmd.args, want)
			}
			return []byte("fixture list result"), nil
		default:
			t.Fatalf("unexpected %s %q", cmd.name, cmd.args)
			return nil, nil
		}
	})
	out, err := goListFor(ctx, p, "android", "-json")
	if err != nil || string(out) != "fixture list result" || calls != 2 {
		t.Fatalf("goListFor returned %q, %v after %d commands", out, err, calls)
	}
}

func TestTargetTestsRejectExtraPackagesBeforeStartingGo(t *testing.T) {
	ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		t.Fatalf("invalid package args started %s %q", cmd.name, cmd.args)
		return nil, nil
	})
	p := &project{Dir: t.TempDir()}
	err := runTests(ctx, p, testOptions{target: "android", args: []string{"-count=2", "./second"}})
	if err == nil || !strings.Contains(err.Error(), `takes package patterns before its flags, not "./second" after them`) {
		t.Fatalf("multiple-package target test returned %v", err)
	}
}

func TestBareSimulatorTestCleanupUsesGeneratedBundleID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "library")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := simulatorTest{udid: "fixture-simulator", id: testProject(p).ID}
	var actions []string
	ctx := withProcessRunner(t, func(ctx context.Context, cmd processCommand) ([]byte, error) {
		if cmd.name != "xcrun" || len(cmd.args) != 4 || cmd.args[0] != "simctl" ||
			cmd.args[2] != "fixture-simulator" || cmd.args[3] != "dev.nsgo.library.nsgotest" {
			t.Fatalf("cleanup ran %s %q", cmd.name, cmd.args)
		}
		if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil {
			t.Fatalf("cleanup context has no active deadline: %v", ctx.Err())
		}
		actions = append(actions, cmd.args[1])
		return nil, nil
	})
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	s.close(cancelled)
	if !slices.Equal(actions, []string{"terminate", "uninstall"}) {
		t.Fatalf("cleanup actions = %v", actions)
	}
}

func TestBareIOSDeviceTestCleanupUsesGeneratedBundleID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "library")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := iosDeviceTest{udid: "fixture-phone", name: "iPhone", id: testProject(p).ID}
	calls := 0
	ctx := withProcessRunner(t, func(ctx context.Context, cmd processCommand) ([]byte, error) {
		want := []string{"devicectl", "device", "uninstall", "app", "--device", "fixture-phone", "dev.nsgo.library.nsgotest"}
		if cmd.name != "xcrun" || !slices.Equal(cmd.args, want) {
			t.Fatalf("cleanup ran %s %q, want xcrun %q", cmd.name, cmd.args, want)
		}
		if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil {
			t.Fatalf("cleanup context has no active deadline: %v", ctx.Err())
		}
		calls++
		return nil, nil
	})
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	d.close(cancelled)
	if calls != 1 {
		t.Fatalf("cleanup calls = %d, want 1", calls)
	}
}

// TestLocalTargetsRunInPackageDirectory builds this machine's desktop target and the terminal target and runs a test that reads testdata by a relative path, as go test runs a test binary in its package's directory (#5380).
func TestLocalTargetsRunInPackageDirectory(t *testing.T) {
	targets := []string{"tui"}
	if desktop := map[string]string{"darwin": "macos", "windows": "windows", "linux": "linux"}[runtime.GOOS]; desktop != "" {
		targets = append(targets, desktop)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":  "module example.com/workdir\n\ngo 1.27.5\n",
		"main.go": "package main\nfunc main() {}\n",
		"main_test.go": `package main

import (
	"os"
	"testing"
)

func TestReadsTestdata(t *testing.T) {
	b, err := os.ReadFile("testdata/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello" {
		t.Fatalf("read %q", b)
	}
}
`,
		"testdata/hello.txt": "hello",
		"nsgo.yaml":          "name: WorkdirFixture\nid: dev.nsgo.test.workdir5380\nversion: 1.0.0\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.testBinary = true
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			runner, err := targetFor(t.Context(), p, testOptions{target: target})
			if err != nil {
				t.Fatalf("targetFor(%s): %v", target, err)
			}
			defer runner.close()
			var out bytes.Buffer
			code, err := runner.run(t.Context(), []string{"-test.v", "-test.run=^TestReadsTestdata$"}, nil, &out)
			if err != nil || code != 0 || !strings.Contains(out.String(), "PASS: TestReadsTestdata") {
				t.Fatalf("the %s test exited %d (%v):\n%s", target, code, err, out.String())
			}
		})
	}
}
