package nsgotest

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// updateDownload is what carries out the update download the app starts now (core.RootOptions.UpdateDownload): the test's DownloadUpdate, read here on the test's goroutine, or one that succeeds at once. A downloader the process has, as NSGo's own tests set one, comes before that default.
func (a *App) updateDownload() func(context.Context, core.UpdateCheck, string, func(core.UpdateDownloadProgress)) (string, error) {
	answer, ended := a.DownloadUpdate, a.t.Context()
	if answer == nil && driver.UpdateDownload != nil {
		return nil
	}
	return func(ctx context.Context, update core.UpdateCheck, dir string, progress func(core.UpdateDownloadProgress)) (string, error) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(ended, cancel)
		defer stop()
		if answer != nil {
			if err := answer(ctx, update, func(loaded, total int64) {
				progress(core.UpdateDownloadProgress{Loaded: loaded, Total: total})
			}); err != nil {
				return "", err
			}
		}
		// A test that ended removes the app's directories.
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
		url, _, _ := strings.Cut(update.Download, "?")
		staged := filepath.Join(dir, path.Base(url))
		return staged, os.WriteFile(staged, nil, 0o600)
	}
}
