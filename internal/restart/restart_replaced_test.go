//go:build (darwin && !ios) || (linux && !android) || windows

package restart

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	replaceModeEnv   = "NSGO_RESTART_TEST_REPLACE"
	replaceReportEnv = "NSGO_RESTART_TEST_REPORT"
)

// TestRestartReplacedHelper is the app TestRestartStartsTheReplacedExecutable runs: started, it replaces its own file as an update does and restarts; restarted, it reports the file it runs from.
func TestRestartReplacedHelper(t *testing.T) {
	mode, report := os.Getenv(replaceModeEnv), os.Getenv(replaceReportEnv)
	if mode == "" || report == "" {
		return
	}
	Await()
	if Looping() {
		running := executable
		if runtime.GOOS == "linux" {
			running = "/proc/self/exe"
		}
		self, err := os.Stat(running)
		if err != nil {
			t.Fatal(err)
		}
		installed, err := os.Stat(executable)
		if err != nil {
			t.Fatal(err)
		}
		writeReport(t, report, fmt.Sprintf("exe=%s\nsame=%t\n", executable, os.SameFile(self, installed)))
		return
	}
	switch mode {
	case "deleted":
		// dpkg and an AppImage swap: the new file is renamed over the running one, whose inode lives on deleted.
		if err := copyExecutable(executable, executable+".new"); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(executable+".new", executable); err != nil {
			t.Fatal(err)
		}
	case "renamed":
		// Windows, whose running .exe can be renamed but not overwritten: the old file moves to .old and the new one takes its name.
		if err := os.Rename(executable, executable+".old"); err != nil {
			t.Fatal(err)
		}
		if err := copyExecutable(executable+".old", executable); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unknown replacement %q", mode)
	}
	now, err := os.Executable()
	writeReport(t, report+".before", fmt.Sprintf("executable_now=%s (%v)\n", now, err))
	if err := Start([]string{"-test.run=^TestRestartReplacedHelper$"}); err != nil {
		t.Fatal(err)
	}
}

// TestRestartStartsTheReplacedExecutable replaces a running app's file as an in-place update does and checks that its restart runs the new file at the path it started from.
func TestRestartStartsTheReplacedExecutable(t *testing.T) {
	if os.Getenv(replaceModeEnv) != "" {
		t.Skip("running as the helper")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	modes := []string{"deleted", "renamed"}
	if runtime.GOOS == "windows" {
		// Windows cannot rename a file over a running executable.
		modes = []string{"renamed"}
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			app := filepath.Join(dir, "app")
			if runtime.GOOS == "windows" {
				app += ".exe"
			}
			if err := copyExecutable(self, app); err != nil {
				t.Fatal(err)
			}
			report := filepath.Join(dir, "report.txt")
			log, err := os.Create(filepath.Join(dir, "log.txt"))
			if err != nil {
				t.Fatal(err)
			}
			defer log.Close()
			cmd := exec.Command(app, "-test.run=^TestRestartReplacedHelper$")
			cmd.Env = append(withoutGuard(os.Environ()), replaceModeEnv+"="+mode, replaceReportEnv+"="+report)
			cmd.Stdout, cmd.Stderr = log, log
			if err := cmd.Run(); err != nil {
				t.Fatalf("the app failed: %v\n%s", err, readLog(dir))
			}
			data := waitForReport(t, report, dir)
			before, _ := os.ReadFile(report + ".before")
			t.Logf("before the restart: %s", strings.TrimSpace(string(before)))
			if want := fmt.Sprintf("exe=%s\nsame=true\n", app); string(data) != want {
				t.Errorf("the restarted app reported:\n%s\nwant:\n%s", data, want)
			}
		})
	}
}

func withoutGuard(env []string) []string {
	var out []string
	for _, value := range env {
		key, _, _ := strings.Cut(value, "=")
		if key != guardEnv && !strings.EqualFold(key, "NSGO_RESTART_AFTER") {
			out = append(out, value)
		}
	}
	return out
}

func waitForReport(t *testing.T, report, dir string) []byte {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, err := os.ReadFile(report)
		if err == nil {
			// Let the restarted app exit before the directory is removed.
			time.Sleep(200 * time.Millisecond)
			return data
		}
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("the restarted app did not report within 20s\n%s", readLog(dir))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func readLog(dir string) string {
	data, _ := os.ReadFile(filepath.Join(dir, "log.txt"))
	return string(data)
}

func writeReport(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path+".tmp", []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
