package android

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestBackgroundRefreshCommandsAndRuns drives the Android host of core's background refresh as BackgroundRefreshService does: a schedule and its cancel, a run whose handler shows a notification the runtime answers, and a run the system stops.
func TestBackgroundRefreshCommandsAndRuns(t *testing.T) {
	var mu sync.Mutex
	var sent []backgroundCommand
	commands := make(chan backgroundCommand, 16)
	b := newBackgroundRefresh(func(msg []byte) error {
		var c backgroundCommand
		if err := json.Unmarshal(msg, &c); err != nil {
			t.Errorf("command %s: %v", msg, err)
		}
		mu.Lock()
		sent = append(sent, c)
		mu.Unlock()
		commands <- c
		return nil
	})
	host := b.host()
	if err := host.Schedule(30 * time.Minute); err != nil {
		t.Fatal(err)
	}
	if c := <-commands; c.Op != "schedule" || c.Interval != (30*time.Minute).Milliseconds() {
		t.Errorf("schedule sent %+v", c)
	}
	if err := host.Cancel(); err != nil {
		t.Fatal(err)
	}
	if c := <-commands; c.Op != "cancel" {
		t.Errorf("cancel sent %+v", c)
	}

	disconnect, ok := driver.ConnectBackgroundRefreshTest(host)
	if !ok {
		t.Fatal("another test owns background refresh")
	}
	defer disconnect()
	stopped := make(chan struct{})
	driver.SetBackgroundRefresh(func(ctx context.Context, h *driver.BackgroundRefreshHost) error {
		shown, err := h.Notify(ctx, driver.Notification{ID: "cluster:prod", Title: "prod", At: time.UnixMilli(1_900_000_000_000),
			Actions: []driver.NotificationAction{{ID: "open", Title: "Open"}}})
		if err != nil || !shown {
			return errors.New("not shown")
		}
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	defer driver.SetBackgroundRefresh(nil)

	b.report([]byte(`{"op":"run","run":7}`))
	c := <-commands
	if c.Op != "notify" || c.ID != "cluster:prod" || c.At != 1_900_000_000_000 || !strings.Contains(c.Actions, `"id":"open"`) || c.Seq == 0 {
		t.Fatalf("notify sent %+v", c)
	}
	b.report([]byte(`{"op":"notified","seq":` + jsonNumber(c.Seq) + `,"shown":true}`))
	b.report([]byte(`{"op":"stop","run":7}`))
	<-stopped
	if c := <-commands; c.Op != "done" || c.Run != 7 || c.OK {
		t.Errorf("a stopped run ended with %+v", c)
	}
}

func jsonNumber(n uint64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// TestBackgroundRefreshJavaRuntime holds BackgroundRefreshService to what the Go host expects of it: the environment variable that connects the host, the engine routing its commands, the process launch the service shares with NsgoView, and a periodic job that waits for a network.
func TestBackgroundRefreshJavaRuntime(t *testing.T) {
	testhost.RequireSource(t)
	read := func(name string) string {
		data, err := os.ReadFile("java/dev/oneo/nsgo/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	service, engine, view := read("BackgroundRefreshService.java"), read("NsgoEngine.java"), read("NsgoView.java")
	for _, want := range []string{`"` + backgroundRefreshEnv + `"`, "setPeriodic(", "NETWORK_TYPE_ANY", "NsgoView.processBuilder(", "serveWithoutSurface()", "NsgoEngine.running()", "Protocol.BACKGROUND_REFRESH"} {
		if !strings.Contains(service, want) {
			t.Errorf("BackgroundRefreshService.java lacks %s", want)
		}
	}
	for _, want := range []string{"Protocol.EXT_BACKGROUND_REFRESH", "BackgroundRefreshService.message(", "BackgroundRefreshService.ownerEnded(this)"} {
		if !strings.Contains(engine, want) {
			t.Errorf("NsgoEngine.java lacks %s", want)
		}
	}
	if !strings.Contains(view, "BackgroundRefreshService.prepare(context, builder)") {
		t.Error("NsgoView.processBuilder does not tell the process of BackgroundRefreshService")
	}
}
