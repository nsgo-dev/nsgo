package driver

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

type memCrashKV struct {
	data      map[string]string
	maxBytes  int
	keysErr   error
	getErr    error
	setErr    error
	removeErr error
}

func newMemCrashKV() *memCrashKV {
	return &memCrashKV{data: map[string]string{}}
}

func (m *memCrashKV) totalBytes() int {
	n := 0
	for k, v := range m.data {
		n += len(k) + len(v)
	}
	return n
}

func (m *memCrashKV) Keys() ([]string, error) {
	if m.keysErr != nil {
		return nil, m.keysErr
	}
	keys := make([]string, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys, nil
}

func (m *memCrashKV) Get(key string) (string, bool, error) {
	if m.getErr != nil {
		return "", false, m.getErr
	}
	v, ok := m.data[key]
	return v, ok, nil
}

func (m *memCrashKV) Set(key, value string) error {
	if m.setErr != nil {
		return m.setErr
	}
	if m.maxBytes > 0 {
		prev := 0
		if old, ok := m.data[key]; ok {
			prev = len(key) + len(old)
		}
		if m.totalBytes()-prev+len(key)+len(value) > m.maxBytes {
			return errors.New("QuotaExceededError")
		}
	}
	m.data[key] = value
	return nil
}

func (m *memCrashKV) Remove(key string) error {
	if m.removeErr != nil {
		return m.removeErr
	}
	delete(m.data, key)
	return nil
}

func TestKVCrashReportStorePersistAcrossRestartAndAcknowledge(t *testing.T) {
	kv := newMemCrashKV()
	kv.data["nsgo:dev.app:pref"] = "keep"
	kv.data["nsgo-crash:dev.other:1"] = `{"platform":"web","version":"9.0","build":"9","kind":"go","time":1700000000000,"launch":"other"}` + "\nother trace"

	launch1 := NewKVCrashReportStore(kv, "dev.app", "launch-1")
	t0 := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	launch1.now = func() time.Time { return t0 }

	if err := launch1.Record("web", "1.2.3", "42", "go", "panic: boom\n\ngoroutine 1 [running]:\nmain.main()"); err != nil {
		t.Fatalf("Record: %v", err)
	}

	// Current launch skips its own live reports.
	if got, err := launch1.Pending(); err != nil || len(got) != 0 {
		t.Fatalf("launch1 Pending() = (%v, %v), want empty", got, err)
	}

	// Next launch sees the stored report repeatedly until acknowledged.
	launch2 := NewKVCrashReportStore(kv, "dev.app", "launch-2")
	for range 2 {
		reports, err := launch2.Pending()
		if err != nil || len(reports) != 1 {
			t.Fatalf("launch2 Pending() = (%v, %v), want 1 report", reports, err)
		}
		r := reports[0]
		if r.Platform != "web" || r.Version != "1.2.3" || r.Build != "42" || r.Kind != "go" || !r.Time.Equal(t0) {
			t.Fatalf("unexpected report metadata: %+v", r)
		}
		rc, err := launch2.Open(r.ID)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		if got := string(body); got != "panic: boom\n\ngoroutine 1 [running]:\nmain.main()" {
			t.Fatalf("body = %q", got)
		}
	}

	reports, _ := launch2.Pending()
	id := reports[0].ID
	for range 2 {
		if err := launch2.Acknowledge(id); err != nil {
			t.Fatalf("Acknowledge: %v", err)
		}
	}
	if got, err := launch2.Pending(); err != nil || len(got) != 0 {
		t.Fatalf("Pending after Acknowledge = (%v, %v), want empty", got, err)
	}
	if _, err := launch2.Open(id); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Open after Acknowledge = %v, want fs.ErrNotExist", err)
	}
	if kv.data["nsgo:dev.app:pref"] != "keep" {
		t.Fatal("app storage key was disturbed")
	}
	if _, ok := kv.data["nsgo-crash:dev.other:1"]; !ok {
		t.Fatal("other app's crash report was disturbed")
	}
}

func TestKVCrashReportStoreOrderCapAndTruncation(t *testing.T) {
	kv := newMemCrashKV()
	// Add a corrupt entry and a header-only entry to verify cleanup/eviction.
	kv.data["nsgo-crash:dev.app:corrupt"] = "not-json"
	kv.data["nsgo-crash:dev.app:empty"] = `{"platform":"web","version":"1.0","build":"1","kind":"go","time":1700000000000,"launch":"old"}` + "\n"

	base := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	step := 0
	launch1 := NewKVCrashReportStore(kv, "dev.app", "launch-1")
	launch1.now = func() time.Time {
		step++
		return base.Add(time.Duration(step) * time.Second)
	}

	// Record more than MaxCrashReports; oldest must be evicted.
	for i := 1; i <= MaxCrashReports+3; i++ {
		if err := launch1.Record("web", "2.0.0", "10", "js", fmt.Sprintf("crash #%d", i)); err != nil {
			t.Fatalf("Record %d: %v", i, err)
		}
	}

	launch2 := NewKVCrashReportStore(kv, "dev.app", "launch-2")
	reports, err := launch2.Pending()
	if err != nil {
		t.Fatalf("Pending: %v", err)
	}
	if len(reports) != MaxCrashReports {
		t.Fatalf("len(reports) = %d, want %d", len(reports), MaxCrashReports)
	}
	for i, r := range reports {
		rc, err := launch2.Open(r.ID)
		if err != nil {
			t.Fatalf("Open[%d]: %v", i, err)
		}
		body, _ := io.ReadAll(rc)
		rc.Close()
		want := fmt.Sprintf("crash #%d", i+4)
		if string(body) != want {
			t.Fatalf("report[%d] = %q, want %q", i, string(body), want)
		}
		if i > 0 && r.Time.Before(reports[i-1].Time) {
			t.Fatalf("reports not sorted oldest-first: %v < %v", r.Time, reports[i-1].Time)
		}
	}

	// Oversized multi-byte UTF-8 trace truncates cleanly on a rune boundary.
	oversized := strings.Repeat("雪", MaxCrashTraceBytes)
	if err := launch1.Record("web", "2.0.0", "10", "go", oversized); err != nil {
		t.Fatalf("Record oversized: %v", err)
	}
	reports, err = launch2.Pending()
	if err != nil || len(reports) != MaxCrashReports {
		t.Fatalf("Pending after oversized = (%d, %v), want %d", len(reports), err, MaxCrashReports)
	}
	rc, err := launch2.Open(reports[len(reports)-1].ID)
	if err != nil {
		t.Fatalf("Open oversized: %v", err)
	}
	body, _ := io.ReadAll(rc)
	rc.Close()
	if len(body) > MaxCrashTraceBytes {
		t.Fatalf("truncated body len = %d > %d", len(body), MaxCrashTraceBytes)
	}
	if !utf8.Valid(body) {
		t.Fatal("truncated body broke UTF-8 boundary")
	}
	if !strings.HasSuffix(string(body), crashReportTruncatedSuffix) {
		t.Fatalf("truncated body lacks suffix: %q", string(body[max(0, len(body)-32):]))
	}
}

func TestKVCrashReportStoreQuotaAndUnavailableDegradeGracefully(t *testing.T) {
	t.Run("evicts oldest on quota exceeded", func(t *testing.T) {
		kv := newMemCrashKV()
		base := time.Date(2027, 1, 2, 13, 0, 0, 0, time.UTC)
		tick := 0
		s1 := NewKVCrashReportStore(kv, "dev.app", "l1")
		s1.now = func() time.Time {
			tick++
			return base.Add(time.Duration(tick) * time.Second)
		}
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("a", 600)); err != nil {
			t.Fatalf("first Record: %v", err)
		}
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("b", 600)); err != nil {
			t.Fatalf("second Record: %v", err)
		}
		// Tight quota that fits only one 600-byte crash report at a time.
		kv.maxBytes = kv.totalBytes()
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("c", 600)); err != nil {
			t.Fatalf("third Record under quota should evict oldest and succeed: %v", err)
		}
		s2 := NewKVCrashReportStore(kv, "dev.app", "l2")
		reports, err := s2.Pending()
		if err != nil || len(reports) == 0 {
			t.Fatalf("Pending = (%v, %v), want >= 1 report", reports, err)
		}
		rc, err := s2.Open(reports[len(reports)-1].ID)
		if err != nil {
			t.Fatalf("Open newest: %v", err)
		}
		body, _ := io.ReadAll(rc)
		rc.Close()
		if string(body) != strings.Repeat("c", 600) {
			t.Fatalf("newest body mismatch: len=%d", len(body))
		}
	})

	t.Run("fallback compact trace under tight quota", func(t *testing.T) {
		kv := newMemCrashKV()
		kv.maxBytes = FallbackCrashTraceBytes + 512
		s1 := NewKVCrashReportStore(kv, "dev.app", "l1")
		if err := s1.Record("web", "1.0", "1", "go", strings.Repeat("x", FallbackCrashTraceBytes*4)); err != nil {
			t.Fatalf("compact fallback Record failed: %v", err)
		}
		s2 := NewKVCrashReportStore(kv, "dev.app", "l2")
		reports, err := s2.Pending()
		if err != nil || len(reports) != 1 {
			t.Fatalf("Pending = (%v, %v), want 1", reports, err)
		}
		rc, _ := s2.Open(reports[0].ID)
		body, _ := io.ReadAll(rc)
		rc.Close()
		if len(body) > FallbackCrashTraceBytes {
			t.Fatalf("fallback body len = %d > %d", len(body), FallbackCrashTraceBytes)
		}
	})

	t.Run("unavailable storage degrades without panic", func(t *testing.T) {
		kv := newMemCrashKV()
		kv.keysErr = errors.New("SecurityError: storage disabled")
		kv.setErr = errors.New("QuotaExceededError")
		s := NewKVCrashReportStore(kv, "dev.app", "l1")
		if err := s.Record("web", "1.0", "1", "go", "panic: oops"); err == nil {
			t.Fatal("Record succeeded when storage failed, want error")
		}
		if reports, err := s.Pending(); err != nil || len(reports) != 0 {
			t.Fatalf("Pending on unavailable storage = (%v, %v), want (nil, nil)", reports, err)
		}
	})
}
