package driver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

const (
	// CrashReportKeyPrefix isolates persisted crash reports from Scope.Storage
	// ("nsgo:<id>:") in key-value stores such as Web localStorage and
	// mini-program storage.
	CrashReportKeyPrefix = "nsgo-crash:"
	// MaxCrashReports bounds how many crash reports are kept per app ID.
	MaxCrashReports = 10
	// MaxCrashTraceBytes bounds each persisted crash trace body.
	MaxCrashTraceBytes = 64 * 1024
	// FallbackCrashTraceBytes is the compact trace limit used for one final
	// retry when storage still reports quota exhaustion after evicting older
	// crash reports.
	FallbackCrashTraceBytes = 4 * 1024

	crashReportTruncatedSuffix = "\n... (truncated)"
)

// CrashReport describes a persisted diagnostic kept by an earlier launch on a
// target without a filesystem logs directory.
type CrashReport struct {
	ID       string
	Platform string
	Version  string
	Build    string
	Kind     string
	Time     time.Time
}

// CrashReportStore lists, opens and removes persisted crash reports on targets
// without a filesystem logs directory (such as web and mini programs).
type CrashReportStore interface {
	Pending() ([]CrashReport, error)
	Open(id string) (io.ReadCloser, error)
	Acknowledge(id string) error
}

// CrashReportKV is the synchronous key-value storage primitive behind
// KVCrashReportStore (localStorage on the web, sync storage on mini programs).
type CrashReportKV interface {
	Keys() ([]string, error)
	Get(key string) (value string, ok bool, err error)
	Set(key, value string) error
	Remove(key string) error
}

type kvCrashHeader struct {
	Platform string `json:"platform"`
	Version  string `json:"version"`
	Build    string `json:"build"`
	Kind     string `json:"kind"`
	Time     int64  `json:"time"`
	Launch   string `json:"launch,omitempty"`
}

// KVCrashReportStore persists bounded crash reports in a CrashReportKV store
// under "nsgo-crash:<appID>:". Reports written with the store's current launch
// ID are hidden from Pending until a subsequent launch reads them.
type KVCrashReportStore struct {
	kv            CrashReportKV
	prefix        string
	launch        string
	now           func() time.Time
	seq           atomic.Uint64
	maxReports    int
	maxTraceBytes int
}

var _ CrashReportStore = (*KVCrashReportStore)(nil)

// NewKVCrashReportStore returns a KVCrashReportStore scoped to appID. When
// launchID is empty, a fresh identifier is generated for this launch.
func NewKVCrashReportStore(kv CrashReportKV, appID, launchID string) *KVCrashReportStore {
	if appID == "" {
		appID = "default"
	}
	if launchID == "" {
		launchID = NewCrashLaunchID()
	}
	return &KVCrashReportStore{
		kv:            kv,
		prefix:        CrashReportKeyPrefix + appID + ":",
		launch:        launchID,
		now:           time.Now,
		maxReports:    MaxCrashReports,
		maxTraceBytes: MaxCrashTraceBytes,
	}
}

// NewCrashLaunchID generates a unique identifier for a single app launch.
func NewCrashLaunchID() string {
	return strconv.FormatInt(time.Now().UnixMilli(), 36) + "-" + strconv.FormatUint(rand.Uint64(), 36)
}

// LaunchID returns the identifier of the current launch.
func (s *KVCrashReportStore) LaunchID() string { return s.launch }

// Prefix returns the full storage key prefix owned by this store.
func (s *KVCrashReportStore) Prefix() string { return s.prefix }

// Record persists a crash report under the store's prefix, enforcing the
// per-app report count and trace size limits and evicting oldest crash reports
// if storage reports a write error (such as quota exhaustion).
func (s *KVCrashReportStore) Record(platform, version, build, kind, trace string) error {
	if s == nil || s.kv == nil {
		return errors.New("crash report storage unavailable")
	}
	if platform == "" || kind == "" || strings.TrimSpace(trace) == "" {
		return nil
	}
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowMs := nowFn().UnixMilli()
	if nowMs <= 0 {
		nowMs = 1
	}
	maxReports := s.maxReports
	if maxReports <= 0 {
		maxReports = MaxCrashReports
	}
	maxTrace := s.maxTraceBytes
	if maxTrace <= 0 {
		maxTrace = MaxCrashTraceBytes
	}

	trace = truncateCrashTrace(trace, maxTrace)
	seq := s.seq.Add(1)
	id := fmt.Sprintf("%013d-%04d-%s", nowMs, seq, strconv.FormatUint(rand.Uint64(), 36))
	hdr := kvCrashHeader{
		Platform: platform,
		Version:  version,
		Build:    build,
		Kind:     kind,
		Time:     nowMs,
		Launch:   s.launch,
	}
	headerBytes, err := json.Marshal(hdr)
	if err != nil {
		return err
	}
	payload := string(headerBytes) + "\n" + trace

	existing := s.existingSortedKeys()
	for len(existing) >= maxReports {
		_ = s.kv.Remove(existing[0])
		existing = existing[1:]
	}

	key := s.prefix + id
	err = s.kv.Set(key, payload)
	for err != nil && len(existing) > 0 {
		_ = s.kv.Remove(existing[0])
		existing = existing[1:]
		err = s.kv.Set(key, payload)
	}
	if err != nil && len(trace) > FallbackCrashTraceBytes {
		compact := string(headerBytes) + "\n" + truncateCrashTrace(trace, FallbackCrashTraceBytes)
		err = s.kv.Set(key, compact)
	}
	return err
}

// Pending lists stored crash reports from prior launches, oldest first.
// Storage unavailability degrades gracefully to an empty list.
func (s *KVCrashReportStore) Pending() ([]CrashReport, error) {
	if s == nil || s.kv == nil {
		return nil, nil
	}
	keys, err := s.kv.Keys()
	if err != nil {
		return nil, nil
	}
	var reports []CrashReport
	for _, k := range keys {
		id, ok := strings.CutPrefix(k, s.prefix)
		if !ok || id == "" {
			continue
		}
		raw, found, err := s.kv.Get(k)
		if err != nil || !found {
			continue
		}
		hdr, body, valid := parseKVCrashRecord(raw)
		if !valid {
			continue
		}
		if hdr.Launch != "" && hdr.Launch == s.launch {
			continue
		}
		if len(body) == 0 {
			_ = s.kv.Remove(k)
			continue
		}
		reports = append(reports, CrashReport{
			ID:       id,
			Platform: hdr.Platform,
			Version:  hdr.Version,
			Build:    hdr.Build,
			Kind:     hdr.Kind,
			Time:     time.UnixMilli(hdr.Time).UTC(),
		})
	}
	slices.SortStableFunc(reports, func(a, b CrashReport) int {
		if c := a.Time.Compare(b.Time); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return reports, nil
}

// Open returns a reader over the diagnostic body of report id.
func (s *KVCrashReportStore) Open(id string) (io.ReadCloser, error) {
	if s == nil || s.kv == nil || id == "" {
		return nil, fs.ErrNotExist
	}
	raw, found, err := s.kv.Get(s.prefix + id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fs.ErrNotExist
	}
	_, body, valid := parseKVCrashRecord(raw)
	if !valid || len(body) == 0 {
		return nil, fs.ErrNotExist
	}
	return io.NopCloser(strings.NewReader(body)), nil
}

// Acknowledge deletes report id from storage. Removing an already-removed
// report succeeds.
func (s *KVCrashReportStore) Acknowledge(id string) error {
	if s == nil || s.kv == nil || id == "" {
		return fs.ErrNotExist
	}
	err := s.kv.Remove(s.prefix + id)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s *KVCrashReportStore) existingSortedKeys() []string {
	keys, err := s.kv.Keys()
	if err != nil {
		return nil
	}
	type item struct {
		key   string
		ts    int64
		valid bool
	}
	var items []item
	for _, k := range keys {
		if !strings.HasPrefix(k, s.prefix) {
			continue
		}
		var ts int64
		var valid bool
		if raw, ok, err := s.kv.Get(k); err == nil && ok {
			if hdr, body, ok := parseKVCrashRecord(raw); ok && len(body) > 0 {
				ts = hdr.Time
				valid = true
			}
		}
		items = append(items, item{key: k, ts: ts, valid: valid})
	}
	slices.SortStableFunc(items, func(a, b item) int {
		// Evict corrupt/empty entries ahead of valid reports.
		if a.valid != b.valid {
			if !a.valid {
				return -1
			}
			return 1
		}
		if a.ts != b.ts {
			if a.ts < b.ts {
				return -1
			}
			return 1
		}
		return strings.Compare(a.key, b.key)
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.key
	}
	return out
}

func parseKVCrashRecord(raw string) (kvCrashHeader, string, bool) {
	line, body, ok := strings.Cut(raw, "\n")
	if !ok {
		return kvCrashHeader{}, "", false
	}
	var hdr kvCrashHeader
	if err := json.Unmarshal([]byte(line), &hdr); err != nil {
		return kvCrashHeader{}, "", false
	}
	if hdr.Platform == "" || hdr.Kind == "" || hdr.Time <= 0 {
		return kvCrashHeader{}, "", false
	}
	return hdr, body, true
}

func truncateCrashTrace(trace string, limit int) string {
	if limit <= 0 || len(trace) <= limit {
		return trace
	}
	keep := limit - len(crashReportTruncatedSuffix)
	if keep <= 0 {
		keep = limit
		for keep > 0 && !utf8.RuneStart(trace[keep]) {
			keep--
		}
		return trace[:keep]
	}
	for keep > 0 && !utf8.RuneStart(trace[keep]) {
		keep--
	}
	return trace[:keep] + crashReportTruncatedSuffix
}
