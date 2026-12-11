//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestConnectBackgroundRefreshWorksWithoutSurface verifies that a headless cold start
// (NSGO_BACKGROUND_REFRESH=1 with no prior msgEnvironment or msgEngineHandshake)
// enables extended messages so extBackgroundRefresh commands (done, notify, schedule)
// are written to the runtime pipe rather than failing with ErrBackgroundRefreshUnavailable.
func TestConnectBackgroundRefreshWorksWithoutSurface(t *testing.T) {
	t.Setenv(backgroundRefreshEnv, "1")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	s := surface{out: w}
	s.connectBackgroundRefresh()
	defer func() {
		driver.ConnectBackgroundRefresh(nil)
		if s.background != nil {
			s.background.close()
		}
	}()
	if s.background == nil {
		t.Fatal("connectBackgroundRefresh left s.background nil with NSGO_BACKGROUND_REFRESH=1")
	}

	driver.SetBackgroundRefresh(func(ctx context.Context, h *driver.BackgroundRefreshHost) error {
		return nil
	})
	defer driver.SetBackgroundRefresh(nil)

	s.background.report([]byte(`{"op":"run","run":42}`))

	wire := bufio.NewReader(r)
	kind, payload, err := readMessage(wire)
	if err != nil {
		t.Fatalf("readMessage: %v", err)
	}
	if kind != msgExtended || len(payload) < 2 || payload[0] != extBackgroundRefresh {
		t.Fatalf("got kind=%d payload=%x, want msgExtended extBackgroundRefresh", kind, payload)
	}
	var cmd backgroundCommand
	if err := json.Unmarshal(payload[1:], &cmd); err != nil {
		t.Fatalf("invalid extBackgroundRefresh JSON %q: %v", payload[1:], err)
	}
	if cmd.Op != "done" || cmd.Run != 42 || !cmd.OK {
		t.Fatalf("got %+v, want {Op:done Run:42 OK:true}", cmd)
	}
}
