//go:build js && wasm

package web

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func clearLocalCrashKeys(id string) {
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return
	}
	prefix := driver.CrashReportKeyPrefix + id + ":"
	var keys []string
	for i := range ls.Get("length").Int() {
		k := ls.Call("key", i).String()
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	for _, k := range keys {
		ls.Call("removeItem", k)
	}
}

func newFakeWebStorage(maxBytes int) (area js.Value, state js.Value) {
	factory := js.Global().Get("Function").New("maxBytes", `
		const data = Object.create(null);
		const state = {
			data,
			maxBytes: maxBytes || 0,
			throwAll: null,
			setErr: null,
		};
		const totalBytes = () => {
			let n = 0;
			for (const k of Object.keys(data)) n += k.length + String(data[k]).length;
			return n;
		};
		const area = {
			get length() {
				if (state.throwAll) throw state.throwAll;
				return Object.keys(data).length;
			},
			key(i) {
				if (state.throwAll) throw state.throwAll;
				const ks = Object.keys(data).sort();
				return i >= 0 && i < ks.length ? ks[i] : null;
			},
			getItem(k) {
				if (state.throwAll) throw state.throwAll;
				return Object.prototype.hasOwnProperty.call(data, k) ? data[k] : null;
			},
			setItem(k, v) {
				if (state.throwAll) throw state.throwAll;
				if (state.setErr) throw state.setErr;
				const s = String(v);
				if (state.maxBytes > 0) {
					const prev = Object.prototype.hasOwnProperty.call(data, k) ? k.length + String(data[k]).length : 0;
					if (totalBytes() - prev + k.length + s.length > state.maxBytes) {
						const err = new Error("The quota has been exceeded.");
						err.name = "QuotaExceededError";
						throw err;
					}
				}
				data[k] = s;
			},
			removeItem(k) {
				if (state.throwAll) throw state.throwAll;
				delete data[k];
			},
		};
		return { area, state };
	`)
	res := factory.Invoke(maxBytes)
	return res.Get("area"), res.Get("state")
}

func TestWebCrashReportsPersistAcrossRestartAndIsolateFromStorage(t *testing.T) {
	if !js.Global().Get("localStorage").Truthy() {
		t.Skip("needs browser localStorage")
	}
	const appID = "dev.example.webcrash"
	const otherID = "dev.example.webcrash.other"
	clearLocalCrashKeys(appID)
	clearLocalCrashKeys(otherID)
	t.Cleanup(func() {
		clearLocalCrashKeys(appID)
		clearLocalCrashKeys(otherID)
	})

	// Launch 1 records a Go panic crash and an ordinary app storage value.
	launch1 := newCrashReportStore(appID, "launch-1")
	otherLaunch := newCrashReportStore(otherID, "other-1")
	if err := launch1.Record("web", "1.2.3", "42", "go", "panic: web boom\n\ngoroutine 1 [running]:\nmain.main()"); err != nil {
		t.Fatalf("launch1.Record: %v", err)
	}
	if err := otherLaunch.Record("web", "9.9.9", "9", "go", "other app crash"); err != nil {
		t.Fatalf("otherLaunch.Record: %v", err)
	}

	// Live launch must not report its own in-flight crash yet.
	if pending, err := launch1.Pending(); err != nil || len(pending) != 0 {
		t.Fatalf("launch1.Pending() = (%v, %v), want empty", pending, err)
	}

	// App KV storage must neither see nor clear crash reports.
	kv := newLocalStorage(appID)
	t.Cleanup(kv.close)
	launch2 := newCrashReportStore(appID, "launch-2")
	root := core.NewRoot(core.RootOptions{
		Storage:      engine.NewStorage(kv),
		CrashReports: engine.WrapCrashReportStore(launch2),
	})
	defer root.Dispose()

	if err := root.Storage().SetItem("note", "hello"); err != nil {
		t.Fatalf("Storage.SetItem: %v", err)
	}
	root.Storage().Clear()

	// Next launch sees the prior launch's crash report intact.
	reports, err := root.CrashReports()
	if err != nil || len(reports) != 1 {
		t.Fatalf("Scope.CrashReports() = (%v, %v), want 1 report", reports, err)
	}
	r := reports[0]
	if r.Platform != "web" || r.Version != "1.2.3" || r.Build != "42" || r.Kind != "go" || r.Time.IsZero() {
		t.Fatalf("unexpected CrashReport metadata: %+v", r)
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
	if string(body) != "panic: web boom\n\ngoroutine 1 [running]:\nmain.main()" {
		t.Fatalf("trace = %q", string(body))
	}

	// Acknowledge removes the report idempotently and Open then returns fs.ErrNotExist.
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

	// Other app's crash report remains untouched.
	otherNext := newCrashReportStore(otherID, "other-2")
	if reports, err := otherNext.Pending(); err != nil || len(reports) != 1 {
		t.Fatalf("other app Pending() = (%v, %v), want 1", reports, err)
	}
}

func TestWebCrashReportsCapQuotaAndUnavailable(t *testing.T) {
	t.Run("cap and oldest-first ordering", func(t *testing.T) {
		area, _ := newFakeWebStorage(0)
		s1 := newCrashReportStoreWithStorage(area, "dev.cap", "l1")
		for i := 1; i <= driver.MaxCrashReports+3; i++ {
			if err := s1.Record("web", "1.0.0", "5", "js", fmt.Sprintf("err #%d", i)); err != nil {
				t.Fatalf("Record %d: %v", i, err)
			}
		}
		s2 := newCrashReportStoreWithStorage(area, "dev.cap", "l2")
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
			want := fmt.Sprintf("err #%d", i+4)
			if string(body) != want {
				t.Fatalf("report[%d] = %q, want %q", i, string(body), want)
			}
		}
	})

	t.Run("quota exceeded evicts oldest and degrades gracefully", func(t *testing.T) {
		area, state := newFakeWebStorage(0)
		s1 := newCrashReportStoreWithStorage(area, "dev.quota", "l1")
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("a", 500)); err != nil {
			t.Fatalf("Record 1: %v", err)
		}
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("b", 500)); err != nil {
			t.Fatalf("Record 2: %v", err)
		}
		// Cap storage right at current usage so writing a third requires evicting oldest.
		used := 0
		keys := js.Global().Get("Object").Call("keys", state.Get("data"))
		for i := range keys.Length() {
			k := keys.Index(i).String()
			used += len(k) + len(state.Get("data").Get(k).String())
		}
		state.Set("maxBytes", used)
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("c", 500)); err != nil {
			t.Fatalf("Record 3 under quota: %v", err)
		}
		s2 := newCrashReportStoreWithStorage(area, "dev.quota", "l2")
		reports, err := s2.Pending()
		if err != nil || len(reports) == 0 {
			t.Fatalf("Pending = (%v, %v), want >= 1", reports, err)
		}
		rc, _ := s2.Open(reports[len(reports)-1].ID)
		body, _ := io.ReadAll(rc)
		rc.Close()
		if string(body) != strings.Repeat("c", 500) {
			t.Fatalf("newest report body mismatch: len=%d", len(body))
		}

		// Permanent QuotaExceededError degrades without panicking.
		qErr := js.Global().Get("Error").New("QuotaExceededError")
		state.Set("setErr", qErr)
		if err := s1.Record("web", "1.0", "1", "go", "cannot fit"); err == nil {
			t.Fatal("Record succeeded under permanent quota failure, want error")
		}
	})

	t.Run("disabled storage degrades gracefully", func(t *testing.T) {
		area, state := newFakeWebStorage(0)
		state.Set("throwAll", js.Global().Get("Error").New("SecurityError: storage disabled"))
		s := newCrashReportStoreWithStorage(area, "dev.disabled", "l1")
		if err := s.Record("web", "1.0", "1", "go", "trace"); err == nil {
			t.Fatal("Record succeeded when storage throws SecurityError, want error")
		}
		root := core.NewRoot(core.RootOptions{CrashReports: engine.WrapCrashReportStore(s)})
		defer root.Dispose()
		if reports, err := root.CrashReports(); err != nil || len(reports) != 0 {
			t.Fatalf("CrashReports on disabled storage = (%v, %v), want empty", reports, err)
		}

		nullStore := newCrashReportStoreWithStorage(js.Null(), "dev.null", "l1")
		if reports, err := nullStore.Pending(); err != nil || len(reports) != 0 {
			t.Fatalf("Pending on null storage = (%v, %v), want empty", reports, err)
		}
	})
}

func TestWebCrashListenersCaptureErrorAndRejection(t *testing.T) {
	g := js.Global()
	if g.Get("addEventListener").Type() != js.TypeFunction || g.Get("ErrorEvent").IsUndefined() {
		t.Skip("needs browser event APIs")
	}
	area, _ := newFakeWebStorage(0)
	s1 := newCrashReportStoreWithStorage(area, "dev.events", "l1")
	stop := installCrashListeners(s1, "3.1.0", "77")
	defer stop()

	// Dispatch an ErrorEvent directly onto window.
	errObj := g.Get("Error").New("uncaught widget boom")
	ev := g.Get("ErrorEvent").New("error", map[string]any{
		"message":  "uncaught widget boom",
		"filename": "app.js",
		"lineno":   12,
		"colno":    4,
		"error":    errObj,
	})
	g.Call("dispatchEvent", ev)

	// Dispatch a synthetic unhandledrejection CustomEvent carrying reason.
	rej := g.Get("Event").New("unhandledrejection")
	rej.Set("reason", g.Get("Error").New("async failure"))
	g.Call("dispatchEvent", rej)

	stop()

	// Further events after cleanup are not recorded.
	ev2 := g.Get("ErrorEvent").New("error", map[string]any{"message": "after stop"})
	g.Call("dispatchEvent", ev2)

	s2 := newCrashReportStoreWithStorage(area, "dev.events", "l2")
	root := core.NewRoot(core.RootOptions{CrashReports: engine.WrapCrashReportStore(s2)})
	defer root.Dispose()
	reports, err := root.CrashReports()
	if err != nil || len(reports) != 2 {
		t.Fatalf("CrashReports() = (%v, %v), want 2 reports", reports, err)
	}
	for i, r := range reports {
		if r.Platform != "web" || r.Version != "3.1.0" || r.Build != "77" || r.Kind != "js" || r.Time.IsZero() {
			t.Fatalf("report[%d] metadata = %+v", i, r)
		}
	}
	r0, _ := reports[0].Open()
	b0, _ := io.ReadAll(r0)
	r0.Close()
	if !strings.Contains(string(b0), "uncaught widget boom") {
		t.Fatalf("report[0] body = %q", string(b0))
	}
	r1, _ := reports[1].Open()
	b1, _ := io.ReadAll(r1)
	r1.Close()
	if !strings.Contains(string(b1), "Unhandled promise rejection") || !strings.Contains(string(b1), "async failure") {
		t.Fatalf("report[1] body = %q", string(b1))
	}
}
