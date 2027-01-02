package core

import (
	"errors"
	"io"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeCrashKV struct {
	data map[string]string
}

func (f *fakeCrashKV) Keys() ([]string, error) {
	out := make([]string, 0, len(f.data))
	for k := range f.data {
		out = append(out, k)
	}
	slices.Sort(out)
	return out, nil
}

func (f *fakeCrashKV) Get(key string) (string, bool, error) {
	v, ok := f.data[key]
	return v, ok, nil
}

func (f *fakeCrashKV) Set(key, value string) error {
	f.data[key] = value
	return nil
}

func (f *fakeCrashKV) Remove(key string) error {
	delete(f.data, key)
	return nil
}

type testCrashStoreAdapter struct {
	store driver.CrashReportStore
}

func (a testCrashStoreAdapter) Pending() ([]StoredCrashReport, error) {
	reports, err := a.store.Pending()
	if err != nil || len(reports) == 0 {
		return nil, err
	}
	out := make([]StoredCrashReport, 0, len(reports))
	for _, r := range reports {
		out = append(out, StoredCrashReport{
			ID:       r.ID,
			Platform: r.Platform,
			Version:  r.Version,
			Build:    r.Build,
			Kind:     r.Kind,
			Time:     r.Time,
		})
	}
	return out, nil
}

func (a testCrashStoreAdapter) Open(id string) (io.ReadCloser, error) { return a.store.Open(id) }
func (a testCrashStoreAdapter) Acknowledge(id string) error           { return a.store.Acknowledge(id) }

func TestScopeCrashReportsUsesStore(t *testing.T) {
	kv := &fakeCrashKV{data: map[string]string{}}
	prev := driver.NewKVCrashReportStore(kv, "dev.example.web", "launch-prev")
	if err := prev.Record("web", "1.4.0", "99", "go", "panic: crash in prior launch\n\ngoroutine 1 [running]:"); err != nil {
		t.Fatalf("Record: %v", err)
	}

	next := driver.NewKVCrashReportStore(kv, "dev.example.web", "launch-next")
	root := NewRoot(RootOptions{CrashReports: testCrashStoreAdapter{next}})
	defer root.Dispose()

	reports, err := root.CrashReports()
	if err != nil || len(reports) != 1 {
		t.Fatalf("CrashReports() = (%v, %v), want 1 report", reports, err)
	}
	r := reports[0]
	if r.Platform != "web" || r.Version != "1.4.0" || r.Build != "99" || r.Kind != "go" || r.Time.IsZero() || time.Since(r.Time) < -time.Minute {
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
	if string(body) != "panic: crash in prior launch\n\ngoroutine 1 [running]:" {
		t.Fatalf("trace = %q", string(body))
	}
	if err := r.Acknowledge(); err != nil {
		t.Fatalf("Acknowledge: %v", err)
	}
	if err := r.Acknowledge(); err != nil {
		t.Fatalf("second Acknowledge: %v", err)
	}
	if reports, err := root.CrashReports(); err != nil || len(reports) != 0 {
		t.Fatalf("CrashReports after Acknowledge = (%v, %v), want empty", reports, err)
	}
	if _, err := r.Open(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Open after Acknowledge = %v, want fs.ErrNotExist", err)
	}
}
