// Command backgroundtime checks core.Scope.HoldBackgroundTime where iOS really suspends apps; README.md says how.
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	hold := flag.Bool("hold", true, "hold background time while the work goes on off the screen")
	work := flag.Duration("work", 15*time.Second, "how long the work lasts after the app leaves the screen")
	server := flag.String("server", "", "address whose connection ending is the work, instead of -work")
	flag.Parse()
	nsgo.Run(func(cx *core.Scope) core.Node {
		log := logger(cx.DataDir())
		log("start pid=%d hold=%t", os.Getpid(), *hold)
		// iOS grants a provisional permission without asking, so no one needs to press the prompt.
		allowNotifications(func(ok bool) { log("notifications allowed=%t", ok) })
		go func() {
			for range time.Tick(time.Second) {
				log("tick remaining=%s", remaining())
			}
		}()

		running := core.NewSignal(cx, false)
		run := 0
		begin := func() {
			run++
			id := fmt.Sprintf("work-%d", run)
			log("begin %s", id)
			running.Set(true)
			go func() {
				wait(*server, *work)
				cx.Post(func() {
					log("end %s", id)
					cx.ShowNotification(core.Notification{ID: id, Title: id + " ended"}, func(shown bool) {
						log("notified %s shown=%t", id, shown)
						delivered(func(ids string) { log("delivered %s", ids) })
					})
					running.Set(false)
				})
			}()
		}
		shown := false // a launch starts in the background
		cx.Effect(func() {
			state := cx.Env().Lifecycle()
			log("lifecycle %s", state)
			shown = shown || state == core.LifecycleActive
			if shown && state == core.LifecycleBackground && !running.GetUntracked() {
				begin()
			}
		})
		cx.Effect(func() {
			if *hold && running.Get() && cx.Env().Lifecycle() == core.LifecycleBackground {
				log("hold")
				cx.HoldBackgroundTime("background time fixture", func() {
					log("expired remaining=%s", remaining())
					id := fmt.Sprintf("expired-%d", run)
					cx.ShowNotification(core.Notification{ID: id, Title: "The time ran out"}, func(shown bool) { log("notified %s shown=%t", id, shown) })
				})
			}
		})
		return core.Text{Content: "Background time fixture"}
	})
}

// wait returns once the work is over.
func wait(server string, work time.Duration) {
	if server == "" {
		time.Sleep(work)
		return
	}
	if conn, err := net.Dial("tcp", server); err == nil {
		_, _ = io.Copy(io.Discard, conn)
		_ = conn.Close()
	}
}

// logger appends timed lines to log.txt in dir, from any goroutine.
func logger(dir string) func(format string, args ...any) {
	_ = os.MkdirAll(dir, 0o700)
	f, err := os.OpenFile(filepath.Join(dir, "log.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	var mu sync.Mutex
	return func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	}
}
