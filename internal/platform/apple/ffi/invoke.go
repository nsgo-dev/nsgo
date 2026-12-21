//go:build darwin

package ffi

import (
	"math"
	"runtime"
	"structs"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// Go implementations of Objective-C methods and blocks.
//
// A block's invoke function takes the block, then the block's arguments.
// A method implemented in Go is a block too: imp_implementationWithBlock
// makes an IMP that calls the block's invoke function with the block in
// place of the receiver and the receiver in place of the selector, the
// arguments left where they were. A handful of invoke callbacks, one per
// kind of result, serve every signature: each takes every argument
// register and the first words of the caller's stack, finds the block's
// Hook by the handle stored after the block's descriptor, and hands it
// the registers as Args, from which a typed adapter reads its arguments
// in order (Args.Word, Args.Float64, Args.Rect...) as the platform's ABI
// placed them. Every implementation has an IMP of its own, so a subclass
// and its superclass may both implement a method in Go, without a table
// of callbacks to run out of.

// Kind is the kind of a hook's result, which picks the invoke callback.
type Kind uint8

const (
	// KindWord returns nothing, or an integer, pointer, object or BOOL.
	KindWord Kind = iota
	// KindPair returns two words, as NSRange.
	KindPair
	// KindFloats returns a float, a double or a struct of two doubles
	// (CGPoint, CGSize).
	KindFloats
	// KindRect returns a struct of four doubles (CGRect).
	KindRect
	// KindMemory6 returns a struct of six words that is no struct of
	// doubles (CMTimeRange), through the caller's memory.
	KindMemory6
)

// Args holds what a hook's caller passed: the integer and floating-point
// argument registers and the first words of its stack, read in order.
type Args struct {
	g          [8]uintptr
	f          [8]float64
	s          [16]uintptr
	gi, fi, si int
	// ng is how many integer registers carry arguments: 8 on arm64, 6 on
	// x86-64, 5 there when the first carries the result's address.
	ng int
}

// Result holds a hook's result, as its Kind returns it.
type Result struct{ w [8]uintptr }

// Hook implements a block or a method: it reads its arguments from Args
// and returns its result.
type Hook func(Args) Result

// Block returns the block itself, the hidden first argument.
func (a *Args) Block() uintptr { return a.g[0] }

// Word reads the next integer, pointer or object argument.
func (a *Args) Word() uintptr {
	if a.gi < a.ng {
		a.gi++
		return a.g[a.gi-1]
	}
	return a.stack()
}

// Bool reads the next BOOL argument.
func (a *Args) Bool() bool { return byte(a.Word()) != 0 }

// Ptr reads the next pointer argument.
func (a *Args) Ptr() unsafe.Pointer {
	w := a.Word()
	return *(*unsafe.Pointer)(unsafe.Pointer(&w))
}

// Float64 reads the next double argument, Float32 the next float.
func (a *Args) Float64() float64 {
	if a.fi < len(a.f) {
		a.fi++
		return a.f[a.fi-1]
	}
	return math.Float64frombits(uint64(a.stack()))
}

func (a *Args) Float32() float32 {
	return math.Float32frombits(uint32(math.Float64bits(a.Float64())))
}

func (a *Args) stack() uintptr {
	a.si++
	return a.s[a.si-1]
}

// Point, Size and Rect read the next CGPoint, CGSize and CGRect.
func (a *Args) Point() CGPoint {
	v := a.doubles(2)
	return CGPoint{X: v[0], Y: v[1]}
}

func (a *Args) Size() CGSize {
	v := a.doubles(2)
	return CGSize{Width: v[0], Height: v[1]}
}

func (a *Args) Rect() CGRect {
	v := a.doubles(4)
	return CGRect{Origin: CGPoint{X: v[0], Y: v[1]}, Size: CGSize{Width: v[2], Height: v[3]}}
}

// Range reads the next NSRange.
func (a *Args) Range() NSRange {
	v := a.pair()
	return NSRange{Location: uint(v[0]), Length: uint(v[1])}
}

// Pair reads the next struct of up to 16 bytes that is no struct of
// floating-point fields, into p: one register up to 8 bytes, two past.
func (a *Args) Pair(p unsafe.Pointer, size uintptr) {
	if size <= 8 {
		w := a.Word()
		copy(unsafe.Slice((*byte)(p), size), unsafe.Slice((*byte)(unsafe.Pointer(&w)), size))
		return
	}
	v := a.pair()
	copy(unsafe.Slice((*byte)(p), size), unsafe.Slice((*byte)(unsafe.Pointer(&v)), size))
}

// Doubles reads the next struct of up to four doubles into p.
func (a *Args) Doubles(p unsafe.Pointer, n int) {
	v := a.doubles(n)
	copy(unsafe.Slice((*float64)(p), n), v[:n])
}

func (a *Args) pair() [2]uintptr {
	if a.gi+2 <= a.ng {
		a.gi += 2
		return [2]uintptr{a.g[a.gi-2], a.g[a.gi-1]}
	}
	a.gi = a.ng
	return [2]uintptr{a.stack(), a.stack()}
}

// Memory reads the next struct of over 16 bytes that is no struct of up
// to four doubles into p.
func (a *Args) Memory(p unsafe.Pointer, size uintptr) {
	dst := unsafe.Slice((*byte)(p), size)
	if runtime.GOARCH == "arm64" {
		// The caller passes a copy's address.
		src := a.Ptr()
		copy(dst, unsafe.Slice((*byte)(src), size))
		return
	}
	// x86-64 passes it on the stack.
	n := int(size+7) / 8
	if a.si+n > len(a.s) {
		panic("ffi: a struct argument lies past the stack words a callback reads")
	}
	copy(dst, unsafe.Slice((*byte)(unsafe.Pointer(&a.s[a.si])), size))
	a.si += n
}

// doubles reads n doubles of a struct: from floating-point registers when
// they all fit, else from the stack, as a struct of three or four doubles
// always goes on x86-64.
func (a *Args) doubles(n int) [4]float64 {
	var v [4]float64
	if (runtime.GOARCH == "arm64" || n <= 2) && a.fi+n <= len(a.f) {
		copy(v[:n], a.f[a.fi:a.fi+n])
		a.fi += n
		return v
	}
	if runtime.GOARCH == "arm64" {
		a.fi = len(a.f)
	}
	for i := range n {
		v[i] = math.Float64frombits(uint64(a.stack()))
	}
	return v
}

// ResultWord returns an integer, pointer or object, ResultBool a BOOL.
func ResultWord(v uintptr) Result { return Result{w: [8]uintptr{v}} }
func ResultBool(v bool) Result    { return ResultWord(word(v)) }

// ResultFloat64 and ResultFloat32 return a double and a float.
func ResultFloat64(v float64) Result { return ResultWord(uintptr(math.Float64bits(v))) }
func ResultFloat32(v float32) Result { return ResultWord(uintptr(math.Float32bits(v))) }

// ResultOf returns the size bytes at p: a struct, returned as its Kind
// says.
func ResultOf(p unsafe.Pointer, size uintptr) Result {
	var r Result
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&r.w)), size), unsafe.Slice((*byte)(p), size))
	return r
}

// The hooks, by handle: chunks of entries published atomically, so the
// invoke callbacks read them without a lock from any thread.
type hookEntry struct {
	fn      Hook
	cleanup func()
}

type hookChunk [256]atomic.Pointer[hookEntry]

var hooks struct {
	sync.Mutex
	chunks [1 << 14]atomic.Pointer[hookChunk]
	free   []uintptr
	next   uintptr
}

// newHandle stores h and returns its handle, from 1.
func newHandle(h Hook, cleanup func()) uintptr {
	hooks.Lock()
	defer hooks.Unlock()
	var id uintptr
	if n := len(hooks.free); n > 0 {
		id, hooks.free = hooks.free[n-1], hooks.free[:n-1]
	} else {
		hooks.next++
		id = hooks.next
		if id>>8 >= uintptr(len(hooks.chunks)) {
			panic("ffi: too many live blocks")
		}
		if hooks.chunks[id>>8].Load() == nil {
			hooks.chunks[id>>8].Store(new(hookChunk))
		}
	}
	hooks.chunks[id>>8].Load()[id&255].Store(&hookEntry{fn: h, cleanup: cleanup})
	return id
}

// freeHandle forgets a handle's hook and returns its cleanup.
func freeHandle(id uintptr) func() {
	hooks.Lock()
	defer hooks.Unlock()
	e := hooks.chunks[id>>8].Load()[id&255].Swap(nil)
	hooks.free = append(hooks.free, id)
	if e == nil {
		return nil
	}
	return e.cleanup
}

// literal is a block's layout, with the handle NSGo adds after the
// descriptor, which _Block_copy copies as the descriptor's size says.
type literal struct {
	_               structs.HostLayout
	isa             uintptr
	flags, reserved uint32
	invoke          uintptr
	descriptor      unsafe.Pointer
	handle          uintptr
}

// descriptor is a block's descriptor with copy and dispose helpers.
type descriptor struct {
	_                             structs.HostLayout
	reserved, size, copy, dispose uintptr
	signature                     unsafe.Pointer
}

// globalDescriptor is a global block's, which has no helpers.
type globalDescriptor struct {
	_              structs.HostLayout
	reserved, size uintptr
	signature      unsafe.Pointer
}

const (
	blockHasCopyDispose = 1 << 25
	blockIsGlobal       = 1 << 28
	blockUseStret       = 1 << 29
	blockHasSignature   = 1 << 30
)

// hookOf returns the hook of the block at block.
func hookOf(block uintptr) Hook {
	p := *(*unsafe.Pointer)(unsafe.Pointer(&block))
	id := (*literal)(p).handle
	e := hooks.chunks[id>>8].Load()[id&255].Load()
	if e == nil {
		panic("ffi: a block was invoked after its release")
	}
	return e.fn
}

// stret reports whether kind's result goes through memory whose address
// the caller passes first, which x86-64's IMPs take through
// objc_msgSend_stret.
func stret(kind Kind) bool {
	return runtime.GOARCH == "amd64" && (kind == KindRect || kind == KindMemory6)
}

var (
	stackBlockClass, globalBlockClass uintptr
	disposeDescs                      sync.Map // signature → *descriptor in C memory
	methodDesc                        [2]unsafe.Pointer
	methodDescOnce                    sync.Once
)

func loadBlocks(libSystem uintptr) {
	stackBlockClass = symbol(libSystem, "_NSConcreteStackBlock")
	globalBlockClass = symbol(libSystem, "_NSConcreteGlobalBlock")
}

// cAlloc returns n zeroed bytes of C memory that live as long as the
// process.
func cAlloc(n uintptr) unsafe.Pointer {
	p := malloc(n)
	if p == nil {
		panic("ffi: out of C memory")
	}
	clear(unsafe.Slice((*byte)(p), n))
	return p
}

// cStringC copies s, NUL-terminated, to C memory that lives as long as
// the process.
func cStringC(s string) unsafe.Pointer {
	p := cAlloc(uintptr(len(s) + 1))
	copy(unsafe.Slice((*byte)(p), len(s)), s)
	return p
}

// MethodIMP returns an IMP that runs h, of kind's result: a global block
// in C memory, which neither it nor its hook ever leaves.
func MethodIMP(kind Kind, h Hook) uintptr {
	methodDescOnce.Do(func() {
		for i := range methodDesc {
			d := (*globalDescriptor)(cAlloc(unsafe.Sizeof(globalDescriptor{})))
			d.size = unsafe.Sizeof(literal{})
			// imp_implementationWithBlock reads only whether the block
			// returns through memory, which needs a signature present.
			d.signature = cStringC("v@?")
			methodDesc[i] = unsafe.Pointer(d)
		}
	})
	b := (*literal)(cAlloc(unsafe.Sizeof(literal{})))
	b.isa = globalBlockClass
	b.flags = blockIsGlobal | blockHasSignature
	desc := methodDesc[0]
	if stret(kind) {
		b.flags |= blockUseStret
		desc = methodDesc[1]
	}
	b.invoke = invokeAddr(kind)
	b.descriptor = desc
	b.handle = newHandle(h, nil)
	return impImplementationWithBlock(unsafe.Pointer(b))
}

// NewBlock returns a retained heap block running h, of kind's result and
// Objective-C type signature (v@?@ for a block taking an object). The
// runtime disposes of it when its last reference goes away, which calls
// cleanup, if any, on whatever thread released it.
func NewBlock(kind Kind, signature string, h Hook, cleanup func()) objc.Block {
	d, ok := disposeDescs.Load(signature)
	if !ok {
		desc := (*descriptor)(cAlloc(unsafe.Sizeof(descriptor{})))
		desc.size = unsafe.Sizeof(literal{})
		desc.dispose = blockDisposeCBAddr()
		desc.signature = cStringC(signature)
		d, _ = disposeDescs.LoadOrStore(signature, unsafe.Pointer(desc))
	}
	lit := &literal{isa: stackBlockClass, flags: blockHasCopyDispose | blockHasSignature,
		invoke: invokeAddr(kind), descriptor: d.(unsafe.Pointer)}
	if stret(kind) {
		lit.flags |= blockUseStret
	}
	lit.handle = newHandle(h, cleanup)
	block := blockCopy(unsafe.Pointer(lit))
	runtime.KeepAlive(lit)
	if block == 0 {
		freeHandle(lit.handle)
		panic("ffi: _Block_copy failed")
	}
	return objc.Block(block)
}

// blockDispose is a heap block's dispose helper: it forgets the block's
// hook and runs its cleanup.
//
//c0:callback conv=c target=blockDispose
type blockDisposeCB func(block uintptr)

func blockDispose(block uintptr) {
	p := *(*unsafe.Pointer)(unsafe.Pointer(&block))
	if cleanup := freeHandle((*literal)(p).handle); cleanup != nil {
		cleanup()
	}
}

// The invoke callbacks' results of two words, of two doubles and of six
// words.
type wordPair struct {
	_    structs.HostLayout
	A, B uintptr
}

type doublePair struct {
	_    structs.HostLayout
	A, B float64
}

type words6 struct {
	_                      structs.HostLayout
	W0, W1, W2, W3, W4, W5 uintptr
}
