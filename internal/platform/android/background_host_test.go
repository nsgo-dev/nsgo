//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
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

// TestConnectBackgroundRefreshStorageDataDirAndSecretsWithoutSurface verifies
// that a viewless Android background refresh run can read and write Storage,
// DataDir and Secrets (via msgSecret/msgSecretReply over the pipe) without any
// attached surface or started UI engine.
func TestConnectBackgroundRefreshStorageDataDirAndSecretsWithoutSurface(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(backgroundRefreshEnv, "1")
	t.Setenv("NSGO_DATA_DIR", dir)

	// Seed a file in DataDir and a value in storage.json as a prior foreground run would.
	if err := os.WriteFile(filepath.Join(dir, "config.txt"), []byte("v1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "storage.json"), []byte(`{"cluster":"prod"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	s := &surface{out: w}
	s.connectBackgroundRefresh()
	defer func() {
		driver.ConnectBackgroundRefresh(nil)
		if s.background != nil {
			s.background.close()
		}
		s.secrets.close()
	}()

	var gotDir, gotCluster, gotFile, gotSecret string
	core.OnBackgroundRefresh(func(br *core.BackgroundRefresh) error {
		gotDir = br.DataDir()
		raw, err := os.ReadFile(filepath.Join(gotDir, "config.txt"))
		if err != nil {
			return err
		}
		gotFile = string(raw)

		var ok bool
		gotCluster, ok = br.Storage().GetItem("cluster")
		if !ok {
			return errors.New("cluster missing from Storage")
		}
		if err := br.Storage().SetItem("checked", "yes"); err != nil {
			return err
		}

		tok, ok, err := br.Secrets().Get("token")
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("token missing from Secrets")
		}
		gotSecret = tok
		return nil
	})
	defer core.OnBackgroundRefresh(nil)

	s.background.report([]byte(`{"op":"run","run":99}`))

	wire := bufio.NewReader(r)
	// First message on the pipe must be msgSecret for "token".
	kind, payload, err := readMessage(wire)
	if err != nil {
		t.Fatalf("readMessage(secret): %v", err)
	}
	if kind != msgSecret {
		t.Fatalf("got kind=%d, want msgSecret (%d)", kind, msgSecret)
	}
	rd := reader{payload}
	reqID := rd.u32()
	op := rd.byte()
	svc := rd.str()
	acct := rd.str()
	_ = rd.str()
	if op != secretRead || svc == "" || acct != "token" {
		t.Fatalf("msgSecret = (op=%d svc=%q acct=%q), want read token", op, svc, acct)
	}

	// Simulate Java ProcessHandler answering msgSecret with msgSecretReply.
	var reply writer
	reply.u32(reqID)
	reply.str("")
	reply.byte(1)
	reply.str("android-secret")
	repReader := reader{reply.buf}
	s.secretReply(&repReader)

	// Next message must be extBackgroundRefresh done ok=true.
	kind, payload, err = readMessage(wire)
	if err != nil {
		t.Fatalf("readMessage(done): %v", err)
	}
	if kind != msgExtended || len(payload) < 2 || payload[0] != extBackgroundRefresh {
		t.Fatalf("got kind=%d payload=%x, want msgExtended extBackgroundRefresh", kind, payload)
	}
	var cmd backgroundCommand
	if err := json.Unmarshal(payload[1:], &cmd); err != nil {
		t.Fatalf("invalid done JSON: %v", err)
	}
	if cmd.Op != "done" || cmd.Run != 99 || !cmd.OK {
		t.Fatalf("got %+v, want {Op:done Run:99 OK:true}", cmd)
	}

	if gotDir != dir || gotFile != "v1" || gotCluster != "prod" || gotSecret != "android-secret" {
		t.Errorf("got dir=%q file=%q cluster=%q secret=%q", gotDir, gotFile, gotCluster, gotSecret)
	}

	// Verify the write persisted to storage.json and is visible through engine.OpenFileStorage.
	engine.SyncStorage()
	disk, err := os.ReadFile(filepath.Join(dir, "storage.json"))
	if err != nil {
		t.Fatalf("read storage.json: %v", err)
	}
	var stored map[string]string
	if err := json.Unmarshal(disk, &stored); err != nil {
		t.Fatalf("unmarshal storage.json: %v", err)
	}
	if stored["cluster"] != "prod" || stored["checked"] != "yes" {
		t.Errorf("storage.json = %v, want cluster=prod checked=yes", stored)
	}
}
