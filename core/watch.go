package core

// Watch runs compute tracked and, whenever its result changes, runs apply
// untracked in the user-effect phase (after all render bindings settle).
// Cleanups registered inside apply run right before the next apply and when
// stop or the enclosing scope is disposed. If compute suspends on a pending
// async value, apply is skipped until compute resolves.
func Watch[T comparable](cx *Scope, compute func() T, apply func(v T)) (stop func()) {
	return WatchFunc(cx, compute, func(a, b T) bool { return a == b }, apply)
}

// WatchFunc is Watch with a custom equality function for compute's result.
// With a nil equal, every non-pending evaluation of compute triggers apply.
func WatchFunc[T any](cx *Scope, compute func() T, equal func(a, b T) bool, apply func(v T)) (stop func()) {
	cx.rt.check()
	own := cx.Child()
	if own.Disposed() {
		return own.Dispose
	}

	var version uint64
	memo := newMemoOn(own, compute, equal)
	if memo.c.Disposed() {
		own.Dispose()
		return own.Dispose
	}
	origFn := memo.c.fn
	memo.c.fn = func() bool {
		if origFn() {
			version++
			return true
		}
		return false
	}

	var applyScope *Scope
	var lastApplied uint64

	eff := newComputation(own, userEffect, nil)
	if eff.Disposed() {
		own.Dispose()
		return own.Dispose
	}
	eff.effect = func() {
		v := memo.Get()
		if version == lastApplied {
			return
		}
		lastApplied = version
		if applyScope != nil {
			applyScope.Dispose()
			applyScope = nil
		}
		if own.closing() || apply == nil {
			return
		}
		s := &Scope{}
		own.adopt(s)
		if s.Disposed() {
			return
		}
		applyScope = s
		rt := own.rt
		prevOwner, prevObs := rt.owner, rt.observer
		rt.owner, rt.observer = s, nil
		defer func() {
			rt.owner, rt.observer = prevOwner, prevObs
		}()
		apply(v)
	}
	eff.state = dirty
	own.rt.enqueue(eff)
	own.rt.maybeFlush()
	return own.Dispose
}
