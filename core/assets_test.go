package core

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"time"
)

func TestAssetPath(t *testing.T) {
	for uri, want := range map[string]string{
		"asset:maps/level.bin":      "maps/level.bin",
		"asset:/data/file%20a.txt":  "data/file a.txt",
		"ASSET:/data/en.json?v=1#x": "data/en.json",
		"asset:data/literal%25.txt": "data/literal%.txt",
	} {
		if got, err := assetPath(uri); err != nil || got != want {
			t.Errorf("assetPath(%q) = %q, %v; want %q", uri, got, err, want)
		}
	}
	for _, uri := range []string{
		"", "asset:", "asset:/", "file:/data.txt", "asset://host/data.txt",
		"asset:../data.txt", "asset:/maps/%2e%2e/data.txt", "asset:maps//data.txt",
		"asset:C:%5Cdata.txt", "asset:folder/%00name", "asset:folder/%xx",
	} {
		if _, err := assetPath(uri); err == nil {
			t.Errorf("assetPath(%q) succeeded", uri)
		}
	}
}

func TestReadAssetPostsBytesAndMissingErrors(t *testing.T) {
	posts := make(chan func(), 1)
	release := make(chan struct{}, 1)
	root := testRoot(RootOptions{
		Post: func(fn func()) { posts <- fn },
		ReadAsset: func(ctx context.Context, path string) ([]byte, error) {
			if path != "book.txt" {
				return nil, fs.ErrNotExist
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-release:
				return []byte("the book"), nil
			}
		},
	})
	defer root.Dispose()
	wait := func() func() {
		t.Helper()
		select {
		case fn := <-posts:
			return fn
		case <-time.After(3 * time.Second):
			t.Fatal("the asset read did not post a result")
			return nil
		}
	}
	called := false
	root.ReadAsset("asset:book.txt", func(data []byte, err error) {
		called = true
		if string(data) != "the book" || err != nil {
			t.Errorf("book = %q, %v", data, err)
		}
	})
	if called {
		t.Fatal("the asset callback ran inline")
	}
	release <- struct{}{}
	wait()()
	if !called {
		t.Fatal("the asset callback did not run on the graph")
	}

	owner := root.Child()
	owner.ReadAsset("asset:missing", func([]byte, error) { t.Error("a disposed owner heard an asset result") })
	post := wait()
	owner.Dispose()
	post()

	root.ReadAsset("asset:missing", func(data []byte, err error) {
		if data != nil || !errors.Is(err, ErrAssetNotFound) {
			t.Errorf("missing asset = %q, %v", data, err)
		}
	})
	wait()()
}

func TestReadAssetWithProgressKnownAndUnknownTotal(t *testing.T) {
	posts := make(chan func(), 16)
	type progressSample struct{ loaded, total int64 }

	root := testRoot(RootOptions{
		Post: func(fn func()) { posts <- fn },
		ReadAssetProgress: func(ctx context.Context, path string, progress func(loaded, total int64)) ([]byte, error) {
			switch path {
			case "known.bin":
				if progress != nil {
					progress(4, 10)
					progress(10, 10)
				}
				return []byte("0123456789"), nil
			case "unknown.bin":
				if progress != nil {
					progress(3, 0)
					progress(7, 0)
				}
				return []byte("abcdefg"), nil
			case "empty.bin":
				return []byte{}, nil
			case "plain.bin":
				if progress != nil {
					t.Errorf("ReadAsset passed non-nil progress callback")
				}
				return []byte("ok"), nil
			case "partial-err.bin":
				if progress != nil {
					progress(4, 10)
				}
				return nil, errors.New("network reset")
			default:
				return nil, fs.ErrNotExist
			}
		},
	})
	defer root.Dispose()

	drain := func(want int) {
		t.Helper()
		for range want {
			select {
			case fn := <-posts:
				fn()
			case <-time.After(3 * time.Second):
				t.Fatalf("timed out waiting for posted callback")
			}
		}
		select {
		case fn := <-posts:
			fn()
			t.Fatalf("unexpected extra posted callback")
		default:
		}
	}

	// Known total: incremental chunks ending at (10, 10) without duplicating final call, followed by done.
	var log []string
	var samples []progressSample
	root.ReadAssetWith("asset:known.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
			log = append(log, "progress")
		},
	}, func(data []byte, err error) {
		if err != nil || string(data) != "0123456789" {
			t.Errorf("known.bin = %q, %v", data, err)
		}
		log = append(log, "done")
	})
	drain(3)
	wantKnown := []progressSample{{4, 10}, {10, 10}}
	if len(samples) != len(wantKnown) || samples[0] != wantKnown[0] || samples[1] != wantKnown[1] {
		t.Fatalf("known.bin progress = %v, want %v", samples, wantKnown)
	}
	if len(log) != 3 || log[2] != "done" {
		t.Fatalf("known.bin callback order = %v, want [progress progress done]", log)
	}

	// Unknown total: streams (loaded, 0) chunks, then final (7, 7) before done.
	samples = nil
	log = nil
	root.ReadAssetWith("asset:unknown.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
			log = append(log, "progress")
		},
	}, func(data []byte, err error) {
		if err != nil || string(data) != "abcdefg" {
			t.Errorf("unknown.bin = %q, %v", data, err)
		}
		log = append(log, "done")
	})
	drain(4)
	wantUnknown := []progressSample{{3, 0}, {7, 0}, {7, 7}}
	if len(samples) != len(wantUnknown) || samples[0] != wantUnknown[0] || samples[1] != wantUnknown[1] || samples[2] != wantUnknown[2] {
		t.Fatalf("unknown.bin progress = %v, want %v", samples, wantUnknown)
	}
	if len(log) != 4 || log[3] != "done" {
		t.Fatalf("unknown.bin callback order = %v, want final progress before done", log)
	}

	// Empty 0-byte file: fires final (0, 0) before done.
	samples = nil
	log = nil
	root.ReadAssetWith("asset:empty.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
			log = append(log, "progress")
		},
	}, func(data []byte, err error) {
		if err != nil || len(data) != 0 {
			t.Errorf("empty.bin = %q, %v", data, err)
		}
		log = append(log, "done")
	})
	drain(2)
	if len(samples) != 1 || samples[0] != (progressSample{0, 0}) || len(log) != 2 || log[1] != "done" {
		t.Fatalf("empty.bin progress = %v, order = %v", samples, log)
	}

	// Plain ReadAsset passes nil progress so backends can take fast paths.
	gotPlain := false
	root.ReadAsset("asset:plain.bin", func(data []byte, err error) {
		gotPlain = true
		if err != nil || string(data) != "ok" {
			t.Errorf("plain.bin = %q, %v", data, err)
		}
	})
	drain(1)
	if !gotPlain {
		t.Fatal("ReadAsset did not run done")
	}

	// Missing asset: no progress, done receives ErrAssetNotFound.
	samples = nil
	var gotErr error
	root.ReadAssetWith("asset:missing.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
		},
	}, func(data []byte, err error) {
		gotErr = err
		if data != nil {
			t.Errorf("missing data = %q, want nil", data)
		}
	})
	drain(1)
	if len(samples) != 0 || !errors.Is(gotErr, ErrAssetNotFound) {
		t.Fatalf("missing.bin progress=%v, err=%v; want no progress and ErrAssetNotFound", samples, gotErr)
	}

	// Mid-stream error: partial progress delivered, no synthetic completion progress, done gets error.
	samples = nil
	gotErr = nil
	root.ReadAssetWith("asset:partial-err.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
		},
	}, func(data []byte, err error) {
		gotErr = err
	})
	drain(2)
	if len(samples) != 1 || samples[0] != (progressSample{4, 10}) || gotErr == nil {
		t.Fatalf("partial-err.bin progress=%v, err=%v", samples, gotErr)
	}

	// Invalid URI: no progress, done gets error.
	samples = nil
	gotErr = nil
	root.ReadAssetWith("http://example.com/a", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
		},
	}, func(data []byte, err error) {
		gotErr = err
	})
	drain(1)
	if len(samples) != 0 || gotErr == nil {
		t.Fatalf("invalid URI progress=%v, err=%v", samples, gotErr)
	}

	// Nil done with OnProgress does not panic and delivers progress.
	samples = nil
	root.ReadAssetWith("asset:known.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
		},
	}, nil)
	drain(2)
	if len(samples) != 2 || samples[1] != (progressSample{10, 10}) {
		t.Fatalf("nil done progress = %v", samples)
	}

	// Late progress callback after readProgress returns must be ignored.
	var lateReport func(int64, int64)
	lateRoot := testRoot(RootOptions{
		Post: func(fn func()) { posts <- fn },
		ReadAssetProgress: func(ctx context.Context, path string, progress func(loaded, total int64)) ([]byte, error) {
			lateReport = progress
			return []byte("done"), nil
		},
	})
	defer lateRoot.Dispose()
	samples = nil
	var doneCount int
	lateRoot.ReadAssetWith("asset:late.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			samples = append(samples, progressSample{loaded, total})
		},
	}, func(data []byte, err error) {
		doneCount++
	})
	drain(2)
	lateReport(99, 99)
	drain(0)
	if doneCount != 1 || len(samples) != 1 || samples[0] != (progressSample{4, 4}) {
		t.Fatalf("late progress leaked: doneCount=%d samples=%v", doneCount, samples)
	}
}

func TestReadAssetWithFallbackReaderAndUnavailable(t *testing.T) {
	posts := make(chan func(), 8)
	root := testRoot(RootOptions{
		Post: func(fn func()) { posts <- fn },
		ReadAsset: func(ctx context.Context, path string) ([]byte, error) {
			return []byte("hello"), nil
		},
	})
	defer root.Dispose()

	var events []string
	var gotLoaded, gotTotal int64
	root.ReadAssetWith("asset:msg.txt", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			gotLoaded, gotTotal = loaded, total
			events = append(events, "progress")
		},
	}, func(data []byte, err error) {
		if err != nil || string(data) != "hello" {
			t.Errorf("msg.txt = %q, %v", data, err)
		}
		events = append(events, "done")
	})
	for range 2 {
		(<-posts)()
	}
	if gotLoaded != 5 || gotTotal != 5 || len(events) != 2 || events[0] != "progress" || events[1] != "done" {
		t.Fatalf("fallback reader got (%d, %d) events=%v", gotLoaded, gotTotal, events)
	}

	// Unavailable host (neither ReadAsset nor ReadAssetProgress).
	noAssets := testRoot(RootOptions{Post: func(fn func()) { posts <- fn }})
	defer noAssets.Dispose()
	var progressCalled bool
	var gotErr error
	noAssets.ReadAssetWith("asset:msg.txt", ReadAssetOptions{
		OnProgress: func(int64, int64) { progressCalled = true },
	}, func(_ []byte, err error) { gotErr = err })
	(<-posts)()
	if progressCalled || !errors.Is(gotErr, ErrAssetsUnavailable) {
		t.Fatalf("unavailable host: progress=%v, err=%v", progressCalled, gotErr)
	}
}

func TestReadAssetWithDisposalDropsProgressAndDone(t *testing.T) {
	posts := make(chan func(), 16)
	started := make(chan struct{})
	release := make(chan struct{})
	ctxCanceled := make(chan struct{})

	root := testRoot(RootOptions{
		Post: func(fn func()) { posts <- fn },
		ReadAssetProgress: func(ctx context.Context, path string, progress func(loaded, total int64)) ([]byte, error) {
			if path == "queued.bin" {
				progress(5, 10)
				progress(10, 10)
				return []byte("0123456789"), nil
			}
			progress(2, 10)
			close(started)
			select {
			case <-ctx.Done():
				close(ctxCanceled)
				return nil, ctx.Err()
			case <-release:
				progress(10, 10)
				return []byte("0123456789"), nil
			}
		},
	})
	defer root.Dispose()

	// Case 1: callbacks already posted to mailbox, owner disposed before mailbox runs.
	owner1 := root.Child()
	owner1.ReadAssetWith("asset:queued.bin", ReadAssetOptions{
		OnProgress: func(int64, int64) { t.Error("disposed owner heard queued OnProgress") },
	}, func([]byte, error) { t.Error("disposed owner heard queued done") })
	var queued []func()
	for range 3 {
		select {
		case fn := <-posts:
			queued = append(queued, fn)
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for queued callbacks")
		}
	}
	owner1.Dispose()
	for _, fn := range queued {
		fn()
	}

	// Case 2: owner disposed mid-stream; ctx cancels and neither further progress nor done runs.
	owner2 := root.Child()
	var seen int
	owner2.ReadAssetWith("asset:streaming.bin", ReadAssetOptions{
		OnProgress: func(loaded, total int64) {
			seen++
			if loaded != 2 || total != 10 {
				t.Errorf("unexpected progress (%d, %d)", loaded, total)
			}
		},
	}, func([]byte, error) { t.Error("disposed owner heard streaming done") })
	<-started
	(<-posts)()
	if seen != 1 {
		t.Fatalf("seen = %d, want 1 before dispose", seen)
	}
	owner2.Dispose()
	select {
	case <-ctxCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("disposing owner did not cancel reader context")
	}
	close(release)
	for {
		select {
		case fn := <-posts:
			fn()
		default:
			if seen != 1 {
				t.Fatalf("disposed owner heard extra progress: seen=%d", seen)
			}
			return
		}
	}
}
