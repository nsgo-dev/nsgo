//go:build darwin && !ios

package macos

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type instanceTestResult struct {
	Started bool       `json:"started"`
	Files   [][]string `json:"files"`
	Reopens int        `json:"reopens"`
}

// TestRunSingleInstanceDirectLaunch verifies that starting a macOS app executable directly delivers command-line files on cold launch, hands a second direct launch's files to the running instance without starting a second engine, separates instances with InstanceKey, and skips claiming when SkipSingleInstance is set (#3691).
func TestRunSingleInstanceDirectLaunch(t *testing.T) {
	if role := os.Getenv("NSGO_TEST_INSTANCE_ROLE"); role != "" {
		runInstanceTestChild(t, role)
		return
	}

	dir, err := os.MkdirTemp("", "nsgomac")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	file1 := filepath.Join(dir, "first.txt")
	file2 := filepath.Join(dir, "second.txt")
	fileOther := filepath.Join(dir, "other.txt")
	fileDev := filepath.Join(dir, "dev.txt")
	for _, p := range []string{file1, file2, fileOther, fileDev} {
		if err := os.WriteFile(p, []byte("ok"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	const appID = "dev.nsgo.macos.instance-test"
	readyFile := filepath.Join(dir, "ready")
	primaryOut := filepath.Join(dir, "primary.json")
	secondOut := filepath.Join(dir, "second.json")
	otherOut := filepath.Join(dir, "other.json")
	devOut := filepath.Join(dir, "dev.json")

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	spawn := func(role, outPath, key string, skip bool, fileArg string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		env := append(os.Environ(),
			"XDG_RUNTIME_DIR="+dir,
			"NSGO_TEST_INSTANCE_ROLE="+role,
			"NSGO_TEST_INSTANCE_ID="+appID,
			"NSGO_TEST_INSTANCE_KEY="+key,
			"NSGO_TEST_INSTANCE_OUT="+outPath,
			"NSGO_TEST_INSTANCE_READY="+readyFile,
			"NSGO_TEST_INSTANCE_FILE="+fileArg,
		)
		if skip {
			env = append(env, "NSGO_TEST_INSTANCE_SKIP=1")
		}
		cmd.Env = env
		return cmd
	}

	// 1. Start the primary instance with file1 on its command line.
	primary := spawn("primary", primaryOut, "", false, file1)
	primaryDone := make(chan error, 1)
	var primaryLog []byte
	go func() {
		var err error
		primaryLog, err = primary.CombinedOutput()
		primaryDone <- err
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		select {
		case err := <-primaryDone:
			t.Fatalf("primary exited before ready: %v\n%s", err, primaryLog)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("primary did not become ready")
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 2. A distinct InstanceKey starts its own engine while primary runs.
	other := spawn("oneshot", otherOut, "profile-b", false, fileOther)
	if out, err := other.CombinedOutput(); err != nil {
		t.Fatalf("distinct InstanceKey child failed: %v\n%s", err, out)
	}
	otherRes := readInstanceResult(t, otherOut)
	if !otherRes.Started || len(otherRes.Files) != 1 || !slices.Equal(otherRes.Files[0], []string{fileOther}) {
		t.Fatalf("distinct InstanceKey result = %+v, want started with %q", otherRes, fileOther)
	}

	// 3. SkipSingleInstance (nsgo dev) runs independently even with the same ID and empty key.
	devChild := spawn("oneshot", devOut, "", true, fileDev)
	if out, err := devChild.CombinedOutput(); err != nil {
		t.Fatalf("SkipSingleInstance child failed: %v\n%s", err, out)
	}
	devRes := readInstanceResult(t, devOut)
	if !devRes.Started || len(devRes.Files) != 1 || !slices.Equal(devRes.Files[0], []string{fileDev}) {
		t.Fatalf("SkipSingleInstance result = %+v, want started with %q", devRes, fileDev)
	}

	// 4. A second direct launch with the same ID hands file2 to primary and exits without starting a second engine.
	second := spawn("second", secondOut, "", false, file2)
	if out, err := second.CombinedOutput(); err != nil {
		t.Fatalf("second direct launch failed: %v\n%s", err, out)
	}
	secondRes := readInstanceResult(t, secondOut)
	if secondRes.Started {
		t.Fatalf("second launch unexpectedly started its own engine: %+v", secondRes)
	}

	// 5. Wait for primary to receive file2 and quit cleanly.
	if err := <-primaryDone; err != nil {
		t.Fatalf("primary exited with error: %v\n%s", err, primaryLog)
	}
	primaryRes := readInstanceResult(t, primaryOut)
	if !primaryRes.Started {
		t.Fatalf("primary did not start engine: %+v", primaryRes)
	}
	if len(primaryRes.Files) != 2 || !slices.Equal(primaryRes.Files[0], []string{file1}) || !slices.Equal(primaryRes.Files[1], []string{file2}) {
		t.Fatalf("primary OnOpenFiles = %q, want [[%q] [%q]]", primaryRes.Files, file1, file2)
	}
	if primaryRes.Reopens < 1 {
		t.Fatalf("primary Reopens = %d, want >= 1 after handoff", primaryRes.Reopens)
	}
}

func runInstanceTestChild(t *testing.T, role string) {
	t.Helper()
	savedArgs := os.Args
	defer func() { os.Args = savedArgs }()
	fileArg := os.Getenv("NSGO_TEST_INSTANCE_FILE")
	os.Args = []string{"TestApp", fileArg}

	outPath := os.Getenv("NSGO_TEST_INSTANCE_OUT")
	readyPath := os.Getenv("NSGO_TEST_INSTANCE_READY")
	opts := Options{
		Title:              "Instance Test",
		ID:                 os.Getenv("NSGO_TEST_INSTANCE_ID"),
		InstanceKey:        os.Getenv("NSGO_TEST_INSTANCE_KEY"),
		SkipSingleInstance: os.Getenv("NSGO_TEST_INSTANCE_SKIP") == "1",
		HideDock:           true,
		Hidden:             true,
	}

	var res instanceTestResult
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			res.Started = true
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			cx.OnReopen(func() {
				res.Reopens++
			})
			cx.OnOpenFiles(func(paths []string) {
				res.Files = append(res.Files, paths)
				switch role {
				case "primary":
					if len(res.Files) == 1 {
						_ = os.WriteFile(readyPath, []byte("ready"), 0o600)
					} else if len(res.Files) >= 2 {
						cx.Quit()
					}
				case "oneshot":
					cx.Quit()
				}
			})
		}), opts)
	})

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o600); err != nil {
		t.Fatalf("write result: %v", err)
	}
}

func readInstanceResult(t *testing.T, path string) instanceTestResult {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var res instanceTestResult
	if err := json.Unmarshal(data, &res); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	return res
}

type launchDataTestResult struct {
	Started bool     `json:"started"`
	Events  []string `json:"events"`
	Reopens int      `json:"reopens"`
}

// TestRunSingleInstanceLaunchData verifies cold-launch delivery, second-launch
// handoff ordering (OnLaunchData before OnOpenFiles with OnReopen suppressed),
// Unicode/spaced arguments, and non-zero stderr exit on parse errors without
// starting the engine or handing off to the running instance (#4780).
func TestRunSingleInstanceLaunchData(t *testing.T) {
	if role := os.Getenv("NSGO_TEST_LAUNCHDATA_ROLE"); role != "" {
		runLaunchDataTestChild(t, role)
		return
	}

	dir, err := os.MkdirTemp("", "nsgomacld")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	work1 := filepath.Join(dir, "work one 日本語")
	work2 := filepath.Join(dir, "work two 中文")
	doc := filepath.Join(dir, "readme.txt")
	if err := os.WriteFile(doc, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}

	const appID = "dev.nsgo.macos.launchdata-test"
	readyFile := filepath.Join(dir, "ready")
	primaryOut := filepath.Join(dir, "primary.json")
	secondOut := filepath.Join(dir, "second.json")
	invalidColdOut := filepath.Join(dir, "invalid-cold.json")
	invalidSecondOut := filepath.Join(dir, "invalid-second.json")

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	spawn := func(role, outPath string, cliArgs []string) *exec.Cmd {
		rawArgs, err := json.Marshal(cliArgs)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(),
			"XDG_RUNTIME_DIR="+dir,
			"NSGO_TEST_LAUNCHDATA_ROLE="+role,
			"NSGO_TEST_LAUNCHDATA_ID="+appID,
			"NSGO_TEST_LAUNCHDATA_OUT="+outPath,
			"NSGO_TEST_LAUNCHDATA_READY="+readyFile,
			"NSGO_TEST_LAUNCHDATA_ARGS="+string(rawArgs),
		)
		return cmd
	}

	// 1. Cold launch with invalid CLI flag prints error to stderr and exits non-zero without starting the engine.
	invalidCold := spawn("invalid-cold", invalidColdOut, []string{"--bogus"})
	if out, err := invalidCold.CombinedOutput(); err == nil {
		t.Fatalf("invalid cold launch succeeded unexpectedly:\n%s", out)
	} else if !strings.Contains(string(out), "flag provided but not defined: -bogus") {
		t.Fatalf("invalid cold launch stderr = %q, want flag parse error", out)
	}
	if _, err := os.Stat(invalidColdOut); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid cold launch unexpectedly wrote result file %s", invalidColdOut)
	}

	// 2. Cold launch with valid flags delivers LaunchData on startup.
	primary := spawn("primary", primaryOut, []string{"--new-window", "--working-directory=" + work1})
	primaryDone := make(chan error, 1)
	var primaryLog []byte
	go func() {
		var err error
		primaryLog, err = primary.CombinedOutput()
		primaryDone <- err
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		select {
		case err := <-primaryDone:
			t.Fatalf("primary exited before ready: %v\n%s", err, primaryLog)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("primary did not become ready")
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 3. Second launch with invalid flag fails in the launching process without handing off to primary.
	invalidSecond := spawn("invalid-second", invalidSecondOut, []string{"--unknown"})
	if out, err := invalidSecond.CombinedOutput(); err == nil {
		t.Fatalf("invalid second launch succeeded unexpectedly:\n%s", out)
	} else if !strings.Contains(string(out), "flag provided but not defined: -unknown") {
		t.Fatalf("invalid second launch stderr = %q, want flag parse error", out)
	}

	// 4. Second launch with valid flags + file hands off to primary, delivering LaunchData before OpenFiles and suppressing Reopen.
	second := spawn("second", secondOut, []string{"--new-tab", "--working-directory=" + work2, doc})
	if out, err := second.CombinedOutput(); err != nil {
		t.Fatalf("second launch failed: %v\n%s", err, out)
	}
	var secondRes launchDataTestResult
	rawSecond, err := os.ReadFile(secondOut)
	if err != nil {
		t.Fatalf("read second result: %v", err)
	}
	if err := json.Unmarshal(rawSecond, &secondRes); err != nil {
		t.Fatalf("unmarshal second result: %v", err)
	}
	if secondRes.Started {
		t.Fatalf("second launch unexpectedly started its own engine: %+v", secondRes)
	}

	// 5. Wait for primary to finish and assert event ordering and Reopen suppression.
	if err := <-primaryDone; err != nil {
		t.Fatalf("primary exited with error: %v\n%s", err, primaryLog)
	}
	rawPrimary, err := os.ReadFile(primaryOut)
	if err != nil {
		t.Fatalf("read primary result: %v", err)
	}
	var primaryRes launchDataTestResult
	if err := json.Unmarshal(rawPrimary, &primaryRes); err != nil {
		t.Fatalf("unmarshal primary result: %v", err)
	}
	if !primaryRes.Started {
		t.Fatalf("primary did not start engine: %+v", primaryRes)
	}
	if primaryRes.Reopens != 0 {
		t.Fatalf("primary Reopens = %d, want 0 (LaunchData suppresses Reopen)", primaryRes.Reopens)
	}
	wantEvents := []string{
		"data:window|" + work1,
		"data:tab|" + work2,
		"files:" + doc,
	}
	if !slices.Equal(primaryRes.Events, wantEvents) {
		t.Fatalf("primary events = %q, want %q", primaryRes.Events, wantEvents)
	}
}

func runLaunchDataTestChild(t *testing.T, role string) {
	t.Helper()
	savedArgs := os.Args
	defer func() { os.Args = savedArgs }()
	var cliArgs []string
	if err := json.Unmarshal([]byte(os.Getenv("NSGO_TEST_LAUNCHDATA_ARGS")), &cliArgs); err != nil {
		t.Fatalf("unmarshal cli args: %v", err)
	}
	os.Args = append([]string{"TestApp"}, cliArgs...)

	outPath := os.Getenv("NSGO_TEST_LAUNCHDATA_OUT")
	readyPath := os.Getenv("NSGO_TEST_LAUNCHDATA_READY")

	parseData := func(args []string) ([]byte, error) {
		fs := flag.NewFlagSet("TestApp", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		newTab := fs.Bool("new-tab", false, "")
		newWindow := fs.Bool("new-window", false, "")
		dir := fs.String("working-directory", "", "")
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		mode := ""
		switch {
		case *newTab:
			mode = "tab"
		case *newWindow:
			mode = "window"
		default:
			return nil, nil
		}
		return []byte(mode + "|" + *dir), nil
	}

	opts := Options{
		Title:      "LaunchData Test",
		ID:         os.Getenv("NSGO_TEST_LAUNCHDATA_ID"),
		LaunchData: parseData,
		HideDock:   true,
		Hidden:     true,
	}

	var res launchDataTestResult
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			res.Started = true
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			cx.OnReopen(func() {
				res.Reopens++
				res.Events = append(res.Events, "reopen")
			})
			cx.OnLaunchData(func(data []byte) {
				res.Events = append(res.Events, "data:"+string(data))
				if role == "primary" && len(res.Events) == 1 {
					_ = os.WriteFile(readyPath, []byte("ready"), 0o600)
				}
			})
			cx.OnOpenFiles(func(paths []string) {
				res.Events = append(res.Events, "files:"+strings.Join(paths, ","))
				if role == "primary" {
					cx.Quit()
				}
			})
		}), opts)
	})

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o600); err != nil {
		t.Fatalf("write result: %v", err)
	}
}
