package watchos

import (
	"context"
	"testing"
	"time"
)

func TestWatchBackgroundRunnerScheduleRunAndExpire(t *testing.T) {
	var scheduled []int64
	finished := make(chan uint64, 4)
	started := make(chan struct{}, 2)
	canceled := make(chan struct{}, 1)

	r := newWatchBackgroundRunner(
		func(delayMs int64) { scheduled = append(scheduled, delayMs) },
		func(id uint64) { finished <- id },
		func(ctx context.Context) error {
			started <- struct{}{}
			<-ctx.Done()
			canceled <- struct{}{}
			return ctx.Err()
		},
	)

	if err := r.Schedule(30 * time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := r.Cancel(); err != nil {
		t.Fatal(err)
	}
	if len(scheduled) != 2 || scheduled[0] != (30*time.Minute).Milliseconds() || scheduled[1] != 0 {
		t.Fatalf("scheduled delays = %v, want [%d 0]", scheduled, (30 * time.Minute).Milliseconds())
	}

	r.Start(42)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("background run did not start")
	}
	r.Stop(42)
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("Stop did not cancel run context")
	}
	select {
	case id := <-finished:
		if id != 42 {
			t.Fatalf("finished id = %d, want 42", id)
		}
	case <-time.After(time.Second):
		t.Fatal("finish callback did not run")
	}
}
