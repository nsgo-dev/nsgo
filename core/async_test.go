package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

func nextAsync[S any](t *testing.T, calls <-chan *asyncPendingLoad[S]) *asyncPendingLoad[S] {
	t.Helper()
	select {
	case l := <-calls:
		return l
	case <-time.After(5 * time.Second):
		t.Fatal("no async load started")
		return nil
	}
}

func noneAsync[S any](t *testing.T, calls <-chan *asyncPendingLoad[S]) {
	t.Helper()
	select {
	case l := <-calls:
		t.Fatalf("unexpected async load started with src=%v", l.src)
	case <-time.After(20 * time.Millisecond):
	}
}

func (h *host) endAsync(l *asyncPendingLoad[int], r loadReply) {
	l.reply <- r
	h.waitPost()
	h.drain()
}

func endAsyncLoad[S any](h *host, l *asyncPendingLoad[S], r loadReply) {
	l.reply <- r
	h.waitPost()
	h.drain()
}

func TestAsyncMemoLazyDoesNotFetchUntilRead(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, none := asyncLoads[int](t)

	id := NewSignal(h.root, 1)
	am := NewAsyncMemo(h.root, func() (int, bool) { return id.Get(), true }, fetch)

	// Creation and source changes before any read must NOT start fetch.
	none()
	id.Set(2)
	none()

	// First read via Pending activates and starts fetch for latest source (2).
	if !am.Pending() {
		t.Fatal("am.Pending() = false right after first read, want true")
	}
	l := next()
	if l.src != 2 {
		t.Fatalf("first fetch src = %d, want 2", l.src)
	}
	if v, ok := am.Latest(); ok || v != "" {
		t.Fatalf("Latest before resolve = (%q, %v), want (\"\", false)", v, ok)
	}

	endAsyncLoad(h, l, loadReply{v: "two"})
	if am.Pending() {
		t.Fatal("am.Pending() = true after resolve")
	}
	if got := am.Get(); got != "two" {
		t.Fatalf("am.Get() = %q, want %q", got, "two")
	}
	if v, ok := am.Latest(); !ok || v != "two" {
		t.Fatalf("am.Latest() = (%q, %v), want (\"two\", true)", v, ok)
	}
}

func TestAsyncMemoNeedsAHost(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewAsyncMemo without a host did not panic")
		}
	}()
	NewAsyncMemo[int](testRoot(RootOptions{}), nil, func(context.Context, int) (string, error) { return "", nil })
}

func TestAsyncMemoNilSourceAndUnsetSource(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, none := asyncLoads[int](t)

	// Nil source loads once on first read (or Refetch) with zero S.
	once := NewAsyncMemo[int](h.root, nil, fetch)
	none()
	once.Refetch()
	l := next()
	if l.src != 0 {
		t.Fatalf("nil source src = %d, want 0", l.src)
	}
	endAsyncLoad(h, l, loadReply{v: "a"})
	none()
	if got := once.Get(); got != "a" {
		t.Fatalf("once.Get() = %q, want %q", got, "a")
	}

	// Source returning ok == false skips loading and clears pending.
	fetch2, next2, none2 := asyncLoads[int](t)
	user := NewSignal(h.root, 0)
	opt := NewAsyncMemo(h.root, func() (int, bool) { return user.Get(), user.Get() != 0 }, fetch2)
	if opt.Pending() {
		t.Fatal("unset source reported pending")
	}
	none2()

	user.Set(7)
	l2 := next2()
	if !opt.Pending() {
		t.Fatal("set source not pending")
	}
	user.Set(0)
	cancelled(t, l2.ctx)
	if opt.Pending() {
		t.Fatal("unset source stayed pending")
	}
	endAsyncLoad(h, l2, loadReply{v: "late"})
	if _, ok := opt.Latest(); ok {
		t.Fatal("late result from skipped load was applied")
	}
}

func TestAsyncMemoChainedThroughMemosToTextWatchAndSuspense(t *testing.T) {
	fetchUser, nextUser, noneUser := asyncLoads[int](t)
	fetchOrg, nextOrg, noneOrg := asyncLoads[string](t)

	var id *Signal[int]
	var watched []string

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		id = NewSignal(cx, 1)
		// Created outside Suspense to verify cross-boundary suspension propagation.
		user := NewAsyncMemo(cx, func() (int, bool) { return id.Get(), true }, fetchUser)
		orgKey := NewMemo(cx, func() string { return "org:" + user.Get() })
		org := NewAsyncMemo(cx, func() (string, bool) { return orgKey.Get(), true }, fetchOrg)
		summary := NewMemo(cx, func() string { return user.Get() + "@" + org.Get() })

		Watch(cx, summary.Get, func(v string) {
			watched = append(watched, v)
		})

		return Suspense{
			Content: func(cx *Scope) Node {
				return Text{ContentFunc: summary.Get, TestID: "summary"}
			},
			Fallback: func(*Scope) Node {
				return Text{Content: "loading", TestID: "fallback"}
			},
		}
	})
	h.commit()

	// Step 1: user fetch starts, org fetch MUST NOT start yet!
	u1 := nextUser()
	if u1.src != 1 {
		t.Fatalf("u1.src = %d, want 1", u1.src)
	}
	noneOrg()
	if !h.exists("fallback") || !h.find("summary").hidden {
		t.Fatal("Suspense did not show fallback while upstream AsyncMemo was pending")
	}
	if len(watched) != 0 {
		t.Fatalf("Watch applied before chain resolved: %v", watched)
	}

	// Step 2: user resolves -> org fetch starts; Suspense stays on fallback.
	endAsyncLoad(h, u1, loadReply{v: "alice"})
	h.commit()
	o1 := nextOrg()
	if o1.src != "org:alice" {
		t.Fatalf("o1.src = %q, want %q", o1.src, "org:alice")
	}
	if !h.exists("fallback") || !h.find("summary").hidden {
		t.Fatal("Suspense left fallback while downstream AsyncMemo was still pending")
	}
	if len(watched) != 0 {
		t.Fatalf("Watch applied while downstream AsyncMemo was pending: %v", watched)
	}

	// Step 3: org resolves -> Suspense shows Content, Watch applies.
	endAsyncLoad(h, o1, loadReply{v: "acme"})
	h.commit()
	if h.exists("fallback") || h.find("summary").hidden || h.find("summary").text.content != "alice@acme" {
		t.Fatalf("resolved view = fallback:%v hidden:%v text:%q",
			h.exists("fallback"), h.find("summary").hidden, h.find("summary").text.content)
	}
	if !slices.Equal(watched, []string{"alice@acme"}) {
		t.Fatalf("watched = %v, want [alice@acme]", watched)
	}

	// Step 4: changing id outside a Transition re-suspends cleanly through the whole chain.
	id.Set(2)
	h.commit()
	u2 := nextUser()
	noneOrg()
	if !h.exists("fallback") || !h.find("summary").hidden {
		t.Fatal("Suspense did not re-suspend on non-transition refresh")
	}
	endAsyncLoad(h, u2, loadReply{v: "bob"})
	h.commit()
	o2 := nextOrg()
	if o2.src != "org:bob" {
		t.Fatalf("o2.src = %q, want %q", o2.src, "org:bob")
	}
	if !h.exists("fallback") {
		t.Fatal("Suspense left fallback before second org load finished")
	}
	endAsyncLoad(h, o2, loadReply{v: "globex"})
	h.commit()
	if h.exists("fallback") || h.find("summary").hidden || h.find("summary").text.content != "bob@globex" {
		t.Fatalf("second resolved view = fallback:%v hidden:%v text:%q",
			h.exists("fallback"), h.find("summary").hidden, h.find("summary").text.content)
	}
	if !slices.Equal(watched, []string{"alice@acme", "bob@globex"}) {
		t.Fatalf("watched = %v, want [alice@acme bob@globex]", watched)
	}
	noneUser()
	noneOrg()
}

func TestAsyncMemoSuspenseNestedAndDisposedReaderAndDynamic(t *testing.T) {
	fetch, next, _ := asyncLoads[int](t)
	var showReader *Signal[bool]

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		am := NewAsyncMemo[int](cx, nil, fetch)
		derived := NewMemo(cx, func() string { return "D:" + am.Get() })
		showReader = NewSignal(cx, true)
		return Suspense{
			Content: func(cx *Scope) Node {
				return View{Children: []Node{
					Text{Content: "outer", TestID: "outer"},
					Suspense{
						Content: func(cx *Scope) Node {
							return View{Children: []Node{
								Text{Content: "inner-static", TestID: "inner-static"},
								Show{When: showReader.Get, Then: func(*Scope) Node {
									return Dynamic(func(*Scope) Node {
										return Text{Content: derived.Get(), TestID: "dyn"}
									})
								}},
							}}
						},
						Fallback: func(*Scope) Node { return Text{Content: "inner-fb", TestID: "inner-fb"} },
					},
				}}
			},
			Fallback: func(*Scope) Node { return Text{Content: "outer-fb", TestID: "outer-fb"} },
		}
	})
	h.commit()
	l := next()

	// Inner Suspense suspends; outer Suspense stays visible.
	if h.exists("outer-fb") || h.find("outer").hidden || !h.exists("inner-fb") {
		t.Fatal("nested Suspense did not isolate pending AsyncMemo")
	}

	// Disposing the reading subtree immediately unsuspends the inner Suspense.
	showReader.Set(false)
	h.commit()
	if h.exists("inner-fb") || h.find("inner-static").hidden {
		t.Fatal("inner Suspense stayed suspended after reading subtree was disposed")
	}

	// Re-mounting while still pending suspends again, then resolves cleanly.
	showReader.Set(true)
	h.commit()
	if !h.exists("inner-fb") {
		t.Fatal("re-mounted Dynamic reading pending AsyncMemo did not suspend")
	}
	endAsyncLoad(h, l, loadReply{v: "ready"})
	h.commit()
	if h.exists("inner-fb") || !h.exists("dyn") || h.find("dyn").text.content != "D:ready" {
		t.Fatalf("after resolve: fb=%v dyn=%v", h.exists("inner-fb"), h.exists("dyn"))
	}
}

func TestAsyncMemoCancellationOnSourceChangeAndDisposal(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, _ := asyncLoads[int](t)

	id := NewSignal(h.root, 1)
	owner := h.root.Child()
	am := NewAsyncMemo(owner, func() (int, bool) { return id.Get(), true }, fetch)

	_ = am.Pending()
	l1 := next()

	// Source change cancels l1 and drops its late result.
	id.Set(2)
	cancelled(t, l1.ctx)
	l2 := next()
	endAsyncLoad(h, l2, loadReply{v: "two"})
	endAsyncLoad(h, l1, loadReply{v: "one-stale"})
	if got := am.Get(); got != "two" {
		t.Fatalf("got %q, want %q", got, "two")
	}

	// Owner disposal cancels in-flight fetch and drops late result.
	id.Set(3)
	l3 := next()
	owner.Dispose()
	cancelled(t, l3.ctx)
	endAsyncLoad(h, l3, loadReply{v: "three-late"})
	if v, ok := am.Latest(); !ok || v != "two" {
		t.Fatalf("after owner disposal Latest = (%q, %v), want (\"two\", true)", v, ok)
	}
}

func TestAsyncMemoEqualDeduplicationAndMutate(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch, next, _ := asyncLoads[int](t)

	am := NewAsyncMemoFunc[int](h.root, nil, fetch, func(a, b string) bool { return a == b })

	latestRuns := 0
	var lastLatest string
	h.root.Effect(func() {
		v, ok := am.Latest()
		if ok {
			latestRuns++
			lastLatest = v
		}
	})

	l1 := next()
	// Optimistic Mutate before first load resolves.
	am.Mutate("optimistic")
	if latestRuns != 1 || lastLatest != "optimistic" {
		t.Fatalf("after Mutate: runs=%d last=%q", latestRuns, lastLatest)
	}
	// Mutating to equal value must not churn subscribers.
	am.Mutate("optimistic")
	if latestRuns != 1 {
		t.Fatalf("equal Mutate churned Latest: runs=%d", latestRuns)
	}

	// First fetch resolves to "server".
	endAsyncLoad(h, l1, loadReply{v: "server"})
	if latestRuns != 2 || lastLatest != "server" {
		t.Fatalf("after first resolve: runs=%d last=%q", latestRuns, lastLatest)
	}

	// Refetch returning equal "server" must not churn Latest().
	am.Refetch()
	l2 := next()
	endAsyncLoad(h, l2, loadReply{v: "server"})
	if latestRuns != 2 || am.Pending() {
		t.Fatalf("equal refetch: latestRuns=%d pending=%v", latestRuns, am.Pending())
	}
}

func TestAsyncMemoErrorsAndCatchIntegration(t *testing.T) {
	boom := errors.New("backend down")

	// 1. Returned error propagates through derived Memo to Catch, while Err() reads without raising.
	fetch, next, _ := asyncLoads[int](t)
	var am *AsyncMemo[string]
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		am = NewAsyncMemo[int](cx, nil, fetch)
		derived := NewMemo(cx, func() string { return "hi " + am.Get() })
		return Catch{
			Try: func(cx *Scope) Node {
				return Suspense{
					Content: func(cx *Scope) Node {
						return Text{ContentFunc: derived.Get, TestID: "content"}
					},
					Fallback: func(*Scope) Node { return Text{Content: "loading", TestID: "loading"} },
				}
			},
			Fallback: func(cx *Scope, err error, _ func()) Node {
				return Text{Content: "caught:" + err.Error(), TestID: "err-fb"}
			},
		}
	})
	h.commit()
	l := next()
	endAsyncLoad(h, l, loadReply{err: boom})
	h.commit()
	if !h.exists("err-fb") || h.find("err-fb").text.content != "caught:backend down" {
		t.Fatalf("Catch fallback did not receive returned error: exists=%v", h.exists("err-fb"))
	}
	if !errors.Is(am.Err(), boom) {
		t.Fatalf("am.Err() = %v, want %v", am.Err(), boom)
	}
	if len(h.errs) != 0 {
		t.Fatalf("unexpected reported errors: %v", h.errs)
	}

	// 2. Panic inside fetch reaches Catch as *PanicError once (no double raise).
	fetch2, next2, _ := asyncLoads[int](t)
	var caughtCount int
	var caughtErr error
	var am2 *AsyncMemo[string]
	h2 := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return Catch{
			Try: func(cx *Scope) Node {
				am2 = NewAsyncMemo[int](cx, nil, fetch2)
				return Text{ContentFunc: am2.Get, TestID: "c2"}
			},
			Fallback: func(cx *Scope, err error, _ func()) Node {
				caughtCount++
				caughtErr = err
				return Text{Content: "panic-fb", TestID: "panic-fb"}
			},
		}
	})
	h2.commit()
	endAsyncLoad(h2, next2(), loadReply{panic: "kaboom"})
	h2.commit()
	var pe *PanicError
	if caughtCount != 1 || !errors.As(caughtErr, &pe) || pe.Value != "kaboom" || len(pe.Stack) == 0 {
		t.Fatalf("caughtCount=%d caughtErr=%v", caughtCount, caughtErr)
	}
	if !errors.As(am2.Err(), &pe) || pe.Value != "kaboom" {
		t.Fatalf("am2.Err() = %v, want *PanicError(kaboom)", am2.Err())
	}
	if len(h2.errs) != 0 {
		t.Fatalf("unexpected reported errors: %v", h2.errs)
	}

	// 3. Panic inside fetch with no Get() reader still reports to Report once (matching Resource).
	h3 := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch3, next3, _ := asyncLoads[int](t)
	am3 := NewAsyncMemo[int](h3.root, nil, fetch3)
	_ = am3.Pending()
	endAsyncLoad(h3, next3(), loadReply{panic: "unobserved"})
	if len(h3.errs) != 1 || !errors.As(h3.errs[0], &pe) || pe.Value != "unobserved" {
		t.Fatalf("reported = %v, want 1 PanicError(unobserved)", h3.errs)
	}

	// 4. Superseded fetch panic is dropped.
	h4 := newHost(t, Size{Width: 100, Height: 100}, nil)
	fetch4, next4, _ := asyncLoads[int](t)
	id4 := NewSignal(h4.root, 1)
	am4 := NewAsyncMemo(h4.root, func() (int, bool) { return id4.Get(), true }, fetch4)
	_ = am4.Pending()
	stale := next4()
	id4.Set(2)
	cancelled(t, stale.ctx)
	fresh := next4()
	endAsyncLoad(h4, stale, loadReply{panic: "stale-boom"})
	if len(h4.errs) != 0 {
		t.Fatalf("superseded panic reported: %v", h4.errs)
	}
	endAsyncLoad(h4, fresh, loadReply{v: "ok"})
	if got := am4.Get(); got != "ok" {
		t.Fatalf("am4.Get() = %q, want %q", got, "ok")
	}

	// 5. Upstream AsyncMemo error propagates through chained AsyncMemo.
	h5 := newHost(t, Size{Width: 200, Height: 200}, nil)
	fetch5a, next5a, none5a := asyncLoads[int](t)
	fetch5b, _, none5b := asyncLoads[string](t)
	am5a := NewAsyncMemo[int](h5.root, nil, fetch5a)
	am5b := NewAsyncMemo(h5.root, func() (string, bool) { return am5a.Get(), true }, fetch5b)
	_ = am5b.Pending()
	endAsyncLoad(h5, next5a(), loadReply{err: boom})
	none5a()
	none5b()
	if am5b.Pending() {
		t.Fatal("chained AsyncMemo stayed pending after upstream error")
	}
	if !errors.Is(am5b.Err(), boom) {
		t.Fatalf("chained am5b.Err() = %v, want %v", am5b.Err(), boom)
	}
}

func TestResourceAwaitInteroperability(t *testing.T) {
	fetch, next, _ := loads(t)
	var r *Resource[string]
	var pendingStates []bool
	var latestStates []string

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		r = NewResource[int](cx, nil, fetch)
		derived := NewMemo(cx, func() string { return "R:" + r.Await() })

		cx.Effect(func() {
			pendingStates = append(pendingStates, IsPending(cx, func() { _ = derived.Get() }))
		})
		cx.Effect(func() {
			v, ok := Latest(cx, derived.Get)
			if ok {
				latestStates = append(latestStates, v)
			} else {
				latestStates = append(latestStates, "<none>")
			}
		})

		return Catch{
			Try: func(cx *Scope) Node {
				return Suspense{
					Content: func(cx *Scope) Node {
						return Text{ContentFunc: derived.Get, TestID: "content"}
					},
					Fallback: func(*Scope) Node { return Text{Content: "loading", TestID: "fallback"} },
				}
			},
			Fallback: func(cx *Scope, err error, _ func()) Node {
				return Text{Content: "err:" + err.Error(), TestID: "err"}
			},
		}
	})
	h.commit()

	l1 := next()
	if !h.exists("fallback") || !h.find("content").hidden {
		t.Fatal("Suspense did not suspend for Resource.Await()")
	}
	if !slices.Equal(pendingStates, []bool{true}) {
		t.Fatalf("pendingStates = %v, want [true]", pendingStates)
	}
	if !slices.Equal(latestStates, []string{"<none>"}) {
		t.Fatalf("latestStates = %v, want [<none>]", latestStates)
	}

	h.end(l1, loadReply{v: "one"})
	h.commit()
	if h.exists("fallback") || h.find("content").hidden || h.find("content").text.content != "R:one" {
		t.Fatalf("after resolve: fallback=%v hidden=%v text=%q",
			h.exists("fallback"), h.find("content").hidden, h.find("content").text.content)
	}
	if !slices.Equal(pendingStates, []bool{true, false}) {
		t.Fatalf("pendingStates = %v, want [true false]", pendingStates)
	}
	if !slices.Equal(latestStates, []string{"<none>", "R:one"}) {
		t.Fatalf("latestStates = %v, want [<none> R:one]", latestStates)
	}

	// Non-transition Refetch suspends Suspense while Latest keeps showing R:one and IsPending turns true.
	r.Refetch()
	l2 := next()
	h.commit()
	if !h.exists("fallback") {
		t.Fatal("non-transition Refetch did not suspend Resource.Await()")
	}
	if pendingStates[len(pendingStates)-1] != true {
		t.Fatalf("IsPending did not report true during refresh: %v", pendingStates)
	}
	if latestStates[len(latestStates)-1] != "R:one" {
		t.Fatalf("Latest did not preserve R:one during refresh: %v", latestStates)
	}

	// Error routes to Catch cleanly.
	h.end(l2, loadReply{err: errors.New("boom")})
	h.commit()
	if !h.exists("err") || h.find("err").text.content != "err:boom" {
		t.Fatalf("Resource.Await error did not reach Catch: exists=%v", h.exists("err"))
	}
}

func TestIsPendingDynamicReactivityAndNoSuspenseLeak(t *testing.T) {
	fetch, next, _ := asyncLoads[int](t)
	var am *AsyncMemo[string]
	var states []bool

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return Suspense{
			Content: func(cx *Scope) Node {
				am = NewAsyncMemo[int](cx, nil, fetch)
				derived := NewMemo(cx, func() string { return am.Get() + "!" })
				return Text{
					TestID: "status",
					ContentFunc: func() string {
						p := IsPending(cx, func() { _ = derived.Get() })
						states = append(states, p)
						if p {
							return "busy"
						}
						return "idle"
					},
				}
			},
			Fallback: func(*Scope) Node { return Text{Content: "fb", TestID: "fb"} },
		}
	})
	h.commit()

	// Reading only inside IsPending must NOT trigger enclosing Suspense.
	l1 := next()
	if h.exists("fb") || h.find("status").hidden || h.find("status").text.content != "busy" {
		t.Fatalf("IsPending leaked into Suspense or wrong text: fb=%v text=%q", h.exists("fb"), h.find("status").text.content)
	}

	endAsyncLoad(h, l1, loadReply{v: "ok"})
	h.commit()
	if h.find("status").text.content != "idle" {
		t.Fatalf("status = %q, want idle", h.find("status").text.content)
	}

	// Refreshing flips back to busy, then back to idle.
	am.Refetch()
	l2 := next()
	h.commit()
	if h.find("status").text.content != "busy" || h.exists("fb") {
		t.Fatalf("during refetch: status=%q fb=%v", h.find("status").text.content, h.exists("fb"))
	}
	endAsyncLoad(h, l2, loadReply{v: "ok2"})
	h.commit()
	if h.find("status").text.content != "idle" {
		t.Fatalf("after refetch: status=%q, want idle", h.find("status").text.content)
	}
	if !slices.Equal(states, []bool{true, false, true, false}) {
		t.Fatalf("IsPending states = %v, want [true false true false]", states)
	}

	// Erroring clears pending without crashing IsPending.
	am.Refetch()
	l3 := next()
	endAsyncLoad(h, l3, loadReply{err: errors.New("fail")})
	h.commit()
	if h.find("status").text.content != "idle" || len(h.errs) != 0 {
		t.Fatalf("after error: status=%q errs=%v", h.find("status").text.content, h.errs)
	}
}

func TestLatestValuePreference(t *testing.T) {
	h := newHost(t, Size{Width: 200, Height: 200}, nil)
	fetch, next, _ := asyncLoads[int](t)

	id := NewSignal(h.root, 1)
	am := NewAsyncMemo(h.root, func() (int, bool) { return id.Get(), true }, fetch)
	derived := NewMemo(h.root, func() string { return "v=" + am.Get() })

	type snap struct {
		v  string
		ok bool
	}
	var got []snap
	h.root.Effect(func() {
		v, ok := Latest(h.root, derived.Get)
		got = append(got, snap{v, ok})
	})

	l1 := next()
	if len(got) != 1 || got[0] != (snap{"", false}) {
		t.Fatalf("before initial resolve: got = %+v", got)
	}

	endAsyncLoad(h, l1, loadReply{v: "first"})
	if got[len(got)-1] != (snap{"v=first", true}) {
		t.Fatalf("after initial resolve: got = %+v", got)
	}

	// Refreshing keeps returning previous derived value ("v=first", true).
	id.Set(2)
	l2 := next()
	if got[len(got)-1] != (snap{"v=first", true}) {
		t.Fatalf("during refresh: got = %+v", got)
	}

	endAsyncLoad(h, l2, loadReply{v: "second"})
	if got[len(got)-1] != (snap{"v=second", true}) {
		t.Fatalf("after refresh: got = %+v", got)
	}
}

func TestTransitionTracksChainedLoadsAndPreventsSuspenseFallbackFlash(t *testing.T) {
	fetchUser, nextUser, noneUser := asyncLoads[int](t)
	fetchOrg, nextOrg, noneOrg := asyncLoads[string](t)

	var id *Signal[int]
	var tr *AsyncTransition
	var trPendingHistory []bool
	var isPendingVal bool

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		id = NewSignal(cx, 1)
		tr = NewAsyncTransition(cx)
		user := NewAsyncMemo(cx, func() (int, bool) { return id.Get(), true }, fetchUser)
		orgKey := NewMemo(cx, func() string { return "org:" + user.Get() })
		org := NewAsyncMemo(cx, func() (string, bool) { return orgKey.Get(), true }, fetchOrg)
		label := NewMemo(cx, func() string { return user.Get() + "/" + org.Get() })

		cx.Effect(func() {
			trPendingHistory = append(trPendingHistory, tr.Pending())
		})
		cx.Effect(func() {
			isPendingVal = IsPending(cx, func() { _ = label.Get() })
		})

		return Suspense{
			Content: func(cx *Scope) Node {
				return Text{ContentFunc: label.Get, TestID: "label"}
			},
			Fallback: func(*Scope) Node {
				return Text{Content: "loading", TestID: "fallback"}
			},
		}
	})
	h.commit()

	// Initial load (no prior value) shows fallback.
	u1 := nextUser()
	if !h.exists("fallback") {
		t.Fatal("initial load did not show fallback")
	}
	endAsyncLoad(h, u1, loadReply{v: "alice"})
	o1 := nextOrg()
	endAsyncLoad(h, o1, loadReply{v: "acme"})
	h.commit()
	if h.exists("fallback") || h.find("label").hidden || h.find("label").text.content != "alice/acme" {
		t.Fatalf("initial resolved = fb:%v hidden:%v text:%q",
			h.exists("fallback"), h.find("label").hidden, h.find("label").text.content)
	}
	if tr.Pending() || isPendingVal {
		t.Fatalf("before transition: tr.Pending=%v isPending=%v", tr.Pending(), isPendingVal)
	}

	// Start a Transition updating id=2.
	tr.Start(func() {
		id.Set(2)
	})
	h.commit()

	// Step 1: user fetch starts; org fetch MUST NOT refetch old "org:alice"!
	u2 := nextUser()
	if u2.src != 2 {
		t.Fatalf("u2.src = %d, want 2", u2.src)
	}
	noneOrg()
	// Suspense MUST NOT flash back to Fallback; old value stays displayed!
	if h.exists("fallback") || h.find("label").hidden || h.find("label").text.content != "alice/acme" {
		t.Fatalf("during transition step 1: fb=%v hidden=%v text=%q",
			h.exists("fallback"), h.find("label").hidden, h.find("label").text.content)
	}
	if !tr.Pending() || !isPendingVal {
		t.Fatalf("during transition step 1: tr.Pending=%v isPending=%v, want true true", tr.Pending(), isPendingVal)
	}

	// Step 2: user resolves -> chained org fetch joins the SAME transition without Pending flickering false!
	endAsyncLoad(h, u2, loadReply{v: "bob"})
	h.commit()
	o2 := nextOrg()
	if o2.src != "org:bob" {
		t.Fatalf("o2.src = %q, want %q", o2.src, "org:bob")
	}
	// user has resolved to "bob" while org keeps its previous value "acme" during the transition.
	if h.exists("fallback") || h.find("label").hidden || h.find("label").text.content != "bob/acme" {
		t.Fatalf("during transition step 2: fb=%v hidden=%v text=%q",
			h.exists("fallback"), h.find("label").hidden, h.find("label").text.content)
	}
	if !tr.Pending() || !isPendingVal {
		t.Fatalf("during transition step 2: tr.Pending=%v isPending=%v, want true true", tr.Pending(), isPendingVal)
	}

	// Step 3: org resolves -> new value displays, tr.Pending() and IsPending both become false!
	endAsyncLoad(h, o2, loadReply{v: "globex"})
	h.commit()
	if h.exists("fallback") || h.find("label").hidden || h.find("label").text.content != "bob/globex" {
		t.Fatalf("after transition: fb=%v hidden=%v text=%q",
			h.exists("fallback"), h.find("label").hidden, h.find("label").text.content)
	}
	if tr.Pending() || isPendingVal {
		t.Fatalf("after transition: tr.Pending=%v isPending=%v, want false false", tr.Pending(), isPendingVal)
	}
	// Verify tr.Pending() transitioned cleanly: false -> true -> false (no intermediate false flicker!).
	if !slices.Equal(trPendingHistory, []bool{false, true, false}) {
		t.Fatalf("trPendingHistory = %v, want [false true false]", trPendingHistory)
	}
	noneUser()
	noneOrg()

	// Synchronous-only transition with no async loads keeps Pending false.
	other := NewSignal(h.root, 0)
	tr.Start(func() { other.Set(1) })
	if tr.Pending() || len(trPendingHistory) != 3 {
		t.Fatalf("sync-only transition changed Pending: pending=%v history=%v", tr.Pending(), trPendingHistory)
	}
}

func TestTransitionWithResourceAwait(t *testing.T) {
	fetch, next, _ := loads(t)
	var id *Signal[int]
	var tr *AsyncTransition
	var isPend bool

	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		id = NewSignal(cx, 1)
		tr = NewAsyncTransition(cx)
		r := NewResource(cx, func() (int, bool) { return id.Get(), true }, fetch)
		cx.Effect(func() {
			isPend = IsPending(cx, func() { _ = r.Await() })
		})
		return Suspense{
			Content: func(cx *Scope) Node {
				return Text{ContentFunc: r.Await, TestID: "text"}
			},
			Fallback: func(*Scope) Node { return Text{Content: "loading", TestID: "fallback"} },
		}
	})
	h.commit()

	h.end(next(), loadReply{v: "v1"})
	h.commit()
	if h.exists("fallback") || h.find("text").text.content != "v1" {
		t.Fatal("initial Resource.Await did not settle")
	}

	tr.Start(func() { id.Set(2) })
	l2 := next()
	h.commit()
	if h.exists("fallback") || h.find("text").hidden || h.find("text").text.content != "v1" {
		t.Fatalf("Resource.Await flashed fallback during transition: fb=%v text=%q", h.exists("fallback"), h.find("text").text.content)
	}
	if !tr.Pending() || !isPend {
		t.Fatalf("during Resource transition: tr.Pending=%v isPend=%v", tr.Pending(), isPend)
	}

	h.end(l2, loadReply{v: "v2"})
	h.commit()
	if h.exists("fallback") || h.find("text").text.content != "v2" || tr.Pending() || isPend {
		t.Fatalf("after Resource transition: fb=%v text=%q tr.Pending=%v isPend=%v",
			h.exists("fallback"), h.find("text").text.content, tr.Pending(), isPend)
	}
}

func TestAsyncMemoConcurrentRaceSafety(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	id := NewSignal(h.root, 0)
	tr := NewAsyncTransition(h.root)

	am := NewAsyncMemo(h.root, func() (int, bool) { return id.Get(), true }, func(ctx context.Context, n int) (string, error) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Millisecond):
			return fmt.Sprintf("item-%d", n), nil
		}
	})

	var last string
	stop := Watch(h.root, am.Get, func(v string) {
		last = v
	})
	defer stop()

	for i := 1; i <= 20; i++ {
		if i%2 == 0 {
			tr.Start(func() { id.Set(i) })
		} else {
			id.Set(i)
		}
		h.drain()
	}

	deadline := time.Now().Add(5 * time.Second)
	for (am.Pending() || tr.Pending()) && time.Now().Before(deadline) {
		h.waitPost()
		h.drain()
	}

	if last != "item-20" {
		t.Fatalf("last = %q, want %q", last, "item-20")
	}
	if tr.Pending() || am.Pending() {
		t.Fatalf("still pending after drain: tr=%v am=%v", tr.Pending(), am.Pending())
	}
}
