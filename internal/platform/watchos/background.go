//go:build ios

package watchos

import (
	"os"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var bgRunner *watchBackgroundRunner

func (s *surface) connectBackgroundRefresh() {
	if bgRunner != nil {
		return
	}
	bgRunner = newWatchBackgroundRunner(
		func(delayMs int64) {
			ffi.WatchScheduleRefresh(delayMs)
		},
		func(id uint64) {
			ffi.WatchFinishRefresh(id)
		},
		driver.RunBackgroundRefresh,
	)
	dataDir := func() string {
		dir, _, _ := engine.AppDirs(s.opts.ID)
		if dir != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
		return dir
	}
	store := func() any {
		dir := dataDir()
		if dir == "" {
			return nil
		}
		return engine.OpenFileStorage(dir)
	}
	driver.ConnectBackgroundRefresh(&driver.BackgroundRefreshHost{
		Schedule: bgRunner.Schedule,
		Cancel:   bgRunner.Cancel,
		Notify:   apple.BackgroundRefreshNotify,
		DataDir:  dataDir,
		Store:    store,
		Secrets:  apple.Keychain{},
	})
}

func hostBackgroundRefresh(id uint64) {
	if bgRunner != nil {
		bgRunner.Start(id)
	}
}

func hostBackgroundRefreshStop(id uint64) {
	if bgRunner != nil {
		bgRunner.Stop(id)
	}
}
