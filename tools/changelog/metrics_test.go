package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// metricsRepo makes a history whose fixes are known: a release, a feature, a fix of the feature, a fix of that fix, a fix of the release's code, a fix touching only tests, and a nightly tag that is not a release.
func metricsRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	isolateGit(t)
	root := t.TempDir()
	gitT := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "gc.auto=0", "-c", "maintenance.auto=false"}, args...)...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(msg string, files map[string]string) {
		t.Helper()
		for name, data := range files {
			write(t, filepath.Join(root, filepath.FromSlash(name)), data)
		}
		gitT("add", "-A")
		gitT("commit", "-q", "--allow-empty", "-m", msg)
	}
	gitT("init", "-q", "-b", "main")
	commit("feat: start", map[string]string{"old.go": "package p\n\nfunc A() int { return 1 }\nfunc B() int { return 2 }\n"})
	gitT("tag", "v0.1.0")
	commit("feat: add the widget", map[string]string{"widget.go": "package p\n\nfunc W() int { return 3 }\nfunc X() int { return 4 }\n"})
	commit("fix(widget): return the right number", map[string]string{"widget.go": "package p\n\nfunc W() int { return 30 }\nfunc X() int { return 4 }\n"})
	gitT("tag", "v0.1.1-nightly.20261201")
	commit("fix!: correct the correction", map[string]string{"widget.go": "package p\n\nfunc W() int { return 31 }\nfunc X() int { return 4 }\n"})
	// Mostly the release's lines, one of the range's: not in the cycle.
	commit("fix: repair the old code", map[string]string{"old.go": "package p\n\nfunc A() int { return 10 }\nfunc B() int { return 20 }\n", "widget.go": "package p\n\nfunc W() int { return 31 }\nfunc X() int { return 40 }\n"})
	commit("fix: cover the widget", map[string]string{"widget_test.go": "package p\n", "testdata/w.go": "package p\n"})
	commit("chore: tidy", nil)
	commit("fixture: not a fix", nil)
	return root
}

func TestMeasure(t *testing.T) {
	root := metricsRepo(t)
	m, err := measure(root, "v0.1.0", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := releaseMetrics{base: "v0.1.0", tip: "HEAD", commits: 7, fixes: 4, inCycle: 2, fixOfFix: 1}
	if m != want {
		t.Errorf("measure = %+v, want %+v", m, want)
	}
	// A maintainer's diff configuration must not change what the diff parser sees.
	for _, kv := range [][2]string{{"diff.noprefix", "true"}, {"diff.srcPrefix", "x/"}, {"color.diff", "always"}} {
		cmd := exec.Command("git", "config", kv[0], kv[1])
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git config %s: %v\n%s", kv[0], err, out)
		}
		if m, err := measure(root, "v0.1.0", "HEAD"); err != nil || m != want {
			t.Errorf("with %s=%s: measure = %+v, %v, want %+v", kv[0], kv[1], m, err, want)
		}
	}
}

// The metrics command defaults to the newest release before the tip, skipping nightlies, and counts the regressions opened between the two.
func TestMetricsCommand(t *testing.T) {
	root := metricsRepo(t)
	base, err := previousRelease(root, "HEAD")
	if err != nil || base != "v0.1.0" {
		t.Fatalf("previous release %q, %v, want v0.1.0", base, err)
	}
	// Right after a release is tagged on the tip, the default base is still the release before it.
	if out, err := exec.Command("git", "-C", root, "-c", "tag.gpgsign=false", "tag", "v0.2.0").CombinedOutput(); err != nil {
		t.Fatalf("tag: %v: %s", err, out)
	}
	if got, err := previousRelease(root, "v0.2.0"); err != nil || got != "v0.1.0" {
		t.Fatalf("previous release of a tagged tip %q, %v, want v0.1.0", got, err)
	}
	var since, until time.Time
	regressionsOpened = func(s, u time.Time) (int, error) { since, until = s, u; return 3, nil }
	defer func() {
		regressionsOpened = func(time.Time, time.Time) (int, error) { return 0, errors.New("not counted in tests") }
	}()
	var b strings.Builder
	if err := metrics(root, "v0.1.0", "v0.1.1-nightly.20261201", &b); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"release metrics for v0.1.0..v0.1.1-nightly.20261201:",
		"fix commits: 1 of 2 first-parent commits",
		"in-cycle fixes: 1 (100% of fixes)",
		"fixes of fixes: 0 (0% of in-cycle fixes)",
		"regression issues: 3 opened since v0.1.0",
	} {
		if !strings.Contains(b.String(), line) {
			t.Errorf("report lacks %q:\n%s", line, b.String())
		}
	}
	if since.IsZero() || until.Before(since) {
		t.Errorf("regressions counted over %v..%v", since, until)
	}
	regressionsOpened = func(time.Time, time.Time) (int, error) { return 0, errors.New("the gh command is not installed") }
	b.Reset()
	if err := metrics(root, base, "HEAD", &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "regression issues: not counted (the gh command is not installed)") || !strings.Contains(b.String(), "fixes of fixes: 1 (50% of in-cycle fixes)") {
		t.Errorf("report:\n%s", b.String())
	}
	if err := run(root, []string{"metrics", "a", "b", "c"}, time.Now()); err == nil {
		t.Error("metrics took three arguments")
	}
}

// A release with no release tag behind it still cuts, skipping the metrics.
func TestPreviousReleaseNeedsATag(t *testing.T) {
	root, _ := runtimeCheckout(t)
	if _, err := previousRelease(root, "HEAD"); err == nil {
		t.Error("found a release in a repository without tags")
	}
}
