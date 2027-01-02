//go:build js && wasm

package miniprogram

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestMiniProgramCrashReportsPersistAcrossRestartAndIsolateFromStorage(t *testing.T) {
	wx := newFakeWXStorage(map[string]string{
		"nsgo:appA:save": `{"version":0,"value":"chapter-1"}`,
		"nsgo:appB:save": `{"version":0,"value":"other"}`,
	})

	launch1 := newCrashReportStore(wx.api, "appA", "mp-launch-1")
	otherLaunch := newCrashReportStore(wx.api, "appB", "mp-other-1")
	if err := launch1.Record("miniprogram_wechat", "2.1.0", "88", "go", "panic: mp boom\n\ngoroutine 1 [running]:"); err != nil {
		t.Fatalf("launch1.Record: %v", err)
	}
	if err := otherLaunch.Record("miniprogram_wechat", "9.0.0", "1", "js", "other app error"); err != nil {
		t.Fatalf("otherLaunch.Record: %v", err)
	}

	// Current launch hides its own live report.
	if reports, err := launch1.Pending(); err != nil || len(reports) != 0 {
		t.Fatalf("launch1.Pending() = (%v, %v), want empty", reports, err)
	}

	// Simulated restart: Scope.Storage Clear() must leave crash reports untouched.
	launch2 := newCrashReportStore(wx.api, "appA", "mp-launch-2")
	root := core.NewRoot(core.RootOptions{
		Storage:      engine.NewStorage(&storage{api: wx.api, prefix: "nsgo:appA:"}),
		CrashReports: engine.WrapCrashReportStore(launch2),
	})
	defer root.Dispose()

	root.Storage().Clear()
	if err := root.Storage().Err(); err != nil {
		t.Fatalf("Storage.Clear Err = %v", err)
	}

	reports, err := root.CrashReports()
	if err != nil || len(reports) != 1 {
		t.Fatalf("Scope.CrashReports() = (%v, %v), want 1 report", reports, err)
	}
	r := reports[0]
	if r.Platform != "miniprogram_wechat" || r.Version != "2.1.0" || r.Build != "88" || r.Kind != "go" || r.Time.IsZero() {
		t.Fatalf("unexpected CrashReport fields: %+v", r)
	}
	rc, err := r.Open()
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	body, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(body) != "panic: mp boom\n\ngoroutine 1 [running]:" {
		t.Fatalf("body = %q", string(body))
	}

	// Acknowledge removes idempotently and Open afterwards returns fs.ErrNotExist.
	for range 2 {
		if err := r.Acknowledge(); err != nil {
			t.Fatalf("Acknowledge: %v", err)
		}
	}
	if reports, err := root.CrashReports(); err != nil || len(reports) != 0 {
		t.Fatalf("CrashReports after Acknowledge = (%v, %v), want empty", reports, err)
	}
	if _, err := r.Open(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Open after Acknowledge = %v, want fs.ErrNotExist", err)
	}

	// Other app's crash report and KV storage stay intact.
	if got := wx.rawData()["nsgo:appB:save"]; got != `{"version":0,"value":"other"}` {
		t.Fatalf("appB storage disturbed: %q", got)
	}
	otherNext := newCrashReportStore(wx.api, "appB", "mp-other-2")
	if reports, err := otherNext.Pending(); err != nil || len(reports) != 1 {
		t.Fatalf("other app Pending = (%v, %v), want 1", reports, err)
	}
}

func TestMiniProgramCrashReportsCapQuotaAndUnavailable(t *testing.T) {
	t.Run("cap and oldest-first ordering", func(t *testing.T) {
		wx := newFakeWXStorage(nil)
		s1 := newCrashReportStore(wx.api, "game", "g1")
		for i := 1; i <= driver.MaxCrashReports+2; i++ {
			if err := s1.Record("minigame_wechat", "1.0.0", "3", "js", fmt.Sprintf("onError #%d", i)); err != nil {
				t.Fatalf("Record %d: %v", i, err)
			}
		}
		s2 := newCrashReportStore(wx.api, "game", "g2")
		root := core.NewRoot(core.RootOptions{CrashReports: engine.WrapCrashReportStore(s2)})
		defer root.Dispose()
		reports, err := root.CrashReports()
		if err != nil || len(reports) != driver.MaxCrashReports {
			t.Fatalf("CrashReports() = (%d, %v), want %d", len(reports), err, driver.MaxCrashReports)
		}
		for i, r := range reports {
			rc, err := r.Open()
			if err != nil {
				t.Fatalf("Open[%d]: %v", i, err)
			}
			body, _ := io.ReadAll(rc)
			rc.Close()
			want := fmt.Sprintf("onError #%d", i+3)
			if string(body) != want {
				t.Fatalf("report[%d] = %q, want %q", i, string(body), want)
			}
		}
	})

	t.Run("quota exceeded and unavailable storage degrade gracefully", func(t *testing.T) {
		wx := newFakeWXStorage(nil)
		s1 := newCrashReportStore(wx.api, "game", "g1")
		wx.state.Set("setErr", wxErrMsgObj("setStorageSync:fail exceed storage max size"))
		if err := s1.Record("miniprogram_douyin", "1.0", "1", "go", "panic: oom"); err == nil {
			t.Fatal("Record succeeded when setStorageSync exceeded quota, want error")
		}

		wx.state.Set("setErr", js.Null())
		wx.state.Set("infoErr", wxErrMsgObj("getStorageInfoSync:fail storage unavailable"))
		root := core.NewRoot(core.RootOptions{CrashReports: engine.WrapCrashReportStore(s1)})
		defer root.Dispose()
		if reports, err := root.CrashReports(); err != nil || len(reports) != 0 {
			t.Fatalf("CrashReports on unavailable storage = (%v, %v), want empty", reports, err)
		}

		undefStore := newCrashReportStore(js.Undefined(), "game", "g1")
		if err := undefStore.Record("miniprogram_alipay", "1.0", "1", "js", "err"); err == nil {
			t.Fatal("Record on undefined api succeeded, want error")
		}
		if reports, err := undefStore.Pending(); err != nil || len(reports) != 0 {
			t.Fatalf("Pending on undefined api = (%v, %v), want empty", reports, err)
		}
	})
}
