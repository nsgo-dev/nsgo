package restart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// errSwapUnsupported signals that atomic path exchange (such as macOS
// renamex_np with RENAME_SWAP) is not available on this OS or filesystem and
// swapBundleContents should fall back to rename-with-rollback.
var errSwapUnsupported = errors.New("atomic swap unsupported")

var (
	swapPathFn   = platformSwapPath
	renamePathFn = os.Rename
)

type swapOp struct {
	swap     bool
	from, to string
}

// swapBundleContents exchanges the top-level entries (typically Contents) of
// bundle with those of staged while keeping the bundle (.app) directory itself
// in place, preserving its inode, permissions and extended attributes so a
// pinned Dock tile and Launch Services keep referencing the same file. On
// macOS, shared entries such as Contents exchange in one atomic RENAME_SWAP
// syscall; where atomic exchange is unavailable, entries move through a backup
// directory inside staged's parent and every step is rolled back in reverse
// order on failure.
func swapBundleContents(staged, bundle string) error {
	if err := requireDir(staged); err != nil {
		return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
	}
	if err := requireDir(bundle); err != nil {
		return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
	}
	stagedEntries, err := os.ReadDir(staged)
	if err != nil {
		return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
	}
	if len(stagedEntries) == 0 {
		return fmt.Errorf("swapping %s into %s: staged bundle is empty", staged, bundle)
	}
	bundleEntries, err := os.ReadDir(bundle)
	if err != nil {
		return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
	}

	inStaged := make(map[string]bool, len(stagedEntries))
	stagedNames := make([]string, 0, len(stagedEntries))
	for _, e := range stagedEntries {
		inStaged[e.Name()] = true
		stagedNames = append(stagedNames, e.Name())
	}
	slices.Sort(stagedNames)

	inBundle := make(map[string]bool, len(bundleEntries))
	bundleNames := make([]string, 0, len(bundleEntries))
	for _, e := range bundleEntries {
		inBundle[e.Name()] = true
		bundleNames = append(bundleNames, e.Name())
	}
	slices.Sort(bundleNames)

	backupDir := filepath.Join(filepath.Dir(staged), ".nsgo-swap-old")
	backupCreated := false
	ensureBackup := func() error {
		if backupCreated {
			return nil
		}
		if err := os.MkdirAll(backupDir, 0o700); err != nil {
			return err
		}
		backupCreated = true
		return nil
	}

	var ops []swapOp
	rollback := func() {
		for _, op := range slices.Backward(ops) {
			if op.swap {
				_ = swapPathFn(op.from, op.to)
			} else {
				_ = renamePathFn(op.to, op.from)
			}
		}
		if backupCreated {
			_ = os.Remove(backupDir)
		}
	}

	doRename := func(from, to string) error {
		if err := renamePathFn(from, to); err != nil {
			return err
		}
		ops = append(ops, swapOp{from: from, to: to})
		return nil
	}

	// 1. Move entries present only in bundle out into staged, where the helper's
	// cleanup removes them together with the stage directory.
	for _, name := range bundleNames {
		if inStaged[name] {
			continue
		}
		if err := doRename(filepath.Join(bundle, name), filepath.Join(staged, name)); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
	}

	// 2. Exchange entries present in both bundle and staged (primarily Contents).
	for _, name := range stagedNames {
		if !inBundle[name] {
			continue
		}
		src := filepath.Join(staged, name)
		dst := filepath.Join(bundle, name)
		err := swapPathFn(src, dst)
		if err == nil {
			ops = append(ops, swapOp{swap: true, from: src, to: dst})
			continue
		}
		if !errors.Is(err, errSwapUnsupported) {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
		if err := ensureBackup(); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
		saved := filepath.Join(backupDir, name)
		if err := doRename(dst, saved); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
		if err := doRename(src, dst); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
		if err := doRename(saved, src); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
	}

	// 3. Move entries present only in staged into bundle.
	for _, name := range stagedNames {
		if inBundle[name] {
			continue
		}
		if err := doRename(filepath.Join(staged, name), filepath.Join(bundle, name)); err != nil {
			rollback()
			return fmt.Errorf("swapping %s into %s: %w", staged, bundle, err)
		}
	}

	if backupCreated {
		_ = os.Remove(backupDir)
	}
	now := time.Now()
	_ = os.Chtimes(bundle, now, now)
	return nil
}

func requireDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	return nil
}
