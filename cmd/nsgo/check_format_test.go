package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckTrackedGoFormatting(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("needs a Git checkout")
	}
	p := checkFixture(t)
	const bad = "package fixture\n\nvar  Value=1\n"
	const clean = "package fixture\n\nvar Value = 1\n"
	const nested = "sub/testdata/other target_windows.go"
	writeFiles(t, p.Dir, map[string]string{
		"go.mod":           "module " + nsgoModule + "\n\ngo 1.26\n",
		"main.go":          clean,
		"sub/main.go":      clean,
		nested:             bad,
		"sub/untracked.go": "package fixture\n\nvar  Other=1\n",
	})
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = p.Dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git("init", "-q")
	git("add", "--", "main.go", "sub/main.go", nested)
	// Check the working copy, even when the index is already formatted.
	writeFiles(t, p.Dir, map[string]string{"main.go": bad})
	sub, err := loadOrDir(filepath.Join(p.Dir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		project *project
		target  string
	}{{sub, ""}, {p, "linux_x64,web"}} {
		err := check(t.Context(), tc.project, tc.target, 2)
		if err == nil || !strings.Contains(err.Error(), "gofmt") || !strings.Contains(filepath.ToSlash(err.Error()), "testdata/other target_windows.go") ||
			strings.Contains(err.Error(), "untracked.go") || strings.Contains(err.Error(), "main.go") != (tc.project == p) {
			t.Fatalf("check %s: %v", tc.target, err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(p.Dir, nested)); err != nil || string(got) != bad {
		t.Fatalf("check rewrote the file: %q, %v", got, err)
	}
	// format.Source alone accepts this as a Go fragment. CI formats files.
	writeFiles(t, p.Dir, map[string]string{nested: "var Value = 1\n"})
	if err := check(t.Context(), sub, "", 1); err == nil || !strings.Contains(err.Error(), "other target_windows.go") {
		t.Fatalf("missing package clause: %v", err)
	}
	writeFiles(t, p.Dir, map[string]string{nested: clean})
	// The remaining unformatted files are untracked or outside the subtree.
	if err := check(t.Context(), sub, "", 1); err != nil {
		t.Fatal(err)
	}
	// An unstaged deletion of a tracked Go file is skipped instead of failing on ReadFile.
	if err := os.Remove(filepath.Join(p.Dir, nested)); err != nil {
		t.Fatal(err)
	}
	if err := check(t.Context(), sub, "", 1); err != nil {
		t.Fatalf("deleted tracked file: %v", err)
	}
	writeFiles(t, p.Dir, map[string]string{"go.mod": "module example.org/app\n\ngo 1.26\n"})
	if err := check(t.Context(), p, "", 1); err != nil {
		t.Fatal(err)
	}
}

func TestCheckGoFormatSkipsNonGitAndDeduplicatesPaths(t *testing.T) {
	p := checkFixture(t)
	const bad = "package fixture\n\nvar  Value=1\n"
	writeFiles(t, p.Dir, map[string]string{
		"go.mod":  "module " + nsgoModule + "\n\ngo 1.26\n",
		"main.go": bad,
	})
	// Without .git (e.g. a source archive), checkGoFormat skips formatting checks.
	if err := checkGoFormat(t.Context(), p, 1); err != nil {
		t.Fatalf("non-git checkout: %v", err)
	}
	// Simulate a linked worktree (.git file) and unmerged index duplicates from git ls-files.
	writeFiles(t, p.Dir, map[string]string{".git": "gitdir: " + t.TempDir() + "\n"})
	ctx := withProcessRunner(t, func(_ context.Context, c processCommand) ([]byte, error) {
		if c.name == "git" {
			return []byte("main.go\x00main.go\x00missing.go\x00"), nil
		}
		return nil, nil
	})
	err := checkGoFormat(ctx, p, 1)
	if err == nil {
		t.Fatal("expected unformatted file error")
	}
	if got := strings.Count(err.Error(), "main.go"); got != 1 {
		t.Fatalf("expected main.go once, got %d in %v", got, err)
	}
	if strings.Contains(err.Error(), "missing.go") {
		t.Fatalf("expected missing tracked file to be skipped, got %v", err)
	}
}

func TestCheckSkipsGoFormatWhenGitdirIsMissing(t *testing.T) {
	p := checkFixture(t)
	writeFiles(t, p.Dir, map[string]string{
		"go.mod":      "module " + nsgoModule + "\n\ngo 1.26\n",
		"sub/main.go": "package fixture\n\nvar  Value=1\n",
	})
	sub, err := loadOrDir(filepath.Join(p.Dir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	// A build host's mirror of a linked worktree copies its .git file but not the repository it names.
	for _, gitdir := range []string{filepath.Join(t.TempDir(), "missing"), "../missing/.git/worktrees/fixture"} {
		writeFiles(t, p.Dir, map[string]string{".git": "gitdir: " + gitdir + "\n"})
		if err := check(t.Context(), sub, "", 1); err != nil {
			t.Fatalf("gitdir %s: %v", gitdir, err)
		}
	}
}
