package core

import (
	"context"
	"slices"
	"testing"
)

func TestWatchTracksOnlyComputeAndRunsApplyUntracked(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	a := NewSignal(root, 1)
	b := NewSignal(root, 100)

	computeRuns := 0
	var applied []int
	stop := Watch(root, func() int {
		computeRuns++
		return a.Get() * 2
	}, func(v int) {
		// Reading b inside apply must NOT subscribe Watch to b.
		applied = append(applied, v+b.Get())
	})
	defer stop()

	if computeRuns != 1 || !slices.Equal(applied, []int{102}) {
		t.Fatalf("initial: computeRuns=%d applied=%v, want 1 [102]", computeRuns, applied)
	}

	// Updating b must not trigger compute or apply.
	b.Set(200)
	if computeRuns != 1 || len(applied) != 1 {
		t.Fatalf("after untracked signal write: computeRuns=%d applied=%v", computeRuns, applied)
	}

	// Updating a triggers compute and apply (seeing latest b=200).
	a.Set(3)
	if computeRuns != 2 || !slices.Equal(applied, []int{102, 206}) {
		t.Fatalf("after tracked signal write: computeRuns=%d applied=%v, want 2 [102 206]", computeRuns, applied)
	}
}

func TestWatchRunsApplyInUserEffectPhaseAfterRenderEffects(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	s := NewSignal(root, 1)
	var order []string

	root.Batch(func() {
		Watch(root, func() int {
			return s.Get()
		}, func(v int) {
			order = append(order, "watch")
		})
		root.renderEffect(func() {
			_ = s.Get()
			order = append(order, "render")
		})
	})

	if !slices.Equal(order, []string{"render", "watch"}) {
		t.Fatalf("initial order = %v, want [render watch]", order)
	}

	order = nil
	s.Set(2)
	if !slices.Equal(order, []string{"render", "watch"}) {
		t.Fatalf("update order = %v, want [render watch]", order)
	}
}

func TestWatchDeduplicatesEqualComputeOutputs(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	s := NewSignal(root, 10)
	computeRuns := 0
	var applied []int

	Watch(root, func() int {
		computeRuns++
		return s.Get() / 10
	}, func(v int) {
		applied = append(applied, v)
	})

	if computeRuns != 1 || !slices.Equal(applied, []int{1}) {
		t.Fatalf("initial: computeRuns=%d applied=%v", computeRuns, applied)
	}

	// Same bucket (15 / 10 == 1): compute re-evaluates, apply must NOT run.
	s.Set(15)
	if computeRuns != 2 || !slices.Equal(applied, []int{1}) {
		t.Fatalf("same bucket: computeRuns=%d applied=%v, want 2 [1]", computeRuns, applied)
	}

	// New bucket (20 / 10 == 2): apply runs.
	s.Set(20)
	if computeRuns != 3 || !slices.Equal(applied, []int{1, 2}) {
		t.Fatalf("new bucket: computeRuns=%d applied=%v, want 3 [1 2]", computeRuns, applied)
	}

	// WatchFunc with custom equality and with nil equality.
	type pair struct{ id, tag int }
	p := NewSignalFunc(root, pair{1, 0}, nil)
	var byID []int
	WatchFunc(root, p.Get, func(a, b pair) bool { return a.id == b.id }, func(v pair) {
		byID = append(byID, v.tag)
	})
	var always []int
	WatchFunc(root, p.Get, nil, func(v pair) {
		always = append(always, v.tag)
	})

	p.Set(pair{1, 1}) // same id, different tag
	p.Set(pair{2, 2})
	if !slices.Equal(byID, []int{0, 2}) {
		t.Fatalf("custom equal WatchFunc applied = %v, want [0 2]", byID)
	}
	if !slices.Equal(always, []int{0, 1, 2}) {
		t.Fatalf("nil equal WatchFunc applied = %v, want [0 1 2]", always)
	}
}

func TestWatchCleanupsRunBeforeNextApplyAndOnStopOrDisposal(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	s := NewSignal(root, "a")
	var events []string

	stop := Watch(root, s.Get, func(v string) {
		events = append(events, "apply:"+v)
		root.Cleanup(func() {
			events = append(events, "cleanup:"+v)
		})
	})

	if !slices.Equal(events, []string{"apply:a"}) {
		t.Fatalf("initial events = %v", events)
	}

	s.Set("b")
	if !slices.Equal(events, []string{"apply:a", "cleanup:a", "apply:b"}) {
		t.Fatalf("after update events = %v", events)
	}

	stop()
	if !slices.Equal(events, []string{"apply:a", "cleanup:a", "apply:b", "cleanup:b"}) {
		t.Fatalf("after stop events = %v", events)
	}

	// Internal compute memo and effect must both be unlinked from s.
	if len(s.subs.list) != 0 {
		t.Fatalf("s still has %d subscribers after stop()", len(s.subs.list))
	}
	s.Set("c")
	if len(events) != 4 {
		t.Fatalf("events changed after stop(): %v", events)
	}

	// Parent scope disposal also cleans up apply and stops watching.
	child := root.Child()
	events = nil
	Watch(child, s.Get, func(v string) {
		events = append(events, "child-apply:"+v)
		child.Cleanup(func() {
			events = append(events, "child-cleanup:"+v)
		})
	})
	child.Dispose()
	if !slices.Equal(events, []string{"child-apply:c", "child-cleanup:c"}) {
		t.Fatalf("child disposal events = %v", events)
	}
	if len(s.subs.list) != 0 {
		t.Fatalf("s still has %d subscribers after parent disposal", len(s.subs.list))
	}
	s.Set("d")
	if len(events) != 2 {
		t.Fatalf("child watch ran after parent disposal: %v", events)
	}

	// Watch on an already-disposed scope runs nothing.
	ran := false
	Watch(child, func() int { ran = true; return 1 }, func(int) { ran = true })
	if ran {
		t.Fatal("Watch on a disposed scope ran")
	}
}

func TestWatchSkipsApplyWhileComputeIsNotReady(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, _ := asyncLoads[int](t)

	id := NewSignal(h.root, 1)
	am := NewAsyncMemo(h.root, func() (int, bool) { return id.Get(), true }, fetch)

	var events []string
	stop := Watch(h.root, func() string {
		return "val=" + am.Get()
	}, func(v string) {
		events = append(events, "apply:"+v)
		h.root.Cleanup(func() {
			events = append(events, "cleanup:"+v)
		})
	})
	defer stop()

	// Initial load is in flight: apply must be skipped.
	first := next()
	if len(events) != 0 {
		t.Fatalf("apply ran while compute was notReady: %v", events)
	}

	// First resolution runs apply.
	h.endAsync(first, loadReply{v: "one"})
	if !slices.Equal(events, []string{"apply:val=one"}) {
		t.Fatalf("after first resolve: events = %v", events)
	}

	// Refetch makes compute pending again: apply is skipped and previous cleanup stays intact.
	am.Refetch()
	refetchSame := next()
	if !slices.Equal(events, []string{"apply:val=one"}) {
		t.Fatalf("during refetch: events = %v, want unchanged", events)
	}

	// Refetch resolving to the same value must NOT re-run apply or cleanup.
	h.endAsync(refetchSame, loadReply{v: "one"})
	if !slices.Equal(events, []string{"apply:val=one"}) {
		t.Fatalf("after equal refetch: events = %v, want unchanged", events)
	}

	// Source change resolving to a new value runs cleanup then apply.
	id.Set(2)
	second := next()
	if !slices.Equal(events, []string{"apply:val=one"}) {
		t.Fatalf("during second load: events = %v", events)
	}
	h.endAsync(second, loadReply{v: "two"})
	if !slices.Equal(events, []string{"apply:val=one", "cleanup:val=one", "apply:val=two"}) {
		t.Fatalf("after second resolve: events = %v", events)
	}
}

func TestWatchSkipsApplyWhileResourceAwaitIsNotReady(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, _ := loads(t)

	r := NewResource[int](h.root, nil, fetch)
	var applied []string
	stop := Watch(h.root, func() string {
		return "res=" + r.Await()
	}, func(v string) {
		applied = append(applied, v)
	})
	defer stop()

	l := next()
	if len(applied) != 0 {
		t.Fatalf("apply ran while Resource.Await was pending: %v", applied)
	}
	h.end(l, loadReply{v: "ok"})
	if !slices.Equal(applied, []string{"res=ok"}) {
		t.Fatalf("applied = %v, want [res=ok]", applied)
	}
}

// asyncPendingLoad is a test helper for AsyncMemo fetchers (matching pendingLoad in resource_test.go).
type asyncPendingLoad[S any] struct {
	ctx   context.Context
	src   S
	reply chan loadReply
}

func asyncLoads[S any](t *testing.T) (
	fetch func(context.Context, S) (string, error),
	next func() *asyncPendingLoad[S],
	none func(),
) {
	t.Helper()
	calls := make(chan *asyncPendingLoad[S], 16)
	fetch = func(ctx context.Context, src S) (string, error) {
		l := &asyncPendingLoad[S]{ctx: ctx, src: src, reply: make(chan loadReply, 1)}
		calls <- l
		r := <-l.reply
		if r.panic != nil {
			panic(r.panic)
		}
		return r.v, r.err
	}
	next = func() *asyncPendingLoad[S] {
		t.Helper()
		return nextAsync(t, calls)
	}
	none = func() {
		t.Helper()
		noneAsync(t, calls)
	}
	return fetch, next, none
}
