// Command appintents shows what Siri, the Shortcuts app and Spotlight send an app, across its runs.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/widget"
)

const id = "dev.nsgo.appintents"

var (
	mu   sync.Mutex
	show = func(string) {} // gives the window the log, once there is one
)

// record appends a line to the app's log, which outlives its processes, and returns how many intents and links it holds.
func record(format string, args ...any) int {
	mu.Lock()
	defer mu.Unlock()
	dir := core.AppDirs(id).Data
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	path := filepath.Join(dir, "arrivals.log")
	data, _ := os.ReadFile(path)
	line := fmt.Sprintf("%s pid=%d %s\n", time.Now().Format("15:04:05"), os.Getpid(), fmt.Sprintf(format, args...))
	text := string(data) + line
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		panic(err)
	}
	show(text)
	return strings.Count(text, " intent ") + strings.Count(text, " link ")
}

func main() {
	record("started")
	widget.OnIntent(func(_ context.Context, in widget.Intent) (string, error) {
		return fmt.Sprintf("%d arrived.", record("intent %s", in.ID)), nil
	})
	nsgo.Run(root, nsgo.WindowSize(640, 480))
}

func root(cx *core.Scope) core.Node {
	text := core.NewSignal(cx, "")
	mu.Lock()
	show = func(s string) { cx.Post(func() { text.Set(s) }) }
	mu.Unlock()
	cx.OnOpenLinks(func(links []string) {
		for _, link := range links {
			record("link %s", link)
		}
	})
	if err := core.SetShortcuts(core.Shortcut{ID: "recent", Title: "Recent Note", Icon: "clock", Link: "nsgointents://recent"}); err != nil {
		record("SetShortcuts: %v", err)
	}
	record("window")
	return core.Scroll{Style: core.Style{FlexGrow: 1, Padding: core.All(24)}, Children: []core.Node{
		core.Text{TestID: "arrivals", ContentFunc: text.Get},
	}}
}
