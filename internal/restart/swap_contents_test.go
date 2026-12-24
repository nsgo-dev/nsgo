package restart

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func makeSimulatedApp(t *testing.T, parent, marker string, extra map[string]string) string {
	t.Helper()
	bundle := filepath.Join(parent, "Hello.app")
	contents := filepath.Join(bundle, "Contents")
	for _, sub := range []string{"MacOS", "Resources"} {
		if err := os.MkdirAll(filepath.Join(contents, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(contents, "MacOS", "Hello"), []byte("bin-"+marker), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contents, "Resources", marker), []byte(marker), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, val := range extra {
		if err := os.WriteFile(filepath.Join(bundle, name), []byte(val), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return bundle
}

// simulatedAtomicSwap emulates macOS renamex_np(RENAME_SWAP) for cross-platform
// unit tests using a sibling temporary name.
func simulatedAtomicSwap(a, b string) error {
	tmp := a + ".atomic-swap-tmp"
	if err := os.Rename(b, tmp); err != nil {
		return err
	}
	if err := os.Rename(a, b); err != nil {
		_ = os.Rename(tmp, b)
		return err
	}
	if err := os.Rename(tmp, a); err != nil {
		_ = os.Rename(b, a)
		_ = os.Rename(tmp, b)
		return err
	}
	return nil
}

func TestSwapBundleContentsPreservesAppDirectoryInode(t *testing.T) {
	for _, tc := range []struct {
		name   string
		swapFn func(a, b string) error
	}{
		{"fallback rename", func(string, string) error { return errSwapUnsupported }},
		{"atomic swap", simulatedAtomicSwap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wasSwap, wasRename := swapPathFn, renamePathFn
			swapPathFn, renamePathFn = tc.swapFn, os.Rename
			t.Cleanup(func() { swapPathFn, renamePathFn = wasSwap, wasRename })

			dir := t.TempDir()
			bundle := makeSimulatedApp(t, dir, "old", nil)
			if runtime.GOOS != "windows" {
				if err := os.Chmod(bundle, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			beforeIno, hasIno := inodeOf(t, bundle)

			stage := filepath.Join(dir, ".Hello.app.nsgo-update-1")
			staged := makeSimulatedApp(t, stage, "new", nil)

			if err := swapBundleContents(staged, bundle); err != nil {
				t.Fatalf("swapBundleContents: %v", err)
			}

			if afterIno, ok := inodeOf(t, bundle); hasIno && ok && afterIno != beforeIno {
				t.Fatalf(".app inode changed from %d to %d", beforeIno, afterIno)
			}
			if runtime.GOOS != "windows" {
				info, err := os.Stat(bundle)
				if err != nil || info.Mode().Perm() != 0o755 {
					t.Fatalf(".app mode = %o, err = %v; want 0755", info.Mode().Perm(), err)
				}
			}
			entries, err := os.ReadDir(bundle)
			if err != nil || len(entries) != 1 || entries[0].Name() != "Contents" {
				t.Fatalf("bundle entries = %v, %v; want only [Contents]", entries, err)
			}
			if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "new")); err != nil {
				t.Fatalf("new Contents missing from bundle: %v", err)
			}
			if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "old")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("old Contents stayed in bundle: %v", err)
			}
			if _, err := os.Stat(filepath.Join(staged, "Contents", "Resources", "old")); err != nil {
				t.Fatalf("old Contents not moved to staged: %v", err)
			}
			if _, err := os.Stat(filepath.Join(stage, ".nsgo-swap-old")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("temporary backup dir left behind: %v", err)
			}
		})
	}
}

func TestSwapBundleContentsHandlesExtraTopLevelEntries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		swapFn func(a, b string) error
	}{
		{"fallback rename", func(string, string) error { return errSwapUnsupported }},
		{"atomic swap", simulatedAtomicSwap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wasSwap, wasRename := swapPathFn, renamePathFn
			swapPathFn, renamePathFn = tc.swapFn, os.Rename
			t.Cleanup(func() { swapPathFn, renamePathFn = wasSwap, wasRename })

			dir := t.TempDir()
			bundle := makeSimulatedApp(t, dir, "old", map[string]string{"OldExtra": "1"})
			beforeIno, hasIno := inodeOf(t, bundle)
			stage := filepath.Join(dir, ".Hello.app.nsgo-update-2")
			staged := makeSimulatedApp(t, stage, "new", map[string]string{"NewExtra": "2"})

			if err := swapBundleContents(staged, bundle); err != nil {
				t.Fatalf("swapBundleContents: %v", err)
			}

			if afterIno, ok := inodeOf(t, bundle); hasIno && ok && afterIno != beforeIno {
				t.Fatalf(".app inode changed from %d to %d", beforeIno, afterIno)
			}
			if _, err := os.Stat(filepath.Join(bundle, "NewExtra")); err != nil {
				t.Errorf("NewExtra missing from bundle: %v", err)
			}
			if _, err := os.Stat(filepath.Join(bundle, "OldExtra")); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("OldExtra stayed in bundle: %v", err)
			}
			if _, err := os.Stat(filepath.Join(staged, "OldExtra")); err != nil {
				t.Errorf("OldExtra not moved to staged: %v", err)
			}
		})
	}
}

func TestSwapBundleContentsRollsBackOnFailure(t *testing.T) {
	injected := errors.New("injected rename failure")

	t.Run("fallback rollback at each rename step", func(t *testing.T) {
		for failAt := 1; failAt <= 5; failAt++ {
			t.Run("step", func(t *testing.T) {
				wasSwap, wasRename := swapPathFn, renamePathFn
				t.Cleanup(func() { swapPathFn, renamePathFn = wasSwap, wasRename })

				dir := t.TempDir()
				bundle := makeSimulatedApp(t, dir, "old", map[string]string{"OldExtra": "1"})
				beforeIno, hasIno := inodeOf(t, bundle)
				stage := filepath.Join(dir, ".Hello.app.nsgo-update-3")
				staged := makeSimulatedApp(t, stage, "new", map[string]string{"NewExtra": "2"})

				swapPathFn = func(string, string) error { return errSwapUnsupported }
				call := 0
				failing := true
				renamePathFn = func(from, to string) error {
					if failing {
						call++
						if call == failAt {
							failing = false
							return injected
						}
					}
					return os.Rename(from, to)
				}

				err := swapBundleContents(staged, bundle)
				if !errors.Is(err, injected) {
					t.Fatalf("failAt=%d: err = %v, want injected failure", failAt, err)
				}
				if afterIno, ok := inodeOf(t, bundle); hasIno && ok && afterIno != beforeIno {
					t.Fatalf("failAt=%d: .app inode changed from %d to %d", failAt, beforeIno, afterIno)
				}
				// Bundle must be completely restored to its original state.
				if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "old")); err != nil {
					t.Errorf("failAt=%d: original Contents lost: %v", failAt, err)
				}
				if _, err := os.Stat(filepath.Join(bundle, "OldExtra")); err != nil {
					t.Errorf("failAt=%d: OldExtra lost: %v", failAt, err)
				}
				if _, err := os.Stat(filepath.Join(bundle, "NewExtra")); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("failAt=%d: NewExtra leaked into bundle", failAt)
				}
				// Staged bundle must also be completely restored.
				if _, err := os.Stat(filepath.Join(staged, "Contents", "Resources", "new")); err != nil {
					t.Errorf("failAt=%d: staged Contents lost: %v", failAt, err)
				}
				if _, err := os.Stat(filepath.Join(staged, "NewExtra")); err != nil {
					t.Errorf("failAt=%d: staged NewExtra lost: %v", failAt, err)
				}
				if _, err := os.Stat(filepath.Join(stage, ".nsgo-swap-old")); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("failAt=%d: backup dir left behind", failAt)
				}
			})
		}
	})

	t.Run("atomic swap failure rolls back prior entries", func(t *testing.T) {
		wasSwap, wasRename := swapPathFn, renamePathFn
		t.Cleanup(func() { swapPathFn, renamePathFn = wasSwap, wasRename })

		dir := t.TempDir()
		bundle := makeSimulatedApp(t, dir, "old", map[string]string{"OldExtra": "1"})
		beforeIno, hasIno := inodeOf(t, bundle)
		stage := filepath.Join(dir, ".Hello.app.nsgo-update-4")
		staged := makeSimulatedApp(t, stage, "new", map[string]string{"NewExtra": "2"})

		swapPathFn = func(string, string) error { return injected }
		renamePathFn = os.Rename

		if err := swapBundleContents(staged, bundle); !errors.Is(err, injected) {
			t.Fatalf("err = %v, want injected", err)
		}
		if afterIno, ok := inodeOf(t, bundle); hasIno && ok && afterIno != beforeIno {
			t.Fatalf(".app inode changed from %d to %d", beforeIno, afterIno)
		}
		if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "old")); err != nil {
			t.Errorf("original Contents lost: %v", err)
		}
		if _, err := os.Stat(filepath.Join(bundle, "OldExtra")); err != nil {
			t.Errorf("OldExtra not rolled back: %v", err)
		}
	})

	t.Run("atomic swap undone when staged-only entry rename fails", func(t *testing.T) {
		wasSwap, wasRename := swapPathFn, renamePathFn
		t.Cleanup(func() { swapPathFn, renamePathFn = wasSwap, wasRename })

		dir := t.TempDir()
		bundle := makeSimulatedApp(t, dir, "old", nil)
		stage := filepath.Join(dir, ".Hello.app.nsgo-update-5")
		staged := makeSimulatedApp(t, stage, "new", map[string]string{"NewExtra": "2"})

		swapPathFn = simulatedAtomicSwap
		renamePathFn = func(from, to string) error {
			if filepath.Base(from) == "NewExtra" {
				return injected
			}
			return os.Rename(from, to)
		}

		if err := swapBundleContents(staged, bundle); !errors.Is(err, injected) {
			t.Fatalf("err = %v, want injected", err)
		}
		if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "old")); err != nil {
			t.Errorf("original Contents not restored after atomic rollback: %v", err)
		}
		if _, err := os.Stat(filepath.Join(staged, "Contents", "Resources", "new")); err != nil {
			t.Errorf("staged Contents not restored after atomic rollback: %v", err)
		}
	})
}

func TestSwapBundleContentsRejectsInvalidInputs(t *testing.T) {
	dir := t.TempDir()
	bundle := makeSimulatedApp(t, dir, "old", nil)
	emptyStaged := filepath.Join(dir, ".stage", "Hello.app")
	if err := os.MkdirAll(emptyStaged, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := swapBundleContents(filepath.Join(dir, "missing.app"), bundle); err == nil {
		t.Error("swapping missing staged succeeded")
	}
	if err := swapBundleContents(emptyStaged, bundle); err == nil {
		t.Error("swapping empty staged succeeded")
	}
	if err := swapBundleContents(bundle, filepath.Join(dir, "missing-dst.app")); err == nil {
		t.Error("swapping into missing bundle succeeded")
	}
}
