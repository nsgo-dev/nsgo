package core

import "slices"

// Presence is Show whose branches leave with their exits, as gpui-base's
// Presence and Motion's AnimatePresence: when When changes, the branch it
// held stays in the region, before the one built for the new value, until
// every exit its parts registered with Scope.OnExit or Scope.OnExitWith has
// called done. A branch whose parts registered none goes at once, as Show's
// does.
//
// While a branch leaves it is inert: its views take no pointer events or
// keyboard focus, any focus inside it is resigned, and assistive technology
// skips its subtree. If When changes back before the leaving branch is gone,
// that branch comes back in place with its state, Scope.Present turns true
// again, the running exits are cancelled, and any late done calls from those
// exits have no effect. With Wait, a branch for another value is built only
// once the branches leaving are gone, as AnimatePresence's wait mode, so
// in-flow content never shows twice.
type Presence struct {
	When func() bool
	Then func(cx *Scope) Node
	Else func(cx *Scope) Node
	Wait bool
}

// Render implements Node.
func (p Presence) Render(*Scope) Node { return p }

// PresenceOf is Presence keyed by a comparable value: a change of Key's value sends the branch Content built for the old value away through its exits (inert while leaving) and builds one for the new value, or brings a leaving branch for that value back in place if it has not finished leaving. With Wait, a branch for another key waits until every leaving branch is gone. MaxLeaving bounds the branches leaving at once, the oldest going at once past it; 0 sets no bound.
type PresenceOf[K comparable] struct {
	Key        func() K
	Content    func(cx *Scope, key K) Node
	Wait       bool
	MaxLeaving int
}

// Render implements Node.
func (p PresenceOf[K]) Render(*Scope) Node { return p }

// presenceKey gives the parts of a Presence's branch the branch.
var presenceKey = NewKey[*presenceBranch]("core.presence", nil)

// presenceExit is one exit registered in a Presence branch.
type presenceExit struct {
	fn func(done func()) func()
}

// presenceBranch is one branch of a Presence: what it built, its key value,
// and the exits its parts registered.
type presenceBranch struct {
	value     any
	scope     *Scope
	node      *node
	present   *Signal[bool]
	exits     []*presenceExit
	exitScope *Scope   // child scope of scope while leaving; disposed on reenter
	cancels   []func() // returned by running exits; called on reenter
	gen       uint64   // incremented on each leave and reenter; invalidates old done calls
	left      int      // exits still playing in the current gen
	leaving   bool     // currently playing exits
	gone      bool     // disposed
}

// OnExit has exit play when the Presence branch cx is in leaves: exit
// starts what the part does to leave, such as a Motion's exit, and calls
// done once it ends, which it may do at once. The branch goes once every
// exit registered in it has called done. exit runs under a child scope of
// the branch that is disposed if the branch comes back before its exits
// finish, cancelling timers and animations started inside exit; late done
// calls have no effect, and a later leave runs exit again. Use OnExitWith
// to also run a callback that turns the exit around when the branch comes
// back. Outside a Presence, exit never runs and the part goes with its
// branch at once.
func (cx *Scope) OnExit(exit func(done func())) {
	if exit == nil {
		return
	}
	cx.OnExitWith(func(done func()) func() {
		exit(done)
		return nil
	})
}

// OnExitWith is OnExit whose exit returns an optional cancel callback that
// runs if the Presence branch comes back before its exits finish. exit runs
// under a child scope disposed when the branch returns; cancel then runs
// under the branch's scope with Scope.Present already true again so it can
// animate back to rest from where the view shows. cancel never runs when the
// branch finishes leaving normally.
func (cx *Scope) OnExitWith(exit func(done func()) (cancel func())) {
	if exit == nil {
		return
	}
	if b := presenceKey.Use(cx); b != nil && !b.gone {
		ex := &presenceExit{fn: exit}
		b.exits = append(b.exits, ex)
		if owner := cx.current(); owner != nil && owner != b.scope {
			owner.addCleanup(func() {
				if b.gone {
					return
				}
				if i := slices.Index(b.exits, ex); i >= 0 {
					b.exits = append(b.exits[:i], b.exits[i+1:]...)
				}
			})
		}
	}
}

// Present reports whether the Presence branch cx is in is shown, false
// while it is leaving and true again if it comes back before its exits end.
// Outside a Presence it is true.
func (cx *Scope) Present() bool {
	if b := presenceKey.Use(cx); b != nil {
		return b.present.Get()
	}
	return true
}

// mount implements regionMounter: one render effect builds a branch for
// When's value and sends the one it replaces away through its exits.
// Branches belong to owner, not to the effect, so they outlive its runs.
func (p Presence) mount(t *Tree, region *node, owner *Scope) {
	mountPresence(t, region, owner, func() any { return p.When() }, func(value any) func(*Scope) Node {
		if value.(bool) {
			return p.Then
		}
		return p.Else
	}, p.Wait, 0)
}

// mount implements regionMounter as Presence's does, with a branch for each value of Key.
func (p PresenceOf[K]) mount(t *Tree, region *node, owner *Scope) {
	mountPresence(t, region, owner, func() any { return p.Key() }, func(value any) func(*Scope) Node {
		if p.Content == nil {
			return nil
		}
		return func(cx *Scope) Node { return p.Content(cx, value.(K)) }
	}, p.Wait, p.MaxLeaving)
}

// mountPresence is the branches of a Presence or PresenceOf: content gives the function that builds the branch of a value of key, nil for none; past maxLeaving branches leaving, the oldest goes at once (0: no bound).
func mountPresence(t *Tree, region *node, owner *Scope, key func() any, content func(value any) func(*Scope) Node, wait bool, maxLeaving int) {
	when := NewMemoFunc[any](owner, key, func(a, b any) bool { return a == b })
	var cur *presenceBranch
	var leaving []*presenceBranch
	waiting := false // Wait holds the next branch until those leaving go
	order := func() {
		nodes := make([]*node, 0, len(leaving)+1)
		for _, b := range leaving {
			nodes = append(nodes, b.node)
		}
		if cur != nil {
			nodes = append(nodes, cur.node)
		}
		t.setChildren(region, nodes)
	}
	build := func(value any) {
		cur = nil
		fn := content(value)
		if fn == nil {
			return
		}
		b := &presenceBranch{value: value, scope: &Scope{}}
		owner.adopt(b.scope)
		b.present = NewSignal(b.scope, true)
		b.node = t.newRegion(region, b.scope)
		t.within(b.scope, func() {
			presenceKey.Provide(b.scope, b)
			t.mount(b.scope, b.node, fn(b.scope))
		})
		cur = b
	}
	var remove func(b *presenceBranch)
	remove = func(b *presenceBranch) {
		if b.gone {
			return
		}
		b.gone = true
		b.leaving = false
		b.exits = nil
		b.cancels = nil
		b.exitScope = nil
		for i, l := range leaving {
			if l == b {
				leaving = append(leaving[:i], leaving[i+1:]...)
				break
			}
		}
		b.node.flags &^= flagInert
		b.scope.Dispose()
		t.discard(b.node)
		if waiting && len(leaving) == 0 {
			waiting = false
			build(when.GetUntracked())
		}
		order()
	}
	reenter := func(b *presenceBranch) {
		b.leaving = false
		b.gen++
		b.left = 0
		cancels := b.cancels
		b.cancels = nil
		exitScope := b.exitScope
		b.exitScope = nil
		waiting = false
		cur = b
		t.setInert(b.node, false)
		if exitScope != nil {
			exitScope.Dispose()
		}
		b.present.Set(true)
		for _, cancel := range cancels {
			t.within(b.scope, cancel)
		}
	}
	leave := func(b *presenceBranch) {
		if len(b.exits) == 0 {
			b.gone = true
			b.scope.Dispose()
			t.discard(b.node)
			return
		}
		for maxLeaving > 0 && len(leaving) >= maxLeaving {
			remove(leaving[0])
		}
		leaving = append(leaving, b)
		b.leaving = true
		b.gen++
		gen := b.gen
		b.exitScope = &Scope{}
		b.scope.adopt(b.exitScope)
		b.cancels = nil
		t.setInert(b.node, true)
		b.present.Set(false)
		exits := slices.Clone(b.exits)
		b.left = len(exits)
		for _, ex := range exits {
			if b.gone || !b.leaving || b.gen != gen {
				break
			}
			called := false
			var cancel func()
			t.within(b.exitScope, func() {
				cancel = ex.fn(func() {
					if called || b.gone || !b.leaving || b.gen != gen {
						return
					}
					called = true
					if b.left--; b.left == 0 {
						remove(b)
					}
				})
			})
			if cancel != nil {
				if b.gone || !b.leaving || b.gen != gen {
					if !b.gone && !b.leaving {
						t.within(b.scope, cancel)
					}
				} else {
					b.cancels = append(b.cancels, cancel)
				}
			}
		}
	}
	first := true
	owner.renderEffect(func() {
		value := when.Get()
		owner.Untrack(func() {
			if first {
				first = false
				build(value)
				order()
				return
			}
			// Detach any leaving branch matching value before leaving cur so
			// MaxLeaving counts only the branches that remain leaving.
			var re *presenceBranch
			for i, l := range slices.Backward(leaving) {
				if l.value == value {
					re = l
					leaving = append(leaving[:i], leaving[i+1:]...)
					break
				}
			}
			if cur != nil {
				b := cur
				cur = nil
				leave(b)
			}
			if re != nil {
				reenter(re)
			} else if wait && len(leaving) > 0 {
				waiting = true
			} else if !waiting {
				build(value)
			}
			order()
		})
	})
}
