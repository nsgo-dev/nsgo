//go:build !js

package nsgotest

import (
	"context"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func assetRoot() (string, bool) {
	if root := os.Getenv("NSGO_TEST_RESOURCES"); root != "" {
		return root, true
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "nsgo.yaml")); err == nil {
			break
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
	return filepath.Join(dir, "resources"), true
}

// assetReader locates the project resources for a headless app. The
// tool names the project when testing across multiple Go packages.
func assetReader() func(context.Context, string) ([]byte, error) {
	root, ok := assetRoot()
	if !ok {
		return nil
	}
	return func(ctx context.Context, path string) ([]byte, error) {
		return driver.ReadAssetFile(ctx, root, path)
	}
}

// assetReaderProgress locates the project resources for a headless app and
// reports chunked byte progress to Scope.ReadAssetWith.
func assetReaderProgress() func(context.Context, string, func(loaded, total int64)) ([]byte, error) {
	root, ok := assetRoot()
	if !ok {
		return nil
	}
	return func(ctx context.Context, path string, progress func(loaded, total int64)) ([]byte, error) {
		return driver.ReadAssetFileProgress(ctx, root, path, progress)
	}
}
