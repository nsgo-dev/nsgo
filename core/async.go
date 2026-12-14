package core

import (
	"context"
	"runtime/debug"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// asyncSource is a lightweight internal reactive source embedded inside
// AsyncMemo to track value, latest, pending, error, and refetch subscribers
// independently without allocating separate user-visible signals.
type asyncSource struct {
	signalCausal
	subs subscribers
}

func (s *asyncSource) readers() *subscribers { return &s.subs }
func (s *asyncSource) refresh()              {}
func (s *asyncSource) comp() *computation    { return nil }

func (s *asyncSource) notify(rt *runtime) {
	if len(s.subs.list) == 0 {
		return
	}
	if driver.TraceCauses {
		rt.noteWrite()
	}
	writeTok := rt.beginSignalWrite(&s.signalCausal)
	rt.batch++
	s.subs.notify(dirty)
	rt.endSignalWrite(writeTok)
	rt.batch--
	rt.maybeFlush()
}

// AsyncMemo is a lazy-on-read, graph-native async derived value. It does not
// evaluate its source or start fetching until first read (Get, Latest, Pending,
// Err) or explicitly triggered via Refetch. Reading Get while a load or an
// upstream async dependency is in flight propagates pending state transparently
// through Memos, Effects, Watch, Suspense, IsPending, Latest and Transition.
//
// Like a signal's, its methods belong to the graph's goroutine.
type AsyncMemo[T any] struct {
	owner *Scope
	rt    *runtime
	equal func(a, b T) bool
	start func()

	value              T
	hasValue           bool
	err                error
	loading            bool
	upstreamPending    bool
	panicRaised        bool
	activated          bool
	runID              uint64
	loadTransition     *AsyncTransition
	upstreamTransition *AsyncTransition
	srcComp            *computation
	cancelFetch        context.CancelFunc

	valSubs     asyncSource
	latestSubs  asyncSource
	pendingSubs asyncSource
	errSubs     asyncSource
	triggerSubs asyncSource
}

// NewAsyncMemo returns a lazy async memo that runs fetch(ctx, src) on a worker
// goroutine whenever source produces a new src with ok true, and on Refetch.
// source runs tracked on the graph's goroutine; with ok false no load runs and
// pending clears, and a nil source loads once with S's zero value. Because
// source runs inside the reactive graph, reading another AsyncMemo.Get or
// Resource.Await inside source chains naturally without starting fetch until
// upstream resolves. Only the latest load counts; superseded loads and owner
// disposal cancel ctx and drop late results.
//
// Results reach the graph through Scope.Post, so the graph needs a host.
func NewAsyncMemo[S, T any](cx *Scope, source func() (S, bool), fetch func(ctx context.Context, src S) (T, error)) *AsyncMemo[T] {
	return NewAsyncMemoFunc(cx, source, fetch, nil)
}

// NewAsyncMemoFunc is NewAsyncMemo with a custom equality function for resolved
// values. When equal returns true on a refetch, unchanged values avoid
// unnecessary downstream churn.
func NewAsyncMemoFunc[S, T any](cx *Scope, source func() (S, bool), fetch func(ctx context.Context, src S) (T, error), equal func(a, b T) bool) *AsyncMemo[T] {
	cx.rt.check()
	if cx.rt.post == nil {
		panic("core: NewAsyncMemo needs a host: start the scope's graph with an engine or a test driver")
	}
	owner := cx.current()
	a := &AsyncMemo[T]{
		owner: owner,
		rt:    cx.rt,
		equal: equal,
	}
	a.start = func() {
		c := newComputation(a.owner, renderEffect, nil)
		if c.Disposed() {
			return
		}
		c.flags |= compNoSuspense | compStrictAsync
		ca := c.ensureAsync()
		ca.onNotReady = a.onSourceNotReady
		ca.onAsyncErr = a.onSourceError
		c.effect = func() {
			a.rt.track(&a.triggerSubs, &a.triggerSubs.subs)
			var src S
			ok := true
			if source != nil {
				src, ok = source()
			}
			prevObs := a.rt.observer
			a.rt.observer = nil
			defer func() { a.rt.observer = prevObs }()
			if !ok {
				a.skip()
				return
			}
			a.beginFetch(func(ctx context.Context) (T, error) {
				return fetch(ctx, src)
			})
		}
		a.srcComp = c
		c.run()
	}
	if !owner.closing() {
		owner.Cleanup(func() {
			a.cancelLoad()
			a.releaseTransition()
		})
	}
	return a
}

func (a *AsyncMemo[T]) activate() {
	if a.activated || a.owner.closing() {
		return
	}
	a.activated = true
	a.start()
}

func (a *AsyncMemo[T]) isPending() bool {
	return a.loading || a.upstreamPending
}

func (a *AsyncMemo[T]) activeTransition() *AsyncTransition {
	if a.loadTransition != nil && a.loadTransition.active() {
		return a.loadTransition
	}
	if a.upstreamTransition != nil && a.upstreamTransition.active() {
		return a.upstreamTransition
	}
	return nil
}

func (a *AsyncMemo[T]) cancelLoad() {
	if a.cancelFetch != nil {
		a.cancelFetch()
		a.cancelFetch = nil
	}
	a.runID++
	a.loading = false
}

func (a *AsyncMemo[T]) releaseTransition() {
	if tr := a.loadTransition; tr != nil {
		a.loadTransition = nil
		tr.doneLoad()
	}
}

func (a *AsyncMemo[T]) onSourceNotReady(tr *AsyncTransition) {
	wasPending := a.isPending()
	wasTrans := a.activeTransition()
	a.cancelLoad()
	a.releaseTransition()
	a.upstreamPending = true
	a.upstreamTransition = tr
	nowPending := a.isPending()
	nowTrans := a.activeTransition()
	if nowPending != wasPending {
		a.pendingSubs.notify(a.rt)
	}
	if nowPending != wasPending || nowTrans != wasTrans {
		a.valSubs.notify(a.rt)
	}
}

func (a *AsyncMemo[T]) onSourceError(err error) {
	wasPending := a.isPending()
	wasErr := a.err
	a.cancelLoad()
	a.releaseTransition()
	a.upstreamPending = false
	a.upstreamTransition = nil
	a.err = err
	a.panicRaised = false
	if wasPending {
		a.pendingSubs.notify(a.rt)
	}
	if wasErr != err {
		a.errSubs.notify(a.rt)
	}
	if wasPending || wasErr != err {
		a.valSubs.notify(a.rt)
	}
}

func (a *AsyncMemo[T]) skip() {
	wasPending := a.isPending()
	wasTrans := a.activeTransition()
	a.cancelLoad()
	a.releaseTransition()
	a.upstreamPending = false
	a.upstreamTransition = nil
	if wasPending {
		a.pendingSubs.notify(a.rt)
	}
	if wasPending || wasTrans != nil {
		a.valSubs.notify(a.rt)
	}
}

func (a *AsyncMemo[T]) beginFetch(fn func(ctx context.Context) (T, error)) {
	wasPending := a.isPending()
	wasErr := a.err
	wasTrans := a.activeTransition()

	a.cancelLoad()
	run := a.runID
	a.loading = true
	a.upstreamPending = false
	a.upstreamTransition = nil
	a.panicRaised = false

	// Acquire the new transition ref before releasing the old one so
	// superseding within the same transition never flickers Pending() to false.
	newTr := a.rt.activeTransition
	if newTr != nil && !newTr.owner.Disposed() {
		newTr.addLoad()
	} else {
		newTr = nil
	}
	oldTr := a.loadTransition
	a.loadTransition = newTr
	if oldTr != nil {
		oldTr.doneLoad()
	}

	ctx, cancel := context.WithCancel(a.srcComp.context())
	a.cancelFetch = cancel

	nowPending := a.isPending()
	nowTrans := a.activeTransition()
	if nowPending != wasPending {
		a.pendingSubs.notify(a.rt)
	}
	if nowPending != wasPending || nowTrans != wasTrans || wasErr != nil {
		a.valSubs.notify(a.rt)
	}

	go a.load(ctx, run, fn)
}

func (a *AsyncMemo[T]) load(ctx context.Context, run uint64, fn func(context.Context) (T, error)) {
	var v T
	var err error
	var failure *PanicError
	func() {
		defer func() {
			if x := recover(); x != nil {
				failure = &PanicError{Value: x, Stack: debug.Stack()}
			}
		}()
		v, err = fn(ctx)
	}()
	// Post drops the callback if a.owner has already been disposed.
	a.owner.Post(func() {
		if run != a.runID || !a.loading {
			return
		}
		a.loading = false
		if a.cancelFetch != nil {
			a.cancelFetch()
			a.cancelFetch = nil
		}
		tr := a.loadTransition
		a.loadTransition = nil
		if tr != nil {
			a.rt.continueTransition(tr)
		}

		if failure != nil {
			err = failure
		}
		if err != nil {
			a.err = err
			a.panicRaised = false
			a.pendingSubs.notify(a.rt)
			a.errSubs.notify(a.rt)
			a.valSubs.notify(a.rt)
			if failure != nil {
				a.rt.deferAfterFlush(func() {
					if !a.panicRaised && !a.owner.Disposed() && a.runID == run && a.err == err {
						a.panicRaised = true
						a.owner.rt.raise(a.owner, failure)
					}
				})
			}
			return
		}

		prevErr := a.err
		a.err = nil
		valChanged := !a.hasValue || a.equal == nil || !a.equal(a.value, v)
		if valChanged {
			a.value = v
			a.hasValue = true
		}
		a.pendingSubs.notify(a.rt)
		if prevErr != nil {
			a.errSubs.notify(a.rt)
		}
		if valChanged {
			a.latestSubs.notify(a.rt)
		}
		a.valSubs.notify(a.rt)
	})
}

// Get returns the resolved value and subscribes the running computation.
// While loading (with no value yet, or refreshing outside Latest or an active
// Transition), Get propagates pending state through the reactive graph. If the
// last load failed, Get raises the error to the nearest Catch.
func (a *AsyncMemo[T]) Get() T {
	a.rt.check()
	a.activate()
	a.rt.track(&a.valSubs, &a.valSubs.subs)
	if a.isPending() {
		if a.rt.pendingFlag != nil {
			*a.rt.pendingFlag = true
		}
		tr := a.activeTransition()
		if a.rt.strictAsync {
			if tr != nil {
				a.rt.strictTransition = tr
			}
			panic(errNotReady)
		}
		if a.hasValue && (a.rt.latestDepth > 0 || tr != nil) {
			if a.rt.pendingFlag == nil && a.rt.latestDepth == 0 {
				if obs := a.rt.observer; obs != nil {
					obs.flags |= compStalePending
					if tr != nil {
						obs.ensureAsync().staleTransition = tr
					}
				}
			}
			return a.value
		}
		panic(errNotReady)
	}
	if a.err != nil {
		a.panicRaised = true
		a.rt.raiseAsyncError(a.owner, a.err)
		var zero T
		return zero
	}
	return a.value
}

// Latest returns the last resolved value without suspending, with ok false
// before the first resolution. Subscribes the running computation.
func (a *AsyncMemo[T]) Latest() (T, bool) {
	a.rt.check()
	a.activate()
	a.rt.track(&a.latestSubs, &a.latestSubs.subs)
	if !a.hasValue {
		var zero T
		return zero, false
	}
	return a.value, true
}

// Pending reports whether a load or upstream async dependency is in flight.
// Subscribes the running computation.
func (a *AsyncMemo[T]) Pending() bool {
	a.rt.check()
	a.activate()
	a.rt.track(&a.pendingSubs, &a.pendingSubs.subs)
	return a.isPending()
}

// Err returns the last load error without raising. Subscribes the running
// computation.
func (a *AsyncMemo[T]) Err() error {
	a.rt.check()
	a.activate()
	a.rt.track(&a.errSubs, &a.errSubs.subs)
	return a.err
}

// Refetch forces a reload from the current source.
func (a *AsyncMemo[T]) Refetch() {
	a.rt.check()
	if a.owner.closing() {
		return
	}
	if !a.activated {
		a.activate()
		return
	}
	a.triggerSubs.notify(a.rt)
}

// Mutate sets the value locally without starting a load and clears any error.
// A load still in flight replaces the value when it resolves.
func (a *AsyncMemo[T]) Mutate(v T) {
	a.rt.check()
	if a.owner.closing() {
		return
	}
	prevErr := a.err
	a.err = nil
	valChanged := !a.hasValue || a.equal == nil || !a.equal(a.value, v)
	if valChanged {
		a.value = v
		a.hasValue = true
	}
	a.rt.batch++
	defer func() {
		a.rt.batch--
		a.rt.maybeFlush()
	}()
	if prevErr != nil {
		a.errSubs.notify(a.rt)
	}
	if valChanged {
		a.latestSubs.notify(a.rt)
	}
	if valChanged || prevErr != nil {
		a.valSubs.notify(a.rt)
	}
}

// IsPending runs fn while tracking dependencies in the caller's observer and
// reports whether any read inside fn encountered a pending AsyncMemo, derived
// Memo, or Resource.Await, without suspending the caller.
func IsPending(cx *Scope, fn func()) (pending bool) {
	cx.rt.check()
	rt := cx.rt
	var hit bool
	prevFlag := rt.pendingFlag
	rt.pendingFlag = &hit
	defer func() {
		rt.pendingFlag = prevFlag
		if r := recover(); r != nil {
			if r == errNotReady {
				pending = true
				return
			}
			if _, ok := r.(asyncErrSentinel); ok {
				pending = false
				return
			}
			panic(r)
		}
		if hit {
			pending = true
		}
	}()
	fn()
	return hit
}

// Latest runs fn preferring the last resolved value of any refreshing
// AsyncMemo, derived Memo, or Resource.Await instead of suspending. If any read
// has not yet resolved a value, Latest returns the zero value and false without
// suspending the caller.
func Latest[T any](cx *Scope, fn func() T) (val T, ok bool) {
	cx.rt.check()
	rt := cx.rt
	rt.latestDepth++
	defer func() {
		rt.latestDepth--
		if r := recover(); r != nil {
			if r == errNotReady {
				var zero T
				val, ok = zero, false
				return
			}
			panic(r)
		}
	}()
	return fn(), true
}

// AsyncTransition tracks async loads triggered by a state update so existing
// UI can keep showing previously resolved values instead of flashing back to
// Suspense's Fallback while Pending reports true.
//
// Named AsyncTransition because Transition in package core is the style
// animation Transition.
type AsyncTransition struct {
	owner    *Scope
	inflight int
	pending  *Signal[bool]
}

// NewAsyncTransition returns a new AsyncTransition owned by the current scope.
func NewAsyncTransition(cx *Scope) *AsyncTransition {
	cx.rt.check()
	owner := cx.current()
	return &AsyncTransition{
		owner:   owner,
		pending: NewSignal(owner, false),
	}
}

// Start runs fn inside a batch and associates any async loads started by the
// resulting update (including chained loads started before the transition
// settles) with this AsyncTransition.
func (tr *AsyncTransition) Start(fn func()) {
	tr.owner.rt.check()
	if tr.owner.Disposed() {
		return
	}
	rt := tr.owner.rt
	prev := rt.activeTransition
	rt.activeTransition = tr
	rt.batch++
	defer func() {
		rt.batch--
		if rt.batch == 0 && !rt.flushing {
			rt.flush()
			rt.activeTransition = prev
		} else {
			rt.deferAfterFlush(func() {
				if rt.activeTransition == tr {
					rt.activeTransition = prev
				}
			})
		}
	}()
	fn()
}

// Pending reports whether any async load belonging to this AsyncTransition is
// in flight. Subscribes the running computation.
func (tr *AsyncTransition) Pending() bool {
	tr.owner.rt.check()
	return tr.pending.Get()
}

func (tr *AsyncTransition) active() bool {
	return tr != nil && !tr.owner.Disposed() && tr.inflight > 0
}

func (tr *AsyncTransition) addLoad() {
	tr.inflight++
	if tr.inflight == 1 && !tr.owner.Disposed() {
		tr.pending.Set(true)
	}
}

func (tr *AsyncTransition) doneLoad() {
	if tr.inflight <= 0 {
		return
	}
	tr.inflight--
	if tr.inflight == 0 && !tr.owner.Disposed() {
		tr.pending.Set(false)
	}
}
