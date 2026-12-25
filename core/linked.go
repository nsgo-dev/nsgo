package core

// LinkedSignal is a writable value that follows a function of other
// signals: it is the function's value, computed again when what the function
// reads changes, but Set can replace it, and a value set holds until the
// function's sources change, when the function's value replaces it. It suits
// a value seeded from another that the user can edit, such as a selection
// reset when its list changes or a draft reset when its document changes,
// in place of an effect writing a signal. After NSH's linked_signal and
// Angular's linkedSignal.
type LinkedSignal[T any] struct {
	source *Memo[linkedRun[T]]
	value  *Memo[T]
	// version notifies the value of a Set.
	version *Signal[uint64]
	local   T
	// localRun is the source's run local was set under; local holds while
	// it is the latest run.
	localRun uint64
	hasLocal bool
}

// linkedRun is one run of a LinkedSignal's function.
type linkedRun[T any] struct {
	run   uint64
	value T
}

// NewLinkedSignal returns a linked signal of fn, computed lazily on first
// read. Setting or computing an equal value does not notify readers.
func NewLinkedSignal[T comparable](cx *Scope, fn func() T) *LinkedSignal[T] {
	return NewLinkedSignalFunc(cx, fn, func(a, b T) bool { return a == b })
}

// NewLinkedSignalFunc returns a linked signal that compares values with
// equal; with a nil equal every change notifies, as slices and maps need.
func NewLinkedSignalFunc[T any](cx *Scope, fn func() T, equal func(a, b T) bool) *LinkedSignal[T] {
	l := &LinkedSignal[T]{version: NewSignal(cx, uint64(0))}
	var runs uint64
	// Every run of fn notifies, even of an equal value: its sources changed,
	// so a value set before gives way.
	l.source = newMemo(cx, func() linkedRun[T] {
		runs++
		return linkedRun[T]{run: runs, value: fn()}
	}, nil)
	l.value = newMemo(cx, func() T {
		l.version.Get()
		src := l.source.Get()
		if l.hasLocal && l.localRun == src.run {
			return l.local
		}
		return src.value
	}, equal)
	return l
}

// Get returns the value and subscribes the running computation to it.
// Must be called on the graph's goroutine.
func (l *LinkedSignal[T]) Get() T { return l.value.Get() }

func (l *LinkedSignal[T]) getAny() any {
	if l == nil {
		var zero T
		return zero
	}
	return l.Get()
}

// GetUntracked returns the value without subscribing.
// Must be called on the graph's goroutine.
func (l *LinkedSignal[T]) GetUntracked() T { return l.value.GetUntracked() }

// Set stores v until the function's sources change.
// Must be called on the graph's goroutine; use Scope.Post from other goroutines.
func (l *LinkedSignal[T]) Set(v T) {
	l.local = v
	l.localRun = l.source.GetUntracked().run
	l.hasLocal = true
	l.version.Update(func(n uint64) uint64 { return n + 1 })
}

// Update sets the value fn returns for the current one.
// Must be called on the graph's goroutine; use Scope.Post from other goroutines.
func (l *LinkedSignal[T]) Update(fn func(T) T) { l.Set(fn(l.GetUntracked())) }
