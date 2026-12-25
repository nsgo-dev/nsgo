package driver

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBackgroundRuns(t *testing.T) {
	disconnectRefresh, ok := ConnectBackgroundRefreshTest(&BackgroundRefreshHost{})
	if !ok {
		t.Fatal("another test owns background refresh")
	}
	defer disconnectRefresh()
	disconnectProcessing, ok := ConnectBackgroundProcessingTest(&BackgroundProcessingHost{})
	if !ok {
		t.Fatal("another test owns background processing")
	}
	defer disconnectProcessing()

	t.Run("independent", func(t *testing.T) {
		SetBackgroundRefresh(func(ctx context.Context, _ *BackgroundRefreshHost) error {
			return RunBackgroundProcessing(ctx)
		})
		defer SetBackgroundRefresh(nil)
		failed := errors.New("processing failed")
		SetBackgroundProcessing(func(context.Context, *BackgroundProcessingHost) error { return failed })
		defer SetBackgroundProcessing(nil)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if err := RunBackgroundRefresh(ctx); err != failed {
			t.Fatalf("processing during refresh: %v, want %v", err, failed)
		}
	})
	t.Run("refresh", func(t *testing.T) {
		testBackgroundQueue(t, &backgroundRefreshRunning, SetBackgroundRefresh, RunBackgroundRefresh)
	})
	t.Run("processing", func(t *testing.T) {
		testBackgroundQueue(t, &backgroundProcessingRunning, SetBackgroundProcessing, RunBackgroundProcessing)
	})
}

func testBackgroundQueue[H any](t *testing.T, slot *chan struct{}, set func(func(context.Context, *H) error), run func(context.Context) error) {
	synctest.Test(t, func(t *testing.T) {
		// Wait can observe a blocked select only if all its channels belong to the bubble.
		original := *slot
		*slot = make(chan struct{}, cap(original))
		defer func() { *slot = original }()

		releaseFirst := make(chan struct{}, 1)
		calls := 0
		set(func(context.Context, *H) error {
			calls++
			if calls == 1 {
				<-releaseFirst
			}
			return nil
		})
		defer set(nil)
		start := func(ctx context.Context) <-chan error {
			done := make(chan error, 1)
			go func() { done <- run(ctx) }()
			synctest.Wait()
			return done
		}
		check := func(done <-chan error, want error) {
			t.Helper()
			select {
			case err := <-done:
				if err != want {
					t.Errorf("run returned %v, want %v", err, want)
				}
			default:
				t.Errorf("run still waiting, want %v", want)
			}
		}

		first := start(context.Background())
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		check(start(canceled), context.Canceled)

		ctx, cancel := context.WithCancel(context.Background())
		queued := start(ctx)
		live := start(context.Background())
		if len(queued) != 0 || len(live) != 0 {
			t.Error("a live request returned instead of waiting for the first run")
		}
		cancel()
		synctest.Wait()
		check(queued, context.Canceled)
		if calls != 1 {
			t.Errorf("%d handlers started before the first returned, want 1", calls)
		}

		releaseFirst <- struct{}{}
		synctest.Wait()
		check(first, nil)
		check(live, nil)
		// Cancellation still wins when the slot is free, and leaves it usable.
		expired, stop := context.WithTimeout(context.Background(), 0)
		defer stop()
		check(start(expired), context.DeadlineExceeded)
		check(start(context.Background()), nil)
		if calls != 3 {
			t.Errorf("handler ran %d times, want 3 live runs", calls)
		}
	})
}
