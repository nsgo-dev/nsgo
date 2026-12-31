package desktop_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMoveToTrashWithoutScope(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		if _, err := desktop.MoveToTrash("anything"); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("MoveToTrash err = %v, want errors.ErrUnsupported", err)
		}
		return
	}
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
	}

	if _, err := desktop.MoveToTrash(""); err == nil {
		t.Fatal("MoveToTrash(\"\") succeeded, want error")
	}
	if _, err := desktop.MoveToTrash(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("MoveToTrash(missing) err = %v, want os.ErrNotExist", err)
	}

	// Move both a regular file (via a relative path) and a directory from a
	// background goroutine with no nsgo.Run or core.Scope.
	base := t.TempDir()
	file := filepath.Join(base, "note.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(base, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "child.txt"), []byte("child"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(base)

	type result struct {
		at  string
		err error
	}
	trashInGoroutine := func(p string) result {
		ch := make(chan result, 1)
		go func() {
			at, err := desktop.MoveToTrash(p)
			ch <- result{at: at, err: err}
		}()
		r := <-ch
		if r.at != "" {
			t.Cleanup(func() { _ = os.RemoveAll(r.at) })
		}
		return r
	}

	for _, tc := range []struct {
		name string
		arg  string
		abs  string
	}{
		{"relative-file", "note.txt", file},
		{"directory", folder, folder},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := trashInGoroutine(tc.arg)
			if errors.Is(r.err, core.ErrNoTrash) {
				if runtime.GOOS == "darwin" {
					t.Fatalf("MoveToTrash(%q) returned core.ErrNoTrash on macOS", tc.arg)
				}
				if _, err := os.Lstat(tc.abs); err != nil {
					t.Fatalf("item missing after core.ErrNoTrash: %v", err)
				}
				return
			}
			if r.err != nil {
				t.Fatalf("MoveToTrash(%q) error = %v", tc.arg, r.err)
			}
			if _, err := os.Lstat(tc.abs); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("item still exists after MoveToTrash: %v", err)
			}
			if runtime.GOOS == "darwin" {
				if r.at == "" {
					t.Fatal("MoveToTrash on macOS returned empty trashedAt")
				}
				if _, err := os.Lstat(r.at); err != nil {
					t.Fatalf("trashed item %q missing: %v", r.at, err)
				}
			}
		})
	}
}

func TestTrashFileWithScopeUsesTestHostHook(t *testing.T) {
	file := filepath.Join(t.TempDir(), "scoped.txt")
	if err := os.WriteFile(file, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	var cx *core.Scope
	app := nsgotest.Start(t, func(c *core.Scope) core.Node {
		cx = c
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.TrashFile = func(path string) (string, error) { return "/Trash/scoped.txt", nil }
	var at string
	var gotErr error
	cx.Post(func() {
		desktop.TrashFile(cx, file, func(trashedAt string, err error) {
			at, gotErr = trashedAt, err
		})
	})
	app.Settle()
	if gotErr != nil || at != "/Trash/scoped.txt" {
		t.Fatalf("TrashFile = (%q, %v), want (\"/Trash/scoped.txt\", nil)", at, gotErr)
	}
	if len(app.TrashedFiles) != 1 || app.TrashedFiles[0] != file {
		t.Fatalf("TrashedFiles = %v, want [%s]", app.TrashedFiles, file)
	}
	// The file on disk was not touched because nsgotest intercepted TrashFile.
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("file on disk should still exist under nsgotest: %v", err)
	}
}
