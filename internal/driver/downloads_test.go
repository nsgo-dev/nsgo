package driver

import (
	"errors"
	"sync"
	"testing"
)

func TestSubscribeDownloadsConcurrentReplayAndLiveOrder(t *testing.T) {
	ConnectDownloads(func(command DownloadCommand) error { return nil })
	defer ConnectDownloads(nil)

	// Seed an initial known progress report before subscribing.
	ReportDownload(DownloadProgress{ID: "t1", State: "running", Loaded: 1, Total: 1000})

	// Run concurrent live updates while repeatedly subscribing and stopping.
	const updates = 200
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 2; i <= updates; i++ {
			ReportDownload(DownloadProgress{ID: "t1", State: "running", Loaded: int64(i), Total: 1000})
		}
	})

	for range 32 {
		var mu sync.Mutex
		var got []int64
		var queue []func()
		stop, err := SubscribeDownloads("t1", func(drain func()) {
			mu.Lock()
			queue = append(queue, drain)
			mu.Unlock()
		}, func(p DownloadProgress) {
			got = append(got, p.Loaded)
		})
		if err != nil {
			t.Fatalf("SubscribeDownloads: %v", err)
		}
		// Drain anything queued so far.
		for {
			mu.Lock()
			if len(queue) == 0 {
				mu.Unlock()
				break
			}
			batch := queue
			queue = nil
			mu.Unlock()
			for _, fn := range batch {
				fn()
			}
		}
		stop()
		for i := 1; i < len(got); i++ {
			if got[i] <= got[i-1] {
				t.Fatalf("non-monotonic progress delivery: %v", got)
			}
		}
	}
	wg.Wait()
}

func TestHearDownloadsReceivesRepeatedReports(t *testing.T) {
	ConnectDownloads(nil)
	var count int
	stop := HearDownloads(func(p DownloadProgress) {
		if p.ID == "raw1" {
			count++
		}
	})
	defer stop()

	report := DownloadProgress{ID: "raw1", State: "completed", Loaded: 42, Total: 42}
	ReportDownload(report)
	ReportDownload(report)
	if count != 2 {
		t.Fatalf("raw HearDownloads count = %d, want 2", count)
	}
}

func TestConnectDownloadsResetsCacheAndKeepsSubscribers(t *testing.T) {
	var queued []DownloadCommand
	// Simulate macOS early shim that queues commands behind host configuration.
	ConnectDownloads(func(command DownloadCommand) error {
		queued = append(queued, command)
		return nil
	})
	defer ConnectDownloads(nil)

	var seen []DownloadProgress
	stop, err := SubscribeDownloads("t1", func(drain func()) { drain() }, func(p DownloadProgress) {
		seen = append(seen, p)
	})
	if err != nil {
		t.Fatalf("SubscribeDownloads: %v", err)
	}
	defer stop()

	// Replace with real host (like apple.ConfigureDownloads on main thread) and replay queued commands.
	var listCalls int
	ConnectDownloads(func(command DownloadCommand) error {
		if command.Op == "list" {
			listCalls++
			ReportDownload(DownloadProgress{ID: "t1", State: "running", Loaded: 7, Total: 10})
		}
		return nil
	})
	for _, cmd := range queued {
		if err := SendDownload(cmd); err != nil {
			t.Fatalf("replaying %+v: %v", cmd, err)
		}
	}
	if listCalls != 1 || len(seen) != 1 || seen[0].Loaded != 7 {
		t.Fatalf("after host handoff: listCalls=%d seen=%+v", listCalls, seen)
	}

	// Second subscriber reuses the cache from the real host without sending another list.
	var seen2 []DownloadProgress
	stop2, err := SubscribeDownloads("t1", func(drain func()) { drain() }, func(p DownloadProgress) {
		seen2 = append(seen2, p)
	})
	if err != nil {
		t.Fatalf("second SubscribeDownloads: %v", err)
	}
	defer stop2()
	if listCalls != 1 || len(seen2) != 1 || seen2[0].Loaded != 7 {
		t.Fatalf("second subscriber: listCalls=%d seen2=%+v", listCalls, seen2)
	}
}

func TestSubscribeDownloadsRetriesListAfterError(t *testing.T) {
	fail := true
	var listCalls int
	ConnectDownloads(func(command DownloadCommand) error {
		if command.Op == "list" {
			listCalls++
			if fail {
				return errors.New("temporary host error")
			}
			ReportDownload(DownloadProgress{ID: "t1", State: "running", Loaded: 1, Total: 5})
		}
		return nil
	})
	defer ConnectDownloads(nil)

	if _, err := SubscribeDownloads("t1", func(drain func()) { drain() }, func(DownloadProgress) {}); err == nil {
		t.Fatal("expected error from failing list")
	}

	fail = false
	var got []DownloadProgress
	stop, err := SubscribeDownloads("t1", func(drain func()) { drain() }, func(p DownloadProgress) {
		got = append(got, p)
	})
	if err != nil {
		t.Fatalf("retry SubscribeDownloads: %v", err)
	}
	defer stop()
	if listCalls != 2 || len(got) != 1 || got[0].Loaded != 1 {
		t.Fatalf("after retry: listCalls=%d got=%+v", listCalls, got)
	}
}
