// Command androidbackground records which Go process scheduled a refresh and which ran it after the activity was gone.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func record(dir, name, value string) {
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
		panic(err)
	}
}

func main() {
	pid := strconv.Itoa(os.Getpid())
	var builtView atomic.Bool
	core.OnBackgroundRefresh(func(r *core.BackgroundRefresh) error {
		// The first periodic run can start immediately in the scheduling process. Only a run without a view should leave evidence for the cold-start check.
		if builtView.Load() {
			return nil
		}
		record(r.DataDir(), "started", pid)
		select {
		case <-r.Context().Done():
			record(r.DataDir(), "stopped", pid+" "+r.Context().Err().Error())
			return r.Context().Err()
		case <-time.After(time.Minute):
			return fmt.Errorf("JobScheduler did not stop the refresh")
		}
	})
	nsgo.Run(func(cx *core.Scope) core.Node {
		builtView.Store(true)
		cx.Post(func() {
			if err := core.ScheduleBackgroundRefresh(time.Hour); err != nil {
				record(cx.DataDir(), "scheduled", err.Error())
				return
			}
			record(cx.DataDir(), "scheduled", pid)
		})
		return core.View{}
	})
}
