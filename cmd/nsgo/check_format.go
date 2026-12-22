package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Check the same tracked files as CI, including testdata, nested modules
// and files excluded by build constraints. Read their working copies.
func checkGoFormat(ctx context.Context, p *project, jobs int) error {
	repo, err := nsgoRepositoryOf(p)
	if err != nil || repo == nil {
		return err
	}
	// Source archives and module downloads have no index. A linked
	// worktree's .git is a file, so either kind of entry counts.
	if _, err := os.Stat(filepath.Join(repo.root.Dir, ".git")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}

	step := begin("checking gofmt")
	out, err := execute(ctx, processCommand{name: "git", dir: p.Dir, args: []string{"ls-files", "-z", "--", "*.go"}})
	if err != nil {
		step.fail()
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			if stderr := bytes.TrimSpace(exitErr.Stderr); len(stderr) > 0 {
				return fmt.Errorf("git ls-files: %w\n%s", err, stderr)
			}
		}
		return fmt.Errorf("git ls-files: %w", err)
	}
	// Collapse adjacent duplicates from unmerged index stages.
	names := slices.Compact(strings.Split(string(out), "\x00"))
	var tasks []func(context.Context, int) error
	dirty := make([]string, len(names))
	for i, name := range names {
		if name == "" {
			continue
		}
		tasks = append(tasks, func(context.Context, int) error {
			file := filepath.Join(p.Dir, filepath.FromSlash(name))
			src, err := os.ReadFile(file)
			if errors.Is(err, os.ErrNotExist) {
				// Skip tracked files removed from the working tree before staging.
				return nil
			}
			if err != nil {
				return err
			}
			// format.Source also accepts a declaration or statement list.
			// Like gofmt on a file, require a complete source file.
			if _, err := parser.ParseFile(token.NewFileSet(), rel(file), src, parser.PackageClauseOnly|parser.SkipObjectResolution); err != nil {
				return fmt.Errorf("gofmt: %w", err)
			}
			formatted, err := format.Source(src)
			if err != nil {
				return fmt.Errorf("gofmt %s: %w", rel(file), err)
			}
			if !bytes.Equal(src, formatted) {
				dirty[i] = rel(file)
			}
			return nil
		})
	}
	if err := runCheckTasks(ctx, jobs, tasks); err != nil {
		step.fail()
		if col := checkCollectorOf(ctx); col != nil {
			recordGoToolDiagnostics(col, "nsgo-gofmt", "gofmt", err)
		}
		return err
	}
	dirty = slices.DeleteFunc(dirty, func(s string) bool { return s == "" })
	if len(dirty) > 0 {
		step.fail()
		if col := checkCollectorOf(ctx); col != nil {
			for _, f := range dirty {
				col.add(checkDiagnostic{
					Code:     "nsgo-gofmt",
					Severity: severityError,
					Source:   "gofmt",
					File:     f,
					Message:  "file is not gofmt-formatted",
				})
			}
		}
		return fmt.Errorf("gofmt: unformatted Go files:\n%s", strings.Join(dirty, "\n"))
	}
	step.done("checked gofmt", "")
	return nil
}
